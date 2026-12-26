// Command vinskap is a wine cabinet inventory for a few homes, see docs/SPEC.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"vinskap/access"
	"vinskap/label"
	"vinskap/store"
	"vinskap/web"
)

type config struct {
	addr, db, model, host, backups string
	hosted                         hosted
	public                         public
}

// hosted is a paid model service on the internet, instead of the model on this machine. Without a key file it is off.
type hosted struct {
	keyFile, names, food string
	limit                int
}

func (h hosted) models() []string {
	return strings.FieldsFunc(h.names, func(r rune) bool { return r == ',' || r == ' ' })
}

// check refuses half a setting, and returns the key. It is empty when the model is on this machine.
func (h hosted) check(address string) (key string, err error) {
	if h.keyFile == "" && h.names == "" && h.food == "" {
		return "", nil
	}
	if h.keyFile == "" || len(h.models()) == 0 || h.limit < 1 || h.food != "" && len(h.cook().models()) == 0 {
		return "", errors.New("-model-key needs -model-names, and -model-limit above 0. -food-model needs a name")
	}
	if u, err := url.Parse(address); err != nil || u.Host == "" || strings.TrimSuffix(address, "/") != "https://"+u.Host {
		return "", errors.New("-model must be https://<host> and nothing more with -model-key: the key is sent there")
	}
	info, err := os.Stat(h.keyFile)
	if err != nil {
		return "", fmt.Errorf("-model-key: %w", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("-model-key: others can read %s, run chmod 600 on it", h.keyFile)
	}
	data, err := os.ReadFile(h.keyFile)
	if err != nil {
		return "", fmt.Errorf("-model-key: %w", err)
	}
	key = strings.TrimSpace(string(data))
	if key == "" || strings.ContainsFunc(key, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return "", fmt.Errorf("-model-key: %s does not hold one key", h.keyFile)
	}
	return key, nil
}

// client returns the client for the model at address. key comes from check, and effort is that of label.Hosted.
func (h hosted) client(address, key, effort string, st *store.Store) *label.Client {
	if key == "" {
		return label.New(address)
	}
	return label.NewHosted(address, label.Hosted{
		Key:    key,
		Models: h.models(),
		Effort: effort,
		Take: func() bool {
			ok, err := st.TakeCall(h.limit)
			if err != nil {
				log.Printf("vinskap: model limit: %v", err)
			}
			return ok && err == nil // a question that cannot be counted is not asked
		},
		Return: func() {
			if err := st.ReturnCall(); err != nil {
				log.Printf("vinskap: model limit: %v", err)
			}
		},
		Left: func() int {
			n, err := st.CallsToday()
			if err != nil {
				log.Printf("vinskap: model limit: %v", err)
				return 0
			}
			return h.limit - n
		},
	})
}

// cook is the same service with the model for food.
func (h hosted) cook() hosted {
	h.names = h.food
	return h
}

// worker returns the worker with its clients. Food has a client of its own: when that model fails, the labels must not wait.
func (h hosted) worker(address, key string, st *store.Store) *worker {
	w := newWorker(st, h.client(address, key, "", st))
	if h.food != "" {
		w.food = h.cook().client(address, key, "low", st)
	}
	return w
}

// public is the way in for Cloudflare Tunnel. All of it is set, or none.
type public struct {
	addr, host, team, audience, owner string
}

// check refuses a half configured way in: a missing part must never mean a missing check.
func (p public) check() error {
	if p == (public{}) {
		return nil
	}
	if p.addr == "" || p.host == "" || p.team == "" || p.audience == "" || p.owner == "" {
		return errors.New("-public needs -public-host, -access-team, -access-aud and -owner")
	}
	team, err := url.Parse(p.team)
	if err != nil || team.Scheme != "https" || !strings.HasSuffix(team.Host, ".cloudflareaccess.com") || strings.Trim(team.Path, "/") != "" {
		return fmt.Errorf("-access-team %q is not https://<team>.cloudflareaccess.com", p.team)
	}
	return nil
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	var c config
	flag.StringVar(&c.addr, "addr", "127.0.0.1:8095", "loopback address to listen on")
	flag.StringVar(&c.db, "db", filepath.Join(home, ".local", "share", "vinskap", "vinskap.db"), "database file")
	flag.StringVar(&c.model, "model", "http://127.0.0.1:8090", "model server")
	flag.StringVar(&c.hosted.keyFile, "model-key", "", "file with the key of a hosted model service. The photos of labels are sent there")
	flag.StringVar(&c.hosted.names, "model-names", "", "with -model-key: the models to ask, separated by commas. The next is asked when the one before fails")
	flag.StringVar(&c.hosted.food, "food-model", "", "with -model-key: the model that picks wine to a dish, when it is not the ones in -model-names")
	flag.IntVar(&c.hosted.limit, "model-limit", 1000, "with -model-key: the most questions in one day, for each home")
	flag.StringVar(&c.host, "host", "", "extra accepted Host name, such as the tailnet name")
	flag.StringVar(&c.backups, "backups", "", "folder with the daily copies, shown on the admin page")
	flag.StringVar(&c.public.addr, "public", "", "loopback address for Cloudflare Tunnel. Every request there needs a login")
	flag.StringVar(&c.public.host, "public-host", "", "with -public: the name of the app on the internet")
	flag.StringVar(&c.public.team, "access-team", "", "with -public: https://<team>.cloudflareaccess.com")
	flag.StringVar(&c.public.audience, "access-aud", "", "with -public: the AUD tag of the application in Cloudflare Access")
	flag.StringVar(&c.public.owner, "owner", "", "with -public: the email address of the owner")
	backup := flag.String("backup", "", "copy the databases of all homes to this folder and stop, also while the app runs")
	keep := flag.Int("keep", 30, "with -backup: how many daily copies to keep")
	flag.Parse()
	if *backup != "" {
		files, err := store.BackupHomes(c.db, *backup, time.Now(), *keep)
		for _, file := range files {
			log.Printf("backup: %s", file)
		}
		if err != nil {
			log.Fatalf("backup: %v", err)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, c); err != nil {
		log.Fatal(err)
	}
}

// listen binds a loopback address and nothing else. Tailscale Serve and Cloudflare Tunnel both run on this machine.
func listen(addr string) (net.Listener, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return nil, fmt.Errorf("-addr %q is not a loopback address", addr)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	if tcp, ok := ln.Addr().(*net.TCPAddr); !ok || !tcp.IP.IsLoopback() {
		ln.Close()
		return nil, fmt.Errorf("-addr %q is not a loopback address", addr)
	}
	return ln, nil
}

func run(ctx context.Context, c config) error {
	if err := c.public.check(); err != nil {
		return err
	}
	key, err := c.hosted.check(c.model)
	if err != nil {
		return err
	}
	// The port first: a second copy stops here, before it touches the database.
	ln, err := listen(c.addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	var open net.Listener // for the internet
	if c.public.addr != "" {
		if open, err = listen(c.public.addr); err != nil {
			return err
		}
		defer open.Close()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var workers sync.WaitGroup
	homes, err := web.OpenHomes(c.db, func(st *store.Store) web.Worker {
		w := c.hosted.worker(c.model, key, st)
		workers.Go(func() { w.run(ctx) })
		return w
	})
	if err != nil {
		return err
	}
	defer homes.Close() // last, after the server and the workers
	defer workers.Wait()
	defer cancel()

	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	failed := make(chan error, 2)
	var servers []*http.Server
	serve := func(ln net.Listener, config web.Config) {
		config.Backups, config.Public, config.PublicHost = c.backups, open != nil, c.public.host
		if c.hosted.keyFile != "" {
			config.ModelLimit = c.hosted.limit
		}
		srv := &http.Server{
			Handler:           web.New(homes, config),
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second, // the upload sets its own
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       2 * time.Minute,
			// Go answers "OPTIONS *" by itself, before any check of ours.
			DisableGeneralOptionsHandler: true,
		}
		servers = append(servers, srv)
		go func() { failed <- srv.Serve(ln) }()
	}
	serve(ln, web.Config{Hosts: []string{"localhost:" + port, "127.0.0.1:" + port, ln.Addr().String(), c.host}})
	log.Printf("vinskap: http://%s", ln.Addr())
	if open != nil {
		if err := homes.SetOwner(c.public.owner); err != nil {
			return fmt.Errorf("-owner: %w", err)
		}
		serve(open, web.Config{Hosts: []string{c.public.host}, Login: access.New(ctx, c.public.team, c.public.audience).Check})
		log.Printf("vinskap: http://%s, with login", open.Addr())
	}

	select {
	case err = <-failed:
	case <-ctx.Done():
		grace, end := context.WithTimeout(context.Background(), 10*time.Second)
		defer end()
		for _, srv := range servers {
			if srv.Shutdown(grace) != nil {
				srv.Close()
			}
		}
	}
	cancel()
	workers.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
