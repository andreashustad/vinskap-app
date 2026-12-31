# Vinskap: specification

How the app behaves, and why. Where it says "measured", the numbers are from the cabinet that the app was made for, in December 2026.

## 1. Goal and yardstick

A wine cabinet inventory that takes almost no effort. Every choice is judged by the number of actions it costs.

| Task | Actions, counted from the open home page |
|---|---|
| Bottle in, model on | Inn, shutter, camera OK, shelf = 4 taps |
| Bottle in, model off | the same 4 now, plus 1 later per bottle: Stemmer, which opens the next waiting photo |
| Bottle out, certain match | Ut, shutter, camera OK = 3 taps |
| Bottle out, uncertain match | the same 3, plus 1 tap on the right bottle |
| Bottle out, no photo | shelf, bottle = 2 taps |
| One more of the same wine | 1 tap on the receipt |
| Undo | 1 tap on the receipt, or in Siste for one day |
| Wine for tonight | write the dish, 1 tap, then 1 tap on a suggestion |
| A cheap bottle | Pris = 1 tap |
| Save a wine for an occasion | the wine, Spar på den = 2 taps |

The shelf tap is also the confirmation. There is no separate Save button when the reading is visible. For this to hold, the upload waits up to 8 seconds for the reading (measured: 3 to 4) before it answers, when the model is OK. The photo is committed before the wait starts.

## 2. Structure

One Go binary. Each home has one SQLite file and one background worker. Server-rendered HTML.

| Package | Owns | Knows nothing about |
|---|---|---|
| `label` | turning image bytes into a `Reading` through the model, and every other question to it | bottles, database, HTTP pages |
| `match` | comparing a `Reading` with bottles, pure functions | database, HTTP, the model |
| `guide` | what is typical for a type of wine or spirits, and the lexicon | database, HTTP, the model |
| `store` | database, queue states, event history, all transactions | HTML |
| `web` | pages, forms, upload decoding, request protection | SQL |
| `access` | checking the signed login of Cloudflare Access | people, database, pages |
| `main` | flags, startup order, worker loop | |

`label` asks each question with one function, and has two kinds of error:

    Read(ctx, jpeg []byte) (Reading, Source, error)   Source is the model and its answer as received
    ErrUnavailable   the model is off, still loading, or was stopped in the middle of a call
    any other error  the model answered, but badly or too slowly

### The model on this machine, or a hosted one

Without `-model-key`, the questions go to the model server on this machine. With it, they go to a paid service with the same interface (measured with OVH). The key comes from a file that only the owner can read. The address must be https, and redirects are not followed, so the key goes to that address only. The app does not start when a part is missing.

- The models in `-model-names` are asked in order. The next one is asked when the one before is refused, down, slower than 15 seconds, or gives an answer that is not the expected JSON. The reading stores which model it came from.
- **A photo that the service dropped.** The first model is listed for text only. A model that gets no photo can invent a wine: Qwen3.8-27B answered "Château Lafite Rothschild". So the size of the question that the service reports must be larger than the words alone can be. Otherwise, or when the service does not report it, the answer is not used.
- **The daily limit** (`-model-limit`, 1000 for each home, enough for somebody who starts with a full cellar) counts each request before it is sent, in the database, so a restart does not start again. A request that the service refused is given back, because it did no work (assumed, not checked on a bill). A slow one is not given back. When the limit is reached, the photos wait until the next day, as when the model is off.
- When no model could be reached, or the key was refused, the photo waits and no attempt is counted. When a model gave an unusable answer or refused the photo itself (400, 413, 422), the attempt counts, also when the other model was down: otherwise one odd photo would hold up all the others.
- After a failure the service is left alone for 1 minute, then 2, 4, 8 and 16, until it answers again. So a day of failures is about 190 requests with two models, below the limit. Only the worker waits like this: a question that somebody taps for is asked at once.
- The JSON is asked for in words, because the forced format of OVH made the answers worse. A number may come as text ("13.5%"). What cannot be understood is stored as unknown.
- **Wine to a dish** is a question of its own kind. The models that read labels answer without thinking first, and their choice moved with the order of the list. `-food-model` names one model that thinks briefly (`reasoning_effort: low`). It has its own client, so its failure never pauses the labels. It has no substitute: no answer is better than red wine to shrimps. Without the flag, the models for the labels are asked. The questions count towards the same daily limit.
- There is no health check over the network: the service counts as up until it fails. It never falls back to the model on this machine by itself.

Dependencies:

- `modernc.org/sqlite`: SQLite driver without cgo, builds for arm64.
- `github.com/coreos/go-oidc/v3`: checks the signature and the claims of a login. It is the library in Cloudflare's own Go example. Security code is not written by hand when a maintained library does it.
- `golang.org/x/image/draw`: good downscaling, maintained by the Go team. The standard library has none.

Database: `~/.local/share/vinskap/vinskap.db`, directory mode 0700, outside the repo. WAL, `synchronous=FULL`, `foreign_keys=ON`. The app uses one single connection, so settings always apply and writes never compete. The connection is never held during a model call.

Backup: `vinskap -backup <folder>`, also while the app runs. Copying only the .db file while the app runs can miss the newest changes, because they are in the WAL file. It copies every home, the others into `homes/<number>/` in the same folder, and keeps the 30 newest (`-keep`).

Before a new version changes the tables, it writes a checked copy beside the database, such as `vinskap.db.version-9`. Without that copy it changes nothing and does not start. When the change is done, that copy and the newest of the earlier ones stay, for each home, and older ones are deleted. An app that does not change its tables deletes nothing. The nightly copies are apart from this.

## 3. Data model

Photos are stored in the database, not as files. A photo and its queue row are then saved in the same transaction, and a crash cannot separate them.

**photo**: one row per uploaded photo.

| Column | Meaning |
|---|---|
| id | |
| direction | `in` or `out` |
| upload_hash | SHA-256 of the file that was chosen on the phone, before the page made it smaller. UNIQUE together with direction |
| image, thumb | re-encoded JPEG: at most 1400 px, and 640 px. Turned upright by the EXIF flag of the upload. No metadata: only when it was taken is used, for a wine from somewhere else. At most 1000 new photos in a day for each home, front and back labels together |
| state | see section 4 |
| shelf | chosen shelf, may be set before the reading exists |
| attempts | number of bad answers from the model |
| no_auto | 1 after an undo: this photo never removes a bottle by itself again |
| created_at | |

**reading**: what the model read. Written once, never edited. `photo_id` is UNIQUE.
Columns: photo_id, model, raw (the answer as received, max 8 KB), producer, wine, cuvee, region, vintage, created_at.

**bottle**: one row per physical bottle, holding what the owner confirmed.
Columns: id, producer, wine, cuvee, region, vintage (null = not known), shelf, photo_id (the intake photo, shared by "one more" bottles without a photo of their own), in_cabinet, price (what it cost in kroner, null = nobody has said, see Priser in section 6; added in schema version 10), keep (1 for a wine that is saved for an occasion; added in schema version 11), drink_from and drink_to (the years that somebody in the house has set, null = ask the guide; added in schema version 12).

**wine_type**: what the model, or a person, says about a wine name: key (the group key of the confirmed text), kind, country, created_at, said (1 when a person has said it; added in schema version 17). What a person said is never replaced by the model. Asked once per wine by the worker, when no photo waits. "I do not know" is an answer and is kept. An answer that cannot be used is not: the wine shows as "Ukjent" and is asked about again after a restart. Never used to match or remove anything. Added in schema version 2.

**doubt**: the words of a reading that a second reading of the same photo did not find, one row per photo that was read twice. Only shown as a hint on the intake page. Added in schema version 3.

**back**: photos of back labels: id, bottle_id for a wine or drink_id for a bottle under Annet (exactly one of them), upload_hash (UNIQUE together with each), attempts, model, raw, vintage (null = not read yet, 0 = none printed or not asked about), grapes (JSON list), alcohol, size (centilitres) and age (years), where 0 means that it is not printed or not asked about, created_at, person_id, image, thumb. Read once, never deleted, never changes a bottle by itself. A bottle can have several, the newest counts. Added in schema version 5; drink_id, size and age in version 20.

**person**: who may use the app from the internet: id, email (lower case, UNIQUE), name, admin (1 for the owner), active, created_at. Never deleted, because the history points at people: taking away the access sets active to 0. `event.person_id` and `photo.person_id` say who did it. What happened before people existed belongs to the owner (schema version 6). They are empty when the app has no owner. A bottle that the app removes by itself is written for the one who took the photo. Added in schema version 4.

**tasting**: a wine that was drunk: id, event_id (the `out` event of a bottle from the cabinet, UNIQUE) or photo_id (a wine from somewhere else, UNIQUE), at, drunk (null = nobody has answered, 1, 0 = not drunk), place, and the name of a wine from somewhere else (producer, wine, cuvee, region, vintage). Every `out` event gets its row in the same transaction. A tasting whose event is undone is not shown. Added in schema version 7. A box of wine that is empty has a row with its own photo_id, so that photo has both a drink and a tasting.

**drink**: a bottle that is not wine: id, photo_id (the intake photo, UNIQUE), maker, name, kind (the words of the model, `label.DrinkKinds`), age, alcohol (typed by a person, or read by a hosted model: the model on this machine invents a percentage now and then, so its answer is not used), place_id (null until somebody has said it; a text on each bottle before schema version 15), level (3 full, 2 half, 1 nearly empty, 0 empty, null = a suggestion that has no place yet), level_at. Not in the event history: every change can be made again the other way. A photo with a row here never becomes a bottle in the cabinet. A bottle that was put in by mistake is off the list while its photo is discarded. Added in schema version 8. For a box of wine (kind "boxed wine", said by a person and never by the model) also opened (null = nobody has opened it), price (of the whole box in kroner, null = nobody has said) and size (centilitres), added in schema version 14. Since version 18 every bottle here can have a size, null = nobody has said, and since version 19 with decimals, because a half bottle is 37.5. A box without one counts as 3 litres. A bottle that becomes a box, or the other way, loses its size.

**model_use**: day and calls: the questions to a hosted model each day, for the limit. Added in schema version 9.

**score**: tasting_id and person_id (together the key), score 1 to 5, words, at. Can be changed, and taken away when it has no words: it is an opinion, not history. Added in schema version 7.

**wish**: something to buy: id, at, person_id, and one of bottle_id (a wine that was in the cabinet), tasting_id (a wine from somewhere else) or words. done is null while it is on the list. event_id is the intake that crossed it off: when that intake is undone, the wish counts as open again. Never deleted. Added in schema version 13.

**event**: append-only history.

| Column | Meaning |
|---|---|
| id, at | |
| kind | `in`, `out`, `undo`, `edit` |
| bottle_id | |
| photo_id | the photo that caused the event, if any. Empty for "one more" without a photo, so undoing the extra bottle does not reopen the photo |
| auto | 1 when the app removed the bottle without a tap |
| undoes | the event that is undone. UNIQUE |
| before | for `edit`: the old values as JSON |
| token | one-time form token for "one more". UNIQUE |

`bottle.in_cabinet` is only changed in the same transaction that inserts the event. A test replays the events and compares.

**place**: where bottles stand: id, name, wine and other (1 for what stands there, at least one of them), gone (1 for a place that was removed). Added in schema version 15.

**shelf**: id, place_id, n (the number from the top, UNIQUE in its place; 0 is a place without shelves), name (empty for "Hylle n"), gone. `bottle.shelf` and `photo.shelf` are the id. Added in schema version 15. Until then the shelves were a constant list in the code, 1 to 11 plus "Bunn" for the standing bottles under shelf 11. They are the shelves 1 to 12 of the first place, Vinskapet, and an id never gets another meaning.

Places and shelves are never deleted: the history names them. A bottle in the cabinet always stands on a shelf that is in use. The transaction that puts it there checks that, and "Angre", "Én lik til" and a bottle that was not empty, or is brought back to the list, bring a removed shelf or place back.

### Homes

A home is a household with its own bottles, photos, scores and people. It is one database file and nothing else: the first is the one given with `-db`, the others are `homes/2.db`, `homes/3.db` and so on beside it. There is no register of homes or of who lives where. The files are the list, and the people of a home are in its own `person` table, so nothing can get out of step.

**home**: one row: name, ready (0 until somebody has said where the bottles are), paused (1 when nobody gets in). Added in schema version 16.

An address belongs to one home at most. The check and the change happen under one lock. A closed home holds no address, so a home that was made with a mistake is closed and made again. It cannot be opened when somebody in it has come to another home. The first home cannot be closed. The owner of a home who adds an address that is taken is told that it belongs to a home, so one owner can find out whether an address is in use. That is accepted. A new home gets its number when it is complete: what a crash leaves is `new.db`, which is not a home. If one home cannot be opened, the app does not start, so that a new version that spoils a home is rolled back.

## 4. States

### Photo

    upload -> queued -> reading -> ready -> done
                 ^         |         ^        |
                 +---------+         +--undo--+
              model off, crash     ready <-> discarded

| From | To | When |
|---|---|---|
| (none) | queued | the upload is decoded and committed. Only then does the phone get an answer |
| queued | reading | the worker claims it, in upload order |
| reading | queued | the model is unavailable, saving failed, or the app restarts. `attempts` is unchanged |
| reading | queued | bad answer, or no answer in time from the model on this machine (60 s): `attempts` + 1. A hosted model that is too slow counts as off |
| reading | ready | a valid reading is stored, or `attempts` reaches 3 (then with no reading, for manual entry) |
| reading | done | direction `out` and the match is certain: reading, removal and state in one transaction |
| reading | done | the photo is of a wine from somewhere else: the reading is its name |
| ready | done | the owner confirms a bottle in, or picks a bottle to remove |
| queued, reading | done | the owner types the name of a bottle in instead of waiting. A reading that arrives afterwards is dropped |
| ready | done | the name of a wine from somewhere else is typed, after the model gave up |
| ready | done | a bottle that is not wine gets its place |
| done | discarded | a bottle under Annet was put in by mistake |
| done | ready | the event that the photo caused is undone. Sets no_auto |
| done | queued | the same, for a photo that was never read. Only from the first day, when "Én til" skipped the reading |
| ready | queued | "Les på nytt", offered when there is no reading. Sets `attempts` to 0 |
| ready, queued, reading | discarded | "Forkast". The photo is kept. A result that arrives afterwards is dropped |
| discarded | ready or queued | "Hent tilbake", depending on whether a reading exists |
| discarded | done | "Hent tilbake" of a bottle under Annet |

Every transition is an UPDATE with the expected old state in the WHERE clause. Changes to a bottle do the same with `in_cabinet`. Zero changed rows means someone else got there first: the whole transaction is rolled back and the page shows the current state.

"Never processed twice" means: one stored reading and at most one active event per photo. After a crash in the middle of a model call the model can be asked again, but only one result is stored.

### Bottle

`in` puts it in the cabinet, `out` takes it out, `undo` reverses the bottle's latest `in` or `out` event that is not already undone. An older event cannot be undone past a newer one. An undo cannot be undone; repeat the action instead.

## 5. Worker

1. On startup, bind the port first. If the port is taken, exit before touching the database, so a second copy on the same port cannot run. Two copies on different ports would read each photo twice, but store one reading.
2. Set every `reading` photo back to `queued`, at startup and before each new claim. Each home has only one worker, so a photo that is still `reading` then is a leftover.
3. While photos are queued, call the model's `/health`. If it does not answer OK, wait 10 seconds. The app never starts the model.
4. Process one photo at a time. A new upload wakes the worker at once. In a closed home nothing is read. What waits there is read when it is opened again.
5. When no photo of a front label waits, one photo of a back label is read. Three unusable answers, and it is not tried again. While the model is off it waits, and is tried again every 10 seconds. When nothing else waits, the type of one wine that has none is asked (section 3, wine_type).
6. An intake photo of a wine that is new to the cabinet is read once more, from the middle of the photo (70 % of the width, 85 % of the height), so that a label on the bottle beside it is cut away. "New" means that no wine has the name of the reading or looks like it. Words of the first reading that the second does not have are stored as doubt. Almost equal words count as equal, and country names in the region are left out. The first reading is always the one that is used. If the second one fails or takes more than 10 seconds, the photo goes on without it. A wine from somewhere else gets neither this nor the next question.
7. The same photo is also asked about the kind of drink (section 6, Annet). A hosted model gets that question and the second reading at the same time, so a new wine waits for two answers in a row and not three. A bottle that is not wine drops the second reading, which is then one question more than needed. The two are asked in turn by the model on this machine, which answers one at a time, and when so little is left of the daily limit that the extra question could take the place of one that is needed: three for each model in `-model-names`. The result is the same both ways. Measured on 2026-12-24 with 14 new wines, old and new in turn: 2.9 seconds against 3.9.

Measured on 2026-12-23 with the first photo of each of the 22 wines: the one wrong label (Riesling, with the region of its neighbour) was flagged, and one right label (Lagunilla) was flagged too. With the model on this machine it adds 2 to 3 seconds for a new wine and nothing for the others. It does not find a name that is cut off by the curve of the bottle, a name in the wrong field, or a name that is only half read.

## 6. Screens (bokmål, phone first)

The look comes from the cabinet: dark, with oak as the accent, white shelf labels, and the photos. The home page is a list of wines, not a drawing of the shelves: almost every question starts from a wine, and small photos without names say nothing. Dark only. The app can be added to the home screen of the phone. A name printed in capitals is shown as ordinary text, but stored as confirmed.

Nothing that can be tapped looks like a text link. What leads on or does something is a button: filled for the main ways, only an outline for the rest. What folds out is an outlined button with an arrow. Rows with a photo, tabs and sorting keep their own form.

Two large camera buttons, "Inn" and "Ut", stay at the bottom of the screen, within reach of the thumb, with "Flasker" and "Drukket" on each side. They are left out where a photo waits for a choice, on Rett flaske, Baksiden, Historier and Velkommen, on a page that refreshes itself, and when something went wrong.

**Flasker** (home). The title is the name of the home, which its owner chooses. At the top "Leksikon", with its name and not only an icon: when the lexicon was behind a line called "Druene", a person who had not seen it before could not find it. Next to it the clock and the cog. Waiting photos, if any ("2 bilder inn venter på deg", "1 bilde ut venter på deg", "3 bilder venter på å bli lest"). A bar with the number of bottles per type of wine, where a tap on a type shows only that type. A long name has a line of its own above the buttons. Search, which says how many bottles and wines there are to search in. It is above "Hva skal dere spise?", which is out of the way while somebody searches: somebody once pasted the name of a wine into the question, because that was the first field on the page. Then one row per wine: label, producer, type, name, vintage, number of bottles and the shelves. Sorted by number, shelf, what must be drunk first ("Drikk nå"), producer ("Navn"), price or last in. Sorted by price, the cheapest comes first, the price stands where the number of bottles was, and wines without one come last. No other view of the list shows prices, apart from Handleliste, and Vin til maten when it was asked for something cheap: guests see the app too. Sorted by shelf, a wine is listed under each of its shelves and free shelves are shown too. The type comes from a person who has corrected it, otherwise from the guide, otherwise from the model. The search also knows the country, the area, the grapes and the food of the type of wine, from the guide ("tempranillo", "spania", "lam"). It narrows the list while typing: every word must match the start of a word, accents do not matter, and a short number must match exactly. "Velg fra bilder" covers photos taken while the app could not be reached.

**Priser.** What a wine cost, in whole kroner. Reached from Flasker sorted by "Pris", with "Legg inn pris på N viner" or "Endre prisene". Always optional, and about is good enough. It is there to find a cheap bottle for a trip or for sangria.
- The price is for the wine and not for the bottle: it is saved on every bottle of it (`bottle.price`), and is that of the newest bottle that has one, drunk or not. So one more bottle, a corrected name and a wine that is bought again need no new answer. Another vintage is another wine. A bottle that was counted as the wrong wine, and is corrected to one that is there already, leaves the price, the years to drink it and "Spares" behind with the wine it was taken for. Only a bottle that was alone under the wrong name brings them along.
- The receipt of an intake asks "Hva kostet den?" when the wine has none. The page of a wine has it below the text, folded, and under it the button "Søk hos Vinmonopolet".
- One page has a field for each wine in the cabinet, those without a price first, with a button that searches at Vinmonopolet, the name of the wine before the producer. Nothing is looked up: their open service has no prices, and their terms forbid the rest. The model is never asked, because it would make them up.
- On that page a price saves itself when its field is left. Each field also sends what the page showed, and only a changed one is saved, so two people can fill it in at the same time.
- A price is not in the history, and a change writes no event.

**Når den bør drikkes.** The years a wine is at its best.
- The guide knows how many years after the vintage a type of wine is typically should be drunk, each with a source (`guide/entries.go`). Few sources say from which year, so most types only have "innen 2028". A type has no years when no good source was found, or when it is too wide: red Rioja without a class holds both everyday wine and wine to keep. All years were checked against published drinking windows on 2026-12-31. What was found, and which types had too little evidence, is at the end of `docs/type-facts.txt`. The page says that it is worked out from the type and the vintage. It is never taken from the model.
- Somebody in the house can set other years on the page of the wine, or only the last one. Those count instead, for every bottle of that wine and vintage, and also for a wine that the guide does not know.
- "Kan ligge" before the first year, "Klar nå" in between, "Drikk snart" in the last year, "På tide" after it.
- "Drikk nå" sorts the list by the last year and shows it where the number of bottles was. Wines that nobody knows it for come last, the oldest vintage first. It took the place of the sorting by vintage: six choices are what fits on a line.

**Spar på den.** One tap on the page of a wine marks it for an occasion, so that nobody opens it by mistake.
- The mark is for the wine: every bottle in the cabinet, and those that come in later. When the last one is gone, so is the mark. It is not in the history.
- "Spares" stands wherever a bottle is picked: the list, the shelf and the candidates. The page of the wine says "Dere sparer på denne.", and "Ikke spar på den lenger" takes the mark away. "Vin til maten" leaves these wines out and says how many, unless every wine is saved.
- Taking one out is still one tap, also by photo. The receipt then says that it was to be saved, next to "Angre".

**Vin til maten.** "Hva skal dere spise?" on Flasker. The model picks at most three wines, the best one first, each with one sentence on why. A link such as `/?rett=Torsk` fills in the field, for another app that knows what is for dinner. It never asks the model by itself: somebody must tap "Finn vin", because each question costs a little.
- It gets a numbered list of the wines in the cabinet, with what the guide says about the taste and food of each type, and answers with numbers. So it cannot suggest a wine that is not there. A number outside the list is dropped, and "no wine suits this" is an answer.
- Each suggestion shows the shelf and the bottles left, and says "Siste flasken" when it is the only one. The numbers are those of now, also when the page is opened again later. A tap opens the wine. Nothing is taken out from here.
- What they said themselves counts, and the app does that, not the model. A wine that one of them gave 2 or less on average is not in the list, unless there is nothing else, and the page says how many. A wine with a word of the dish in what they wrote ("Passa godt til Lutefisk") comes first, also when the model did not think of it, unless they disliked it that time. Words about how it was made or what kind of wine it was do not count: "taco, uten rødvin" must not find a red wine. Each suggestion shows their scores and words. Scores and words are not sent to the model: it then took wines with a 5 that did not suit the dish (measured on 2026-12-25, see `web/food.go`).
- Cheap when it should be: with "sangria", "gløgg", "hytta", "tur", "billig", "rimelig" or "ikke dyrt" in the text, the model only gets the cheapest third of the wines that have a price, and at least three. The page says up to which price and shows the prices, and "Ta med de dyrere også" asks again with all of them. When the model picks none, the cheapest three are shown, an open box first. When it does not answer, the page says so. The prices are not sent. Measured on 2026-12-25, see `web/food.go`.
- "Avbryt" on the waiting page, or Escape, stops the question and keeps the text. On a photo it leads to Flasker, which shows the photo when it had arrived.
- Two vintages of one wine count as one, the oldest: otherwise they took two of the three places.
- A wish about the wine can be part of the text: "taco, uten rødvin".
- The last 50 answers are kept in memory, so that the way back from a wine does not ask again. After a restart the page leads to Flasker.
- Bottles under Annet are not suggested, but a box of wine is. One that is not opened is a wine like the others. An open one should be drunk, so it comes first when it suits the dish: the model is asked about it in a question of its own, at the same time, and it counts when a wine of the same colour is among the ordinary answers. That is one more question of the daily limit while a box is open. When little of the limit is left, the bottles are asked about first. Its price is that of a bottle of it. When the text asks for something cheap, an open box without a price takes part too. Measured on 2026-12-25, see `web/food.go`.
- Measured on 2026-12-23 with 24 wines and 33 dishes, with the answers written down first: `gpt-oss-120b` had a fitting first wine for 61 of 66 questions, in two orders of the list, and no clearly wrong wine. The five others were red wine to pinnekjøtt, fårikål and ribs. Through the app: 30 of 33, 3.3 seconds, 6.2 at most.

**Bilde, inn.** Photo, shelf buttons, reading.
- Reading not finished: the shelf buttons work at once and store the shelf on the photo. The page refreshes itself every 2 seconds only while the model answers. Otherwise it says "Etiketten kan ikke leses akkurat nå. Bildet er lagret." and stays still. The pages never say "modellen": the word means nothing to a guest. A page with text fields or a camera never refreshes itself. "Skriv inn selv" opens the text fields instead of waiting, and the line on Flasker about photos that wait for the model leads to the one that has waited the longest.
- Reading finished, no shelf yet: the name is shown large, and the filled-in fields are under "Rett teksten". A shelf tap saves the bottle.
- Reading finished, shelf chosen earlier: one "Stemmer" button saves the bottle. If the photo does not come straight from the camera and more intake photos wait for confirmation, the next one opens, with a line about the bottle just saved and its "Angre".
- No reading after three tries: "Fikk ikke lest etiketten. Skriv inn selv.", with the text fields open and "Les på nytt". On the way out, there is only "Les på nytt" and the shelves.
- The shelf buttons show how many bottles each shelf holds. A shelf that has the same wine already is marked, and shows how many of that wine instead.
- With more than one place for wine, the places are above the shelves. The page opens on the place of the chosen shelf, otherwise on the one where the last bottle was put, so the ordinary intake takes no extra tap. A place without shelves has one button. A shelf that was removed while the photo waited is not chosen any more.
- A shelf tap from a page that was rendered without the reading only stores the shelf. The server never confirms text that nobody has seen.
- The cabinet holds a wine that looks like the reading but has another name: a button "Samme som ..." with its photo fills the form with that name, so that equal bottles count together. It saves nothing, unless the shelf is already chosen: then one tap saves the bottle under that name. It is the main button, and the other way to save is called "Ny vin": in a replay of the 55 bottles it was offered 13 times and was right every time, while three bottles of one wine had been saved under two names because the main button said "Stemmer". It is not shown when a wine with exactly the read name is there, when only a word is shared, or when a vintage was read and differs.
- The second reading did not find a word again: "Sjekk mot etiketten: Kalkstein" under the name. It never stops the shelf tap.
- A missing vintage gets its own field, marked "Ingen årgang lest". It may stay empty.

**Bilde, ut.** While reading: "Leser etiketten". Until the photo is read, "Forkast og velg fra hylle" leads past it, which is kept, to the list sorted by shelf. Then the receipt (certain), the candidates (uncertain), or "Fant ingen treff" with the shelves as a way onward. When the words fit a bottle under Annet, the page asks "Er det denne, under Annet?". A tap discards the photo and opens that bottle, where "Tom" is. "Den står under Annet" leads to the whole list. Candidates show the shelf first and large, because it is often the only difference, then name, vintage and number. One tap removes. While an intake is not confirmed, the page says that nothing is taken out by itself, and leads to that photo. The list is recalculated each time the page opens, but opening a page never removes anything. The way onward through the shelves carries the photo along, so picking a bottle there also finishes the photo.

**Hylle.** The wines on one shelf, equal bottles as one row with their number. A tap on a row opens the wine, and its own button "Ta ut" removes one bottle and opens the receipt. With an out photo in hand, a tap on the row picks the bottle.

**Vin.** One bottle: a large photo, the name, and the shelves where the same wine is, with a photo of each bottle. "Ta ut" removes the bottle that is shown, or one of the bottles on another shelf. Above them, right below the name, "Drukket før": day, vintage, scores and words of the same wine, of any vintage, when it has any. With more than three, the last two are shown and the rest is folded, so that "Ta ut" is not far away. Below: what is typical for the type of wine, from the built-in guide (package `guide`), never presented as facts about the bottle. A few entries are about one product, such as Completo, and say so. A wine outside the guide gets type and country from the model, marked as a suggestion until a person has said it. For 14 kinds of country and color it also says which grapes are common there ("Tempranillo, Garnacha og Bobal er mye dyrket i Spania"), and for red, white and sparkling wine the usual temperature. That is about the country and not about the bottle, and the page says so. It has no taste, no food and no years, because nothing of that is true for all red wine from Spain. Such a wine is not a type: a type would hide the grapes that its label names.

The grapes and the area of the wine are links to the lexicon, and "Fortell om vinen" opens the cards about them. A wine without a known grape or area has neither. The button is also on the receipt of a bottle that was taken out, and on its page under Drukket: that is when it stands on the table. The photo of the back label comes after the text.

**Druene.** The lexicon: 36 grapes (package `guide`, `grapes.go`). Reached from each wine, and from "Leksikon" at the top of Flasker. Two views: paintings, with the most bottles first and those that are not in the cabinet under "Flere druer", and all of them as the wine in the glass, from pale to dark. A grape has a page with its painting, how to say the name, what to look for ("Se", "Lukt", "Smak"), stories with their source, serving and food, the bottles that are mostly made of it, and the bottles that may have some of it. Which grapes belong to a type of wine is in the guide (`Main`, `Also`), so the numbers follow the type of wine, not the label of the bottle. A wine outside the guide counts for the grapes that its label names, or for the grape that its area stands for, such as Chianti. The producer does not count. The paintings are in the public domain, CC0 or CC BY-SA 4.0, with the credit on the page. A grape without a free painting shows the glass. The colors of the glass are approximate, and the page says so.

**Områdene.** The second part of the lexicon ("Druer | Områder | Ord | Brennevin"): 24 wine areas, those of the cabinet first and the others under "Flere områder". A picture, land and weather, the grapes, the words on its labels, stories with their source, and the bottles in the cabinet that come from there. The area of a wine is that of its type in the guide, otherwise the one that the label names; the producer does not count. "Ord" holds the words that mean the same everywhere (DOCG, AOC, brut and extra dry), and then those of each area: open for the areas in the cabinet, folded for the others. Facts and sources are in `docs/area-facts.txt`.

**Brennevinet.** The fourth part of the lexicon: 40 types of drinks that are not wine, in seven groups, each with the number of bottles at home that are not empty. "Leksikon" at the top of Annet leads here, and at the top of the wines it leads to the grapes. A type has a page: how it is made, what the law asks, taste, serving, the words on the label with the ages behind them (VSOP, reposado, bottled in bond), stories with their source, and the bottles at home. The page of a bottle shows the short version under "Typisk for …", and says that it is about the type and not about that bottle.
- The type is found from the kind that the model gave, the name and the maker (`SpiritOf`). Unlike for wine the maker counts, because many labels say "Lagavulin" and not "Islay". The name counts before the maker: William Grant & Sons makes Glenfiddich. When a label says no more than an unknown maker and "Islay", the name is "Islay", so that the bottle has a type. A bottle that fits nothing for sure has no type, and shows nothing. Gin, vodka, rum, tequila and liqueur have a wide type for the rest.
- How long an open bottle keeps is there only for Scotch, cream liqueur and vermouth. For the others no good source was found, and the sources that exist disagree.
- A well-known story that turned out to be wrong is told as that: the casks of Linie that came home unsold, Mendeleev and the 40 percent.
- Facts, sources and what the check found are in `docs/spirit-facts.txt`. Tried on the 419 best-selling names that are not wine at Vinmonopolet in 2025: 359 have a type. Most of the others are soju, canned drinks, and sweet fortified wine.

**Historier.** One story per card with large pictures, to show to guests: about the grapes and the area of one wine (in the cabinet, taken out, or from somewhere else), about one grape, about one area, or about everything in the cabinet, also what only a back label tells, from "Historier" at the top of the lexicon, and "Lukk" leads back to that page of it. With nothing there to tell about, as in a new home, it is the whole lexicon. A swipe or "Neste" turns the card. A story that two grapes share is told once. About everything in the cabinet, the cards are shuffled each time: with a fixed order, the same story always came first. It needs no JavaScript.

**Kvittering.** What happened, how many equal bottles the shelf now holds ("Hylle 4: nå 5 stk"), with "Angre", the camera button for the next bottle, and after an intake "Én til, hylle N". After a bottle is taken out, "Ta ut én til" takes the next equal one from the same shelf, when there is one. "Én til, hylle N" opens the camera for the next bottle on the shelf. The label is always read: the same wine, by the rules under "Certain", is saved without a question, and any other wine opens the intake page with the shelf already chosen. A special cuvée whose name was not read looks like the ordinary wine, so when the label also fits another wine in the cabinet, the receipt asks "Kan det være en annen vin?", and one tap changes the bottle to that wine. It is asked once, right after the photo. On 2026-12-24, with the 55 bottles in the cabinet, 43 would be saved without a question and none of them would be asked about. "Én lik til, uten bilde" adds one more of the same wine and shares the photo. When the label has no vintage, the next bottle gets the vintage of the last one, because most often that is right. Nobody has seen it on that bottle, so the receipt says "Årgang 2024 er kopiert", and one tap changes it to the year before or after. "Et annet år" opens the form. On 2026-12-23 four Muscadets had been saved with the wrong year this way.

On the pages where the photo is compared with the text (intake, out, receipt, edit), the whole photo is shown, without a crop or a fade. A tap opens it in full size.

**Rett flaske.** The same form as intake: text, vintage, shelf, and also the type and the country. Reached from "Rett navn, type eller hylle" on the page of a wine, and from "Et annet år" on a receipt. A shelf button saves changed text too, and says so. It leads to the page of the wine.
- It changes one bottle. When there are several equal ones, on any shelf, one tap ("Rett navn og årgang på alle 4 like flasker") corrects all of them. Only the one that was opened is moved. It is off from the start: the others may be right.
- The type and the country belong to the wine, so they count for every equal bottle. Another vintage is another wine. They win over the guide and the model, follow the wine to a new name or year, and are not in the history.
- The form also sends what the page showed, and only what was changed is saved. Two people can have the same bottle open: the one who moves it does not take back the year that the other one corrected. The page under Drukket does the same.
- Stored as an `edit` event with the old values, one for each bottle. Its receipt shows what was there before, and "Sett tilbake til det som sto før" puts it back, as long as nothing about the bottle was corrected after it.

**Baksiden.** Optional, and never a step in the ordinary intake: "Bilde av baksiden" on the receipt and on the page of a wine. For one bottle, not for all that look the same: two vintages of a wine can have the same front label. The model reads the vintage, the grapes and the alcohol. When the vintage differs from the one that is saved, one tap changes it ("Endre fra 2024 til 2025") and another leaves it. The value comes from the stored reading, and the change is an ordinary `edit` event. From the receipt, the way back is the receipt, where the camera for the next bottle is. Once there is a photo, a row with what was read stands in place of the button and leads to its page, where "Nytt bilde av baksiden" takes another. Measured on 2026-12-23 with eight labels from the cabinet, through the app: vintage 8 right, grapes 7 (one missed, none invented), alcohol 7, 3.4 seconds each.

**Steder.** The places of the house: wine cabinets, fridges, a cellar, a liquor cabinet. Reached from Flasker sorted by "Hylle", from Annet sorted by "Sted", and from Administrasjon. Everyone with access can change them.
- A place has a name, what stands there (Vin, Annet, Begge), and 0 to 40 shelves, which can have names. 0 is a place without shelves. Bottles under Annet stand in a place, not on a shelf.
- Shelves are added and removed at the bottom. A shelf or a place with bottles cannot be removed, and neither can the last place for wine. A place that gets shelves later keeps what stood there without one until it is moved.
- A shelf is called "Hylle 4" as long as only one place has shelves, and "Kjøleskapet 4" after that. "hylle 4" in the search finds both.
- A new name typed for a bottle under Annet makes a place.

**Velkommen.** The first page of a new home, once: a cabinet, a fridge, or a place without shelves, and how many shelves. It also says that the label photos go to a service in France, and that the one who runs the server can read the files.

**On the phone.** A card on the front page tells how to put the app on the home screen. It comes when there is a bottle, and never again after "Ikke nå" or in the installed app. On Android it is a button, when the browser says that it can. On an iPhone it is three steps, because a page cannot do it there.

**Alle hjem.** Reached from Administrasjon. For the one who runs the system: the owner of the first home, who is the one given with `-owner`. For anyone else the page does not exist. Each home with its name, its people and their addresses (they must be let in at Cloudflare), when it was last used, its size, the questions to the model today and the newest copy. Never what is in it or how much, and there is no way in. A form makes a new home and shows a text to send. "Steng" closes a home for everyone in it, from the next request, and "Åpne" opens it again.

**When something is refused.** The page says what that form needs, and "Gå tilbake og rett" leads back to it with everything that was typed. The browser would forget it, because the fields ask it not to suggest old words, so `app.js` keeps it in the tab until the next page.

**Back.** One press on "back" after a save leads to the page before, however many times something was saved. `app.js` sends the form itself, with the header `X-Save`, and the server answers 204 with the next page in `X-Next`. The same page takes the place of the old one in the history. A page for editing (`/bottle`, `/back`, `/sted`) or for a photo (`/photo`) does not stay in the history after its form is saved: when the save leads to the page it was opened from, the browser goes back there, and otherwise the next page takes its place. A browser without the Navigation API cannot tell which page is behind, so the page it was opened from may come twice there. A page that the phone kept in memory is loaded again when something was sent from this tab since, so that it never shows the old text. A form that is refused is sent again by the browser itself, because nothing was saved. When the login has run out, the page is loaded again: it leads to the login and back, with what was typed still there, and nothing is sent until the next tap. Without an answer, the page says so and keeps the text: it may have been saved all the same, so nothing is sent twice by itself. While one save waits for its answer, another is not sent. On a page that refreshes itself, and on an iPhone before iOS 16, the browser sends the forms as if there were no JavaScript.

**On the way to the phone.** The app compresses its pages itself, to between a quarter and two fifths, because Cloudflare leaves a page with `no-transform` as it is. A photo that the phone has is shown at once for a year. When it is more than a day old, the phone also asks in the background whether it is still the same: after a restored backup a number can belong to another photo, and then the new one is there the next time. After a new login the phone asks about each photo again, because the cookie is another one.

**Waiting.** What was tapped stays pressed. After half a second a thin line moves along the top, for saving and for moving between pages, and after ten seconds it says "Treg forbindelse, venter fortsatt". Before half a second there is nothing, because a line that flickers feels slower than none. A browser without the Navigation API shows this for saving only. Photos and wine to a dish cover the page instead, with "Avbryt".

**Annet.** The other half of Flasker ("Vin | Annet"): bottles that are not wine. They are opened and stand for months, so what counts is how much is left and where they stand, not a vintage and a shelf. Over the list is a bar with a colour for each kind, as for the types of wine, but with the most common first. The names below it are on one line that goes on past the edge of the screen, because ten kinds take three lines on a phone. A tap on a kind shows only that, and a second tap shows all. Empty bottles do not count in the bar.

- *In.* The same "Inn". When the reading looks like nothing in the cabinet, the model is asked what kind of drink it is. Wine and anything without alcohol goes on as before. For the rest, the label is read once more as a spirit, with its age and percentage, and the page asks where the bottle stands: one tap on a place, or a new name. The model can be wrong both ways, so the pages have "Det er en vin" and "Det er ikke vin". The second one asks the model again, for the kind and for the label as that of a spirit, and waits up to 8 seconds. Without an answer, the words that were read as a wine stay, and the person says what it is. Measured on 2026-12-23: 12 of 12 spirits seen, none of 55 wines taken for one, the kind right on 11. The 56 bottles that the owner put in the same evening: none taken for a wine, and all 31 percentages that can be read in the photo right. A percentage is used only from a hosted model and only when a name was read: the model on the PC invents some. The producer is what the label calls it, often only the brand. Models that were asked who makes a bottle were wrong and sure of it (one took Mac-Talla for The Macallan), so "Rett teksten" has a link to the search at Vinmonopolet, where a person can check. It has the name only, or the producer when there is no name. The shop wants every word to match and often has another producer: "Gammel Opland Oplandske Spritfabrik" did not find Gammel Opland. Tried on the published list of 2025: of the 21 spirits in the cabinet that have a name and are on it, all match by name and 6 with the producer added. A name that says little ("The Original") finds others. The size can be typed there too, such as 35 cl: a comma or a point, at most two decimals, with or without "cl", up to 2000. The model is not asked for it here, because the front label seldom says it: see *The back*. A name that only says the type ("Single Malt Scotch Whisky") or repeats the maker is left out.
- *Is it this one?* When the name is that of a bottle in the list that is not empty, the page asks "Er det denne flasken?" above the places. A tap drops the new photo and opens that bottle. Without it, the photo is a new bottle, at no extra tap: two of the same are common.
- *One bottle.* Four buttons say how much is left: Full, Halv, Snart tom, Tom. An empty bottle leaves the list and stays under "Tomme flasker", from where another level brings it back. One that was put in by mistake is taken off the list with "Lagt inn ved en feil? Fjern". Its photo is then among the discarded ones, and "Hent tilbake" there brings the bottle back as it was. "Flytt den" gives it another place.
- *The back.* Optional, and never a step of the intake: "Bilde av baksiden" on the page of a bottle. The model reads the size, the percentage and the age. What nobody has said is saved by one tap ("Lagre 70 cl og 10 år"). What differs from what is saved has a button for each ("Endre fra 43 % til 40 %"), and changes only by that tap. The size is copied as printed and turned into centilitres by the app: asked for centilitres, the model invented "70" on 17 of 48 labels. Measured on 2026-12-31 on 48 photos from Open Food Facts, through the code of the app: size, percentage and age right on all of the 29 that show a back label, and nothing invented on the others. 22 of the 29 print the size. A box of wine has no such button: its size has a form of its own.
- *The list.* By kind, by place, or the nearly empty ones first, with their number. It has a search too, for the name, the kind or the place.
- *A box of wine.* It stands open for weeks, so it is here and not on a shelf, and does not count among the bottles of the cabinet. "Det er en boks" on the intake page, then the place. The model is not asked whether it is a box. The page also has the price of the whole box, the size (3 litres until somebody says otherwise), the price per bottle, and the day it was opened: "Åpnet i dag", a date, or by itself the first change from "Full". Back to "Full" takes such a day away again, but not one that somebody gave. The app does not say how long an open box keeps, because that is printed on the box. "Tom" leads to its page under Drukket, with the scores and "Kjøp igjen". When it was not empty after all, that page goes away, unless it has a score or is on the shopping list. A new box crosses its wine off the shopping list, also when the area was read in another way, and a wine that is in a box is not "Tomt for".
- *Not there.* "Ut" never takes one of these out by itself, it only leads to the bottle. There are no scores for them, except for a box.

**Drukket.** What was drunk, newest first, with a column of scores per person with access and what they wrote below. The place is shown when it was not at home. It has its own place in the menu at the bottom.

- *The question.* An hour after a bottle is taken out, the front page asks how it was: five glasses per person, and one tap saves. Two people share a phone at the table, so each may answer for the other. The question goes away when everyone has answered, or with "Ferdig" or "Ikke drukket" (a gift, a broken bottle). With several bottles, the last one is asked about first. After a week it stops asking, and the wine can still get its scores from the list. A tap on the glass that is lit takes the score away, for a tap on the wrong person, and the question is open again. It does not when the person has written something: words are not lost with a tap.
- *One wine.* The photo, the scores, a few words per person, "Kjøp igjen", the place, and the bottles of the same wine that are left. The name, the place and the day can be corrected, together or not at all, also for a bottle from the cabinet: one that was opened later than it was taken out. A new name for such a bottle is in the history as an edit. The receipt of a bottle that was taken out leads here too, for those who will not wait an hour.
- *Not drunk.* What was marked with "Ikke drukket" or "Fjern fra lista" is folded at the bottom of the page. A score brings it back.
- *From somewhere else.* "Drukket et annet sted" takes a photo of the label. It goes through the same queue, and its state ends in `done` with the reading as the name: there is no shelf to choose, so there is nothing to confirm. The scores do not wait for the model. Such a photo never becomes a bottle, and does not stop an automatic removal. The second reading is skipped. A file that was used for "Inn" before opens that photo again and is not logged. The day is when the photo was taken, if the camera wrote that in the file, and today otherwise. It can be corrected with the name and the place. A day that has not come yet, or is before 2000, is never saved. A bottle from the cabinet was drunk the day it was taken out, until somebody says otherwise.
- *Order.* Newest, best liked, or by one person. "Newest" has a line per bottle. The others have a line per wine, all vintages together, with the average of each person, how many times it was drunk, and the last words about it. The best liked is the one with the highest average from the person who liked it least, then the sum. Somebody who has not said anything does not count. A wine without a score comes last. The first 100 in that order are shown, and "Vis alle" shows the rest in the same order. The number at the top counts all.

**Handleliste.** Next to Drukket: what to buy, and what to try. One list, for wines and for anything that is typed.

- "Kjøp igjen" is on the page of a wine that was drunk and on the receipt of the last bottle, "Sett på handlelista" on the page of a wine. The page comes back at the button, which now says "Står på handlelista". A wine is on the list once, whatever the vintage.
- "Tomt for, og godt likt": wines that are gone, and that everyone who scored them gave 4 or more on average, the ten best. Nobody has to think of them. One that is on the list, or was crossed off after the last bottle was drunk, is not offered.
- A wine is crossed off by itself when a bottle with the same name comes in, of any vintage. "Angre" on that intake puts it back. When the label was read wrong, correcting the name of a bottle in the cabinet does the same, if the bottle came in after the wish was made. A wine that was crossed off under the wrong name is back on the list, unless another bottle of it came too. "Kjøpt" does it by hand. For two weeks "Legg tilbake" can take that back.
- The list shows the price that they typed, the scores, and a button that searches at Vinmonopolet, as on Priser. Nothing is looked up.

**Siste.** From the clock at the top of Flasker. The newest 100 events, all of them with "Vis alle", and all discarded photos. "Velg fra bilder" is here too. A time from another year shows the year. "Angre" is in the list for one day. After that it is on the receipt, one tap further in: undoing an old removal hides the scores of that wine, and an undo cannot be undone. So "Angre" on a bottle with scores asks first, wherever it is tapped. When more than one person has used the app, each event says who did it.

**Administrasjon.** For the owner of the home only: the first person in it, from the cog at the top of Flasker. For anyone else the page does not exist. Who has access, with a form to add someone and a button to take the access away. That one asks first, because the scores of that person go out of sight. Somebody new gets a text to send, as under Alle hjem: the app sends nothing by itself. The name of the home and the way to its places and shelves are here. Whether the model answers, with a hosted model the number of questions today and the limit, the day of the newest daily copy (marked when it is two days old), and the last five events. The one who runs the system also sees whether the app is open to the internet, and a warning on both halves of Flasker when the copy is missing or that old.

JavaScript: one small file that submits the form when the camera returns a photo and covers the page while it uploads. It makes the photo smaller first, at most 1400 px, so that a poor connection carries a few hundred KB and not several MB. The hash of the file from the camera goes along, so that the same photo is known when it is sent again. For a wine from somewhere else, so do the first 70 KB of that file, which say when it was taken. A browser that cannot do this sends the file as it is. It also runs the search, and saves a price when its field is left. It brings back what was typed in a form that was refused, sends the other forms and shows that the page waits, see "Back" and "Waiting" in section 6. It enables the button again on `pageshow`, so the phone's back button does not leave it dead. Without JavaScript an ordinary submit button does the same.

A POST that saves answers with a redirect to an ordinary page. `app.js` gets 204 instead, see *Back*, and a refused form gets a page that says why. A form that made an event and is sent again leads to its receipt, which says "Allerede registrert".

## 7. Matching rules

Input: a new reading and all bottles in the cabinet. Output: `certain` with one bottle, or a ranked candidate list that may be empty.

### Preparing the text

1. Lower case, accents removed (é to e, ø to o, ß to ss), punctuation to spaces.
2. The words from producer, wine and cuvee form one set, because the model moves names between those fields.
3. Region words are neutral, because the model adds regions that are not printed and moves "Rioja" between fields. Every word found in the region field of either side is removed from both sets before they are compared.
4. Dropped: articles, prepositions, single letters except digits and the Roman numerals i, v and x (Bin 2 is not Bin 8, Faustino I is not Faustino V). Any other letter that stands alone does not count in the score, but must be equal on both sides for a certain match and for one group (Cuvée A is not Cuvée B). Elisions (d'Asti), abbreviations (S.A.) and small words (e, y, o, a) are dropped. Also dropped: legal phrases such as "denominazione di origine controllata", and a year equal to the vintage. Kept: Reserva, Gran Reserva, Riserva, Crianza and similar, because they tell bottles apart.

### Scoring

Score = 2 x words in common / (words on one side + words on the other). A bottle is a candidate from 0.6 and up, a number set by the unit tests before any second photo was read. Words of five letters or more can match approximately (edit distance at most 25 % of the longer word). Words with digits must match exactly: Gran Reserva 904 is not 890.

Each bottle is scored against its confirmed text and against its original reading, and the best score decides whether it is on the list and where. An earlier "Cymarque" thus helps a new "Cymarque" even though the confirmed text says "Cynanque". Only the confirmed text can make a match certain.

When nothing reaches the threshold, up to five lines, one for each wine and shelf, that share at least one word are shown as guesses. A guess is never certain. The list is empty only when no word is shared.

Bottles with the same confirmed words, region and vintage form one group. Bottles in a group are interchangeable.

### Certain

The app removes a bottle by itself only when ALL of these hold:

1. Exactly one group in the whole cabinet is a candidate.
2. No other group contains all the words of the reading, or has all its words contained in the reading, whatever its score. Such a group is also shown on the list. Otherwise a reading that lost "Selección Especial" would remove the ordinary Muga.
3. The words are the same, exactly, on both sides after preparation, and at least two words remain. An approximate word means uncertain. So does a region that the other side does not account for, when that happens on both sides or when the region is also part of the name: "Marchesi di Barolo, Barbaresco" and "Marchesi di Barolo, Barolo" must not become equal because regions are neutral. An invented region on one side only is accepted.
4. The vintage agrees according to the table, for every bottle in the group.
5. All bottles in the group are on the same shelf. Otherwise the shelves are shown and the owner taps one.
6. The reading was stored within 30 seconds of the upload. A photo that waited longer gives a list, because the bottle may already have been removed through the shelf page.
7. No bottle that the reading fits, as a candidate and not only a guess, was taken out during the last 10 minutes, unless that was undone. This catches a photo taken again after a lost connection, also when the same wine is saved with another region.
8. No intake photo for the cabinet is waiting. The bottle in hand may be the one that is not confirmed yet.
9. The photo does not have no_auto.

The check and the removal happen in the same transaction.

| New reading | Bottle | Result |
|---|---|---|
| 2021 | confirmed 2021 | agrees |
| none | intake reading also had none | agrees |
| none | intake reading had a year | uncertain |
| none | no intake reading, confirmed vintage empty | agrees |
| none | no intake reading, confirmed vintage set | uncertain |
| 2021 | confirmed vintage empty | uncertain |
| 2021 | confirmed another year | conflict: shown last, never certain |

Two vintages of the same wine in the cabinet always give a list, with the vintage that was read on top. A misread year would otherwise remove the wrong bottle without anyone noticing.

Known residual risk: the app can still remove a wrong bottle when three things coincide. The bottle in hand is not registered, its producer is named after a region (Marchesi di Barolo), and the model gives the appellation only as the region. Closing this would turn every invented region into a list. The receipt shows what was removed, and Angre reverses it.

A wrong removal is worse than an extra tap. When a rule is in doubt, the answer is the list.

## 8. Failure cases

| Case | What happens |
|---|---|
| Model off | photo queued, shelf can be chosen, shown as waiting |
| Model loading (503) | same as off |
| Hosted model down, key refused or daily limit reached | same as off |
| Model hangs | 60 s timeout, counts as an attempt, 3 attempts then manual entry. Hosted: 15 s, then the next model, then the photo waits |
| Invalid JSON, wrong types, huge answer | 64 KB limit, counts as an attempt |
| "null" as text, blank text | stored as empty |
| Vintage outside 1900 to this year | stored as null |
| App or PC crashes during upload | the phone gets no confirmation, nothing half-saved |
| App crashes during a model call | back to queued at startup |
| App crashes after a removal | the transaction is either complete or absent |
| Same photo sent twice | same hash and direction: the existing photo page opens. The file is not decoded again |
| Double tap on shelf, Stemmer or a candidate | the second finds the photo done and shows the same receipt |
| Double tap on "Én lik til" | same token: same receipt, marked "Allerede registrert" |
| Photo saved, but the answer never reaches the phone | the photo is among the waiting or in the history. A second photo of the same bottle gives a list, not a second removal |
| Bottle removed by shelf while its photo waits | the photo gives a list later, never a removal |
| Three timeouts because a game uses the graphics card | manual entry, or "Les på nytt" |
| Double tap on Angre | `undoes` is UNIQUE: same receipt |
| Same photo open in two tabs | the first wins, the second shows the result |
| Wrong bottle removed | Angre puts it back and opens the candidates for the same photo |
| Bottle photographed out before its intake is confirmed | no match; confirm the intake, open the photo again |
| A spirit | suggested for Annet (section 6) |
| Not a drink | empty or odd reading, no match, "Forkast" |
| Disk full | the upload fails with a clear message, nothing is confirmed |
| The server, or the PC it runs on, is off | the app is unreachable. Take an ordinary photo, use "Velg fra bilder" later |

The guarantee "never lose a photo" starts when the phone shows the photo page. Before that, the error page says that the photo was not saved.

## 9. Security

There are two ways in, each with its own loopback port. Which port a request came to decides what it needs, never something that the request says about itself.

- **The tailnet**, 127.0.0.1:8095. Tailscale Serve gives the phone HTTPS. There is no login: everyone who can reach it is the owner, the tailnet is the boundary. Requests marked `Tailscale-Funnel-Request` are rejected on both ports, so the app stays closed if Serve is ever changed to the public Funnel. Requests with the marks of Cloudflare are rejected on this port, in case a tunnel is pointed at it. The container of the tunnel is also only given the other port.
- **The internet**, off unless `-public` is given. Cloudflare Tunnel connects to the port, and Cloudflare Access asks for a login. The app does not trust that this happened: every request, also for a static file or a page that does not exist, must carry exactly one valid `Cf-Access-Jwt-Assertion`. Package `access` checks the signature against the keys of the team, the algorithm (RS256 only), the issuer, the audience and the times. The address must then belong to a person with access in the database, which is looked up each time, so taking away the access works at once. Everything else gets a 403 that does not say what was wrong with the login, and nothing about the login is logged. Keys that were fetched are used for a minute. The cookie and the headers of Tailscale count for nothing here.
- The app stops at startup when a part of the settings for the internet is missing. The steps for the owner are in `docs/PUBLIC.md`.
- The address in the login decides the home, on every request, in one place in the code (`identify`). Nothing in an address of a page, a form or a cookie can choose one. Every number in a page is looked up in the file of that home, so the numbers of another home lead nowhere. A test logs in from two homes and tries every page and form of the app against the other one.
- The port without a login shows the first home, never another.
- `Vary: Cookie`, because photo 1 of one home is not photo 1 of another when two people log in on the same phone.
- The one who runs the server can read the files of all homes there. The app says so on the welcome page.
- The two checks are not independent of the Cloudflare account: whoever takes it over can change who logs in. It needs a strong password and two-factor login.
- Cloudflare ends the encryption, so it can technically read what passes. The tailnet does not have that.
- A login that ends while a photo is on its way would lose the photo. The session is a month, and the front page asks for a new login on the last day.
- Only known Host names are accepted against DNS rebinding: localhost, 127.0.0.1 and `-host` on the port without a login, and only `-public-host` on the other.
- State changes are POST only, behind `http.CrossOriginProtection` from the Go standard library.
- Upload: at most 20 MB, JPEG or PNG only, dimensions checked before decoding (at most 25 megapixels, because the worst JPEG of that size takes about 500 MB to open and the app has 768. The page makes larger photos smaller first), one decode at a time. Two uploads at a time for each home, and the next waits up to 30 seconds. What a page sends about the file that a photo came from is not trusted: a wrong hash can only lead to another photo in the same home. The position of the photo leaves the phone only with a wine from somewhere else, or when the page did not make the photo smaller, because it is small already or the browser cannot. The upload is read in memory and never written to a temporary file. The image is decoded, scaled and encoded again. The original bytes, which can hold the GPS position, are never stored.
- Model text: at most 200 characters per field, control characters removed, always escaped by `html/template`. Text printed on a label can at worst give a wrong reading.
- With a hosted model, the photo as it is stored (scaled, without metadata) goes to that service, and for the type of wine only the name. For wine to a dish, it gets the dish as written, and for each wine the name, the year, the type and what the guide or the label says about it. No names of people, shelves or history. The key is never logged, shown or part of an error.
- Content-Security-Policy without inline scripts or styles, `nosniff`, `frame-ancestors 'none'`, and the referrer `same-origin`: other sites get nothing.
- Timeouts: 10 seconds for request headers, 2 minutes for a whole upload. Label text and photos are not logged.

## 10. Tests and measurement

- `match`: a table of cases, including every row above, the known misreadings, 904 against 890, Vinory Barolo Bussia against Vinory Roero Arneis, Vinory Barolo with and without Bussia, a reading that lost its cuvee, and Rioja moved between wine and region.
- `store`: every transition, double submits in parallel, a crash simulated between each step, and replay of the event history.
- `web`: cross-site requests, wrong Host, oversized and broken images, metadata gone, hostile label text.
- `web/browser_test.py`: the back button, saving, the waiting line and the photos that the phone keeps, in a real Chrome with a connection that can be slow, gone or answered by a login.
- `main`: the worker against a fake model.
- `guide`: the entries, and what is looked up in them.
- `access`: a fake Cloudflare with its own keys, and forged, changed, expired and foreign logins.
- `label`: a fake server that is off, slow, loading or answers with garbage, or picks a wine that is not in the list.

Matching accuracy on real photos:

1. The ten existing photos are the intake. They were used for tuning the prompt.
2. Thresholds are set with the unit tests and written down BEFORE the new photos are read.
3. The owner takes five second photos: two wines from one producer, one without a vintage, and one bottle that is not among the ten.
4. Reported as counts: right automatic, right on the list, missed, wrong automatic. Five photos can expose a bad rule but cannot prove a good one.
5. If any automatic removal is wrong, automatic removal is switched off and every match needs one tap.

Scaling in Go reads as well as the ImageMagick scaling of the first test: the ten photos gave the same 9 of 10 names and 10 of 10 vintages (2026-12-22).

## 11. Left out

Number of bottles in one form, several photos in one upload, learning from corrected matches, barcodes, and looking up prices or products in a shop.
