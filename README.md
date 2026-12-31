# Vinskap

A wine cabinet inventory that takes almost no effort. Photograph the label to put a bottle in. Photograph it again to take it out. A vision model reads the label, and the app finds the right bottle.

<p align="center">
  <img src="docs/pictures/clip.gif" width="300" alt="A bottle is put in: a photo of the label, a tap on shelf 4, done. Then one is taken out: a photo of the label, and the app removes the right bottle by itself.">
</p>

It is made for a phone, and the pages are in Norwegian. The code and the documents are in English.

| What is in the cabinet | Wine for tonight | Everything else | The lexicon |
|---|---|---|---|
| ![The list of wines, with a photo, the vintage and the shelf of each](docs/pictures/home.png) | ![Three wines that suit a dish, with the reason for each](docs/pictures/food.png) | ![The list of spirits, with a bar that has a colour for each kind](docs/pictures/annet.png) | ![The page about the grape Syrah, with a painting](docs/pictures/grape.png) |
| Every wine, how many there are and on which shelf. Tap a type, such as "Rød", to see only that. | The dish is leg of lamb. The app picks from the bottles in the cabinet, and shows what you thought of them last time. | Spirits and boxes of wine: where they stand, and which are nearly empty ("Snart tom"). | Grapes, areas and spirits, with pictures and short stories. |

The wines, labels and people in the pictures are invented, and a stand-in for the model gave the answers. The clip leaves out the waiting, and the OK in the camera.

## Why

A list of wines is only right as long as somebody keeps it up to date, and typing in every bottle is work. So every choice here is judged by the number of taps it costs:

| Task | Taps |
|---|---|
| Bottle in | 4: Inn, shutter, OK in the camera, shelf |
| Bottle out | 3: Ut, shutter, OK in the camera. One more when the app is not sure |
| Wine for tonight | Write the dish, then 1 tap |
| Undo | 1 |

## What it does

- **Reads the label:** producer, wine, vintage and region. When the model is off, the photo is kept and read later.
- **Takes out the right bottle:** by itself only when the match is certain. Otherwise it shows a short list, because a wrong removal is worse than an extra tap.
- **Suggests wine to a dish,** only from the bottles you have. What you wrote about a wine earlier counts.
- **Remembers what you drank,** with a score and a few words from each person, and keeps a shopping list.
- **Says when to drink it,** and what is typical for that type of wine.
- **Has a lexicon:** 36 grapes, 24 wine areas and 40 types of spirits, with short stories to tell guests.
- **Keeps track of the rest:** spirits and boxes of wine, where they stand and how much is left. A photo of the back label fills in the size, the percentage and the age.
- **Serves several homes,** each with its own database file and its own people. No home can see what is in another.

## Good to know

- **The language:** the pages are only in Norwegian.
- **The phone:** it is in daily use on Android. It has been installed on an iPhone, but taking photos is not tried there yet.
- **The model:** reading labels needs a model on your own machine, with a graphics card to be quick, or a hosted service that costs a little for each photo. Without one, you type the names yourself.
- **The login:** the app only listens on the machine it runs on, and has no login there. To open it to the internet, the only login it knows is Cloudflare Access.
- **Questions and faults:** the issues here are open. This is a hobby project, so an answer can take time, or not come.

## Try it

You need git and Go 1.27.5 or newer. There is no database server to set up, and no Node.

    git clone https://github.com/andreashustad/vinskap-app
    cd vinskap-app
    go run . -db /tmp/vinskap-test.db

Open `http://127.0.0.1:8095`. The first start takes a while, because Go downloads and builds what it needs.

Without a model, labels are not read. You can still try the rest: choose a photo with "Inn fra bilder", then "Skriv inn selv", and type the name.

The first home starts with one cabinet: 11 shelves and "Bunn" for standing bottles. Change that at `http://127.0.0.1:8095/steder`.

One home is enough to try it. More homes need the login from [docs/PUBLIC.md](docs/PUBLIC.md), because the login decides which home you see.

To have labels read, start a model on your own machine or use a hosted one. [docs/RUN.md](docs/RUN.md) shows both.

## Where the photos go

Everything is in SQLite files on your machine, photos too. With a model on your own machine, no photo leaves it. With a hosted model, the photos of the labels go to that service, without the place and time that the phone writes in the file. The name of a new wine is sent once more, to ask what type it is. For wine to a dish, the service gets the dish and the names, vintages and types of the wines. Names of people, shelves and history are not sent.

When you open the app to the internet through Cloudflare, everything passes through their servers on the way, and they can technically read it.

## How it is built

One Go program that makes the pages on the server, with one small JavaScript file. It has three direct dependencies: a SQLite driver, a library that checks logins, and one that scales pictures.

| Package | What it does |
|---|---|
| `label` | turns a photo into text through the model |
| `match` | compares what was read with the bottles. Pure functions |
| `guide` | what is typical for a type of wine or spirits, and the lexicon |
| `store` | SQLite, the queue of photos, the history |
| `web` | pages, forms and uploads |
| `access` | checks the signed login of Cloudflare Access |
| `main.go`, `worker.go` | startup, and the worker that reads photos in the background |

Run the tests like this. They never call a real model. The race detector needs a C compiler.

    go vet ./...
    go test -race ./...

The back button, saving and the photos that the phone keeps are tested in a real Chrome. This takes half a minute, and needs Linux, Python and Chrome.

    CGO_ENABLED=0 go build -o /tmp/vinskap .
    python3 web/browser_test.py /tmp/vinskap

## Read more

- [docs/SPEC.md](docs/SPEC.md): how the app behaves, screen by screen, with the matching rules, the failure cases and the security. Start here to understand the choices.
- [docs/RUN.md](docs/RUN.md): the settings, a model, starting with the PC, the phone, and backup.
- [docs/PUBLIC.md](docs/PUBLIC.md): opening it to the internet, with a login.
- [Areas](docs/area-facts.txt), [types of wine](docs/type-facts.txt) and [spirits](docs/spirit-facts.txt): the working notes behind the lexicon, with sources and what a second check found.

## About this repository

This is a personal project, shared as it is. The app is in daily use at home, and this copy is updated now and then. The notes about how that one is run are left out. The code and the texts are written with Claude Code.

## Licence

Copyright (C) 2026 Andreas Hustad.

The code and the texts are under the [GNU Affero General Public License, version 3](LICENSE). You may use, change and share them. If you share a changed version, or let others use one over a network, you must offer them its source under the same licence.

The pictures and the fonts have their own licences. [PICTURES.md](PICTURES.md) lists every picture with its maker, source and licence. The fonts, Instrument Sans and Newsreader, are under the SIL Open Font License, and its text is in `web/static/fonts`.
