# Open the app to the internet

Several people can reach the app from anywhere, and log in at Cloudflare. You need a domain at Cloudflare, Podman on the PC, and an app that starts with the PC as in [RUN.md](RUN.md). You do this once. Nothing is open before step 20.

The menu names are from Cloudflare's documentation, read on 2026-12-23. They can have changed.

Two checks stand behind each other. Cloudflare lets only the listed addresses through. The app checks Cloudflare's signature on every request, and then its own list of people. Both trust the Cloudflare account, so the account is the key to the app.

**Warning:** do the parts in this order. A tunnel without an Access application in front of it lets anyone reach the refusal page of the app.

## 1. Protect the Cloudflare account

1. Turn on two-factor login for the Cloudflare account, if it is off.

## 2. Set up the login at Cloudflare

2. Open the Cloudflare dashboard, then Zero Trust.
3. Go to Integrations > Identity providers. Add "One-time PIN".
4. Go to Access controls > Applications. Select "Create new application", then "Self-hosted and private".
5. Select "Add public hostname". Enter `vin` as the subdomain and choose the domain. Leave the path empty.
6. Create a policy with the action Allow. Include "Emails", and enter the address of each person. Do not use a rule for a whole domain. Keep "Same as application session duration". Select "Save policy".
7. You are now back on the page of the application. Where it asks how users authenticate, select only "One-time PIN". Turn on "Apply instant authentication" if it is there.
8. Set "Session Duration" on the same page to one month.
9. Select Create.
10. Open the application again and copy the "Application Audience (AUD) Tag".
11. Note the team name. It is the first part of `<team>.cloudflareaccess.com`.

## 3. Turn on the way in, on the PC

12. Open `~/.config/vinskap.env`. Add this to the line that starts with `VINSKAP_FLAGS=`, or make that line. Keep everything on one line:

        VINSKAP_FLAGS=-public 127.0.0.1:8096 -public-host vin.<domain> -access-team https://<team>.cloudflareaccess.com -access-aud <AUD tag> -owner <your address>

13. Run `systemctl --user restart vinskap`.
14. Run `journalctl --user -u vinskap -n 5`. One line must end with "with login". The app does not start when a setting is missing or wrong.
15. Run `curl -H 'Host: vin.<domain>' http://127.0.0.1:8096/`. The answer must be "Du har ikke tilgang."
16. Open the app on the PC, `http://127.0.0.1:8095`, or through Tailscale. Tap the cog at the top of the front page. Add each of the others with the same address as in step 6.

## 4. Open the tunnel

**Warning:** the token of the tunnel is a password. Do not paste it in a chat, and do not commit it.

17. In the dashboard, go to Networking > Tunnels. Select "Create a tunnel" and give it a name. Copy the command that is shown, but do not run it. Leave the page open: it waits for the tunnel.
18. Run this in a terminal, paste the command, and press Enter. Nothing is shown while you paste. Only the last word, the token, is kept:

        read -rs T; printf %s "${T##* }" | podman secret create vinskap-tunnel -; unset T

19. Copy `vinskap-tunnel.container` to `~/.config/containers/systemd/`. Then run:

        systemctl --user daemon-reload
        systemctl --user start vinskap-tunnel

20. When the dashboard shows the connection, continue there and publish an application on the tunnel. Use the host name from step 5 and the service `http://127.0.0.1:8096`. Turn on "Protect with Access" in its settings.

The service starts with the PC from then on, when `loginctl enable-linger` is on as in [RUN.md](RUN.md). Of what listens only on the PC itself, it can reach port 8096 and nothing else.

## 5. Check it from outside

21. Turn off Wi-Fi and Tailscale on the phone.
22. Open `https://vin.<domain>`. Cloudflare must ask for an address.
23. Enter an address that is not on the list. No code must arrive.
24. Log in with your own address. The app must open.
25. Take a photo of a bottle in and undo it. When more than one person has access, Siste must show your name.

## Close it again

- At once: `systemctl --user stop vinskap-tunnel`.
- For good: stop it as above, delete `~/.config/containers/systemd/vinskap-tunnel.container`, and run `podman secret rm vinskap-tunnel`. Remove the five flags of step 12 from `VINSKAP_FLAGS`, restart the app, and delete the tunnel at Cloudflare.
- One person: the cog at the top of the front page, then Fjern. It works from the next request. Remove the address at Cloudflare too.
- One home: the cog, "Alle hjem", then Steng.

## A new home, or a new person in one

1. Let the address in at Cloudflare: Zero Trust, Access controls > Policies, the policy of the app, add it under "Emails", save. The menu names can have changed.
2. For a new home: the cog, "Alle hjem", "Nytt hjem". Send the text that the page shows.
3. For a person in a home that exists, the owner of that home adds the address in the app. "Alle hjem" shows it, so that it can be let in at Cloudflare.
