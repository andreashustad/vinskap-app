package main

import (
	"context"
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"vinskap/guide"
	"vinskap/label"
	"vinskap/match"
	"vinskap/store"
)

const checkTime = 10 * time.Second // a second reading takes 2 to 3

// worker reads the queued photos, one at a time. It never starts the model.
type worker struct {
	st    *store.Store
	model *label.Client
	food  *label.Client // for Pair, often the same
	retry time.Duration
	wake  chan struct{}
	ok    atomic.Bool // the last health check
	// The wines whose type got no usable answer. They are asked about again after a restart, and block no other wine until then.
	odd map[label.Reading]bool
}

func newWorker(st *store.Store, model *label.Client) *worker {
	return &worker{st: st, model: model, food: model, retry: 10 * time.Second, wake: make(chan struct{}, 1), odd: map[label.Reading]bool{}}
}

// Wake makes the worker look at the queue now. It never blocks.
func (w *worker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *worker) ModelOK() bool { return w.ok.Load() }

func (w *worker) CheckModel(ctx context.Context) bool {
	ok := w.model.Healthy(ctx)
	w.ok.Store(ok)
	return ok
}

// Room tells whether n questions about food can be asked at the same time.
func (w *worker) Room(n int) bool { return w.food.Room(n) }

// Pair asks the model at once, next to the queue: someone is waiting for the answer.
func (w *worker) Pair(ctx context.Context, dish string, wines []string) ([]label.Pick, error) {
	return w.food.Pair(ctx, dish, wines)
}

// Drink asks at once, next to the queue: somebody has said that the bottle is not wine, and is waiting.
func (w *worker) Drink(ctx context.Context, jpeg []byte) (label.Drink, error) {
	var kind string
	var asking sync.WaitGroup
	asking.Go(func() { kind, _ = w.model.Kind(ctx, jpeg) }) // without an answer, the page asks
	d, err := w.readDrink(ctx, jpeg)
	asking.Wait()
	d.Kind = kind
	return d, err
}

// readDrink reads the label of a spirit. "Islay" is a name only for a maker that the guide does not know: Lagavulin stays Lagavulin.
func (w *worker) readDrink(ctx context.Context, jpeg []byte) (label.Drink, error) {
	d, err := w.model.ReadDrink(ctx, jpeg)
	if d.Name == label.Islay && guide.SpiritOf(label.Drink{Maker: d.Maker, Kind: "whisky"}) != nil {
		d.Name = ""
	}
	return d, err
}

// run works until ctx is cancelled. A cancelled model call releases its photo before run returns.
func (w *worker) run(ctx context.Context) {
	for ctx.Err() == nil {
		home, err := w.st.Home()
		queued, err2 := w.st.QueuedCount()
		switch err = errors.Join(err, err2); {
		case err != nil:
			w.report(err)
			w.sleep(ctx, w.retry)
		case home.Paused: // nothing is sent to the model. The one who opens the home again wakes it
			w.sleep(ctx, 0)
		case queued == 0 && !w.readBack(ctx) && !w.classify(ctx):
			var again time.Duration // a back label that waits is tried again, a type is not worth waking up for
			if _, waits, err := w.st.BackToRead(); waits || err != nil {
				again = w.retry
			}
			w.sleep(ctx, again)
		case queued == 0: // one wine at a time, so that a new photo waits for half a second at most
		case !w.CheckModel(ctx) || !w.next(ctx):
			w.sleep(ctx, w.retry)
		}
	}
}

// sleep waits for a wake-up, a shutdown or, when d is not zero, for d.
func (w *worker) sleep(ctx context.Context, d time.Duration) {
	var timer <-chan time.Time
	if d > 0 {
		timer = time.After(d)
	}
	select {
	case <-ctx.Done():
	case <-w.wake:
	case <-timer:
	}
}

// next reads one photo. false means: wait before the next try.
func (w *worker) next(ctx context.Context) bool {
	job, found, err := w.st.ClaimNext()
	if err != nil || !found {
		if err != nil {
			w.report(err)
		}
		return false
	}
	reading, from, err := w.model.Read(ctx, job.Image)
	ok := true
	switch {
	case errors.Is(err, label.ErrUnavailable):
		w.ok.Store(false)
		ok, err = false, w.st.Release(job.ID)
	case err != nil:
		log.Printf("worker: photo %d: %v", job.ID, err) // fixed texts, never the answer
		ok, err = false, w.st.Fail(job.ID)              // a pause, so that a short hiccup does not use up all attempts
	default:
		w.askMore(ctx, job, reading)
		_, err = w.st.Finish(job.ID, reading, from.Model, from.Raw)
	}
	// A conflict means that the photo was discarded while the model read it.
	if err != nil && !errors.Is(err, store.ErrConflict) {
		w.report(err)
		return false
	}
	return ok
}

// askMore asks two more questions about a bottle that looks like nothing in the cabinet: what kind of drink it is, and what the
// label says once more, to keep what is not found again for the intake page to show. They only ever add a hint: whatever goes
// wrong here, the first reading is used as it is.
func (w *worker) askMore(ctx context.Context, job store.Job, first label.Reading) {
	if job.Direction != store.In || job.Tasting {
		return
	}
	isNew, err := w.st.IsNew(first)
	if err != nil {
		w.report(err)
		isNew = false
	}
	ctx, cancel := context.WithCancel(ctx)
	var early sync.WaitGroup
	defer early.Wait() // after cancel: no question outlives the read
	defer cancel()
	readAgain := sync.OnceValues(func() (label.Reading, error) {
		ctx, cancel := context.WithTimeout(ctx, checkTime)
		defer cancel()
		return w.model.ReadMiddle(ctx, job.Image)
	})
	if isNew && w.model.Room(3) { // the kind, this one, and a spirit is read once more
		early.Go(func() { readAgain() })
	}
	if isNew && w.notWine(ctx, job, first) {
		return
	}
	if err := w.st.ForgetDrink(job.ID); err != nil {
		w.report(err)
	}
	if !isNew {
		return
	}
	second, err := readAgain() // the answer of the early one, when there is one
	if err != nil {
		log.Printf("worker: photo %d, second reading: %v", job.ID, err)
		return
	}
	if err := w.st.SetDoubt(job.ID, match.Doubt(first, second)); err != nil {
		w.report(err)
	}
}

// notWine asks what is in the bottle, and reads it once more when it is not wine. Whatever goes wrong here, the photo is an
// ordinary intake, and the page has a button for it.
func (w *worker) notWine(ctx context.Context, job store.Job, first label.Reading) bool {
	ctx, cancel := context.WithTimeout(ctx, checkTime)
	defer cancel()
	kind, err := w.model.Kind(ctx, job.Image)
	if err != nil {
		log.Printf("worker: photo %d, kind: %v", job.ID, err)
	}
	if kind == "" {
		return false
	}
	d, err := w.readDrink(ctx, job.Image)
	if err != nil {
		log.Printf("worker: photo %d, drink: %v", job.ID, err)
		d = label.Drink{Maker: first.Producer, Name: first.Wine}
	}
	d.Kind = kind
	if err := w.st.SuggestDrink(job.ID, d); err != nil {
		w.report(err)
		return false
	}
	return true
}

// readBack reads one photo of a back label. false means: nothing to do, or not now.
func (w *worker) readBack(ctx context.Context) bool {
	job, found, err := w.st.BackToRead()
	if err != nil {
		w.report(err)
	}
	if !found || !w.CheckModel(ctx) {
		return false
	}
	ask := w.model.ReadBack
	if job.Drink {
		ask = w.model.ReadDrinkBack
	}
	read, from, err := ask(ctx, job.Image)
	switch {
	case errors.Is(err, label.ErrUnavailable):
		w.ok.Store(false)
		return false
	case err != nil:
		log.Printf("worker: back %d: %v", job.ID, err) // fixed texts, never the answer
		if err := w.st.FailBack(job.ID); err != nil {
			w.report(err)
		}
		return false // a pause, as for the other photos
	}
	if err := w.st.FinishBack(job.ID, read, from.Model, from.Raw); err != nil {
		w.report(err)
		return false
	}
	return true
}

// classify asks the model about one wine in the cabinet. false means: nothing to do, or not now. The next wake-up tries again.
func (w *worker) classify(ctx context.Context) bool {
	wine, found, err := w.st.Untyped(w.odd)
	if err != nil {
		w.report(err)
	}
	if !found || !w.CheckModel(ctx) {
		return false
	}
	origin, err := w.model.Classify(ctx, wine)
	if errors.Is(err, label.ErrUnavailable) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if err != nil {
		log.Printf("worker: type: %v", err)
		w.odd[wine] = true
		return true
	}
	if err := w.st.SetOrigin(wine, origin); err != nil {
		w.report(err)
		return false
	}
	return true
}

func (w *worker) report(err error) {
	log.Printf("worker: %v", err) // store errors never carry label text
}
