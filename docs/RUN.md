# Run it

This is for a PC with Linux and systemd. The program itself also runs elsewhere: it is one file, without cgo.

## Build

    CGO_ENABLED=0 go build -o vinskap .

For a Raspberry Pi:

    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o vinskap-arm64 .

## Settings

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:8095` | Address to listen on. Only loopback addresses are accepted |
| `-db` | `~/.local/share/vinskap/vinskap.db` | Database with bottles, history and photos |
| `-model` | `http://127.0.0.1:8090` | OpenAI-compatible model server |
| `-model-key`, `-model-names`, `-model-limit` | empty, empty, 1000 | A hosted model, see below |
| `-food-model` | empty | With a hosted model: the one that picks wine to a dish. Empty means those in `-model-names` |
| `-host` | empty | The extra Host name the phone uses. Other names are refused |
| `-backup`, `-keep` | empty, 30 | Copy the databases to a folder and stop. `-keep` is the number of daily copies |
| `-backups` | empty | Folder with the daily copies, shown on the admin page |
| `-public`, `-public-host`, `-access-team`, `-access-aud`, `-owner` | empty | The way in from the internet, with a login. See [PUBLIC.md](PUBLIC.md) |

## A model on your own machine

The app talks to a server with the OpenAI interface and a `/health` page, such as `llama-server` from [llama.cpp](https://github.com/ggml-org/llama.cpp). It was made with Qwen3-VL 8B, which needs a graphics card to be quick. The model has two files: the model itself, and the part that sees (`mmproj`). Both are on [its page at Hugging Face](https://huggingface.co/Qwen/Qwen3-VL-8B-Instruct-GGUF).

    llama-server -m Qwen3VL-8B-Instruct-Q8_0.gguf --mmproj mmproj-Qwen3VL-8B-Instruct-F16.gguf -ngl 99 -c 8192 -np 1 --port 8090

The app never starts the model. While it is off, photos are saved and wait. They are read when it is back.

Another model may read worse. The questions in `label` are tuned for this one and for the hosted ones below.

## A hosted model

The photos of labels are then sent to the service. It was measured with OVHcloud AI Endpoints in December 2026: about 0.04 cents per question, and a new wine took four or five questions. Look up the price and the models before you use it, because both change.

1. Put the key in a file that only you can read: `chmod 600 ~/.config/vinskap-model.key`
2. Add these flags, with the whole path of the key file:

        -model https://oai.endpoints.kepler.ai.cloud.ovh.net -model-key /home/<you>/.config/vinskap-model.key -model-names qwen3.6-35b-a3b,Qwen3.8-27B -food-model gpt-oss-120b

3. Restart the app.
4. Take a photo of a bottle, and see that it is read. The admin page only shows that a hosted model is used, not that the key is right.

The second model is asked when the first gives no usable answer. After 1000 questions in one day from one home, its new photos wait until the next day. That is about 200 new wines. Change the number with `-model-limit`. The log names each model that failed.

The page that welcomes a new home says that the photos are read by a service in France (OVH). Change that text in `web/templates/pages.html` if you use another one.

## Start with the PC

1. Build the program and copy it to `~/.local/bin/vinskap`.
2. Copy `vinskap.service` to `~/.config/systemd/user/`.
3. Create `~/.config/vinskap.env` with one line: `VINSKAP_HOST=<pc>.<tailnet>.ts.net`. This is the name that the phone uses, see below. Use `localhost` when there is no phone yet.
4. For more flags, add a second line that starts with `VINSKAP_FLAGS=`, with all the flags on that line.
5. Run `systemctl --user daemon-reload`.
6. Run `systemctl --user enable --now vinskap`.
7. Run `loginctl enable-linger`. Without it, the app, the tunnel and the backup only run while you are logged in on the PC.

Read the log with `journalctl --user -u vinskap`.

## The phone

The app only listens on the machine it runs on, so the phone needs a way in. There are two:

- **Tailscale,** for yourself. Install it on the PC and the phone, and run `tailscale serve --bg 8095`. Open `https://<pc>.<tailnet>.ts.net` on the phone.
- **The internet, with a login,** for several people and homes. See [PUBLIC.md](PUBLIC.md).

**Warning:** there is no login on the way in over Tailscale. Every device that can reach the PC through the tailnet has full access. Do not use `tailscale funnel`: it would publish the app on the internet. The app refuses requests that arrive that way.

The app can be added to the home screen. A card on the front page tells how, when there is a bottle in the cabinet.

## Backup

Copying only the `.db` file while the app runs can miss the newest changes. Use the app itself. It makes a complete, checked copy named by day, and keeps the newest 30:

    vinskap -backup /path/to/folder

When your database is not the default one, add `-db` with its path. Write whole paths for both: a relative path gives an error. Other homes than the first get their copies in `homes/<number>/` in the same folder.

The folder must exist. On a disk that is not mounted it does not, and the command then fails instead of filling the wrong disk.

### Every day

`vinskap-backup.timer` runs at 16:45, or at the next start when the PC was off. It makes two copies: one on another disk, and one in the home folder.

1. Open `vinskap-backup.service` and change `/mnt/backup/vinskap` to a folder on your other disk.
2. Create both folders: `mkdir -m 700 /mnt/backup/vinskap ~/.local/share/vinskap/daily`
3. Copy `vinskap-backup.service` and `vinskap-backup.timer` to `~/.config/systemd/user/`.
4. Run `systemctl --user daemon-reload`.
5. Run `systemctl --user enable --now vinskap-backup.timer`.
6. Add `-backups /mnt/backup/vinskap` to `VINSKAP_FLAGS` in `~/.config/vinskap.env`, and restart the app. The front page then tells the owner when the copies have stopped for two days.

See the last run with `journalctl --user -u vinskap-backup`.

### Restore

A new version that changes the tables leaves a copy of the database as it was, such as `vinskap.db.version-9` in the same folder. To go back, install the old program too. The app keeps the two newest of these copies and deletes older ones when it makes a new one.

**Warning:** do not copy a backup over the database. SQLite would mix the old `-wal` file into it. Move all the old files aside first.

1. Stop the app: `systemctl --user stop vinskap`
2. Go to the folder: `cd ~/.local/share/vinskap`
3. Move the old files aside: `mkdir before-restore && mv vinskap.db* before-restore/`
4. Copy the backup: `cp /path/to/backup.db vinskap.db`
5. Start the app: `systemctl --user start vinskap`

The other homes are the files `homes/2.db`, `homes/3.db` and so on, in the same folder. Restore one of them in the same way, with its copy from `homes/<number>/` in the backup folder.
