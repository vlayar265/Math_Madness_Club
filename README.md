# Math Madness Club

Website for the Math Madness club (Lviv, вул. Наукова, 7Г + online). Go + SQLite, server-rendered, Ukrainian UI.

## Run locally

```bash
ADMIN_PASSWORD=test123 go run ./cmd/server
# http://localhost:8080        site
# http://localhost:8080/admin  admin panel (password from ADMIN_PASSWORD)
```

## What is inside

| Page | URL |
|---|---|
| Home | `/` |
| About, teachers, graduates | `/about` |
| Schedule (filter + sign up) | `/schedule` |
| News | `/news` |
| Events | `/events` |
| Achievements | `/achievements` |
| Trainers (Schulte table, mental-math mixer) | `/trainers` |
| Registration form | `/register` |
| Admin: registrations, CSV export, edit classes/announcements/events/people/achievements | `/admin` |

Templates and static files are embedded into the binary (`web.go`), so it runs from any folder.

## Environment variables

| Name | Purpose |
|---|---|
| `PORT` | set by Render automatically |
| `DB_PATH` | SQLite file. On Render use `/var/data/mathmadness.db` (persistent disk) |
| `ADMIN_PASSWORD` | admin login. If empty, admin is locked |
| `SESSION_SECRET` | signs admin cookies (Render generates it) |
| `CONTACT_EMAIL`, `TELEGRAM_URL`, `INSTAGRAM_URL` | optional, shown in the footer |

## Deploy on Render

1. Push to GitHub.
2. Render: **New > Blueprint** > pick this repo (it reads `render.yaml`).
3. Set `ADMIN_PASSWORD` when asked. Deploy.

The Blueprint uses the paid *Starter* plan because SQLite needs a persistent disk.
On the free plan the disk is wiped on every deploy/restart, so registrations would be lost.

## Security notes

- Parameterised SQL everywhere, `html/template` escaping, CSP and other security headers.
- Admin: signed HttpOnly cookie, CSRF token on every POST, login rate limit.
- Registration: consent checkbox, honeypot field, per-IP rate limit, server-side validation.
- Personal data is only visible after admin login. Back up `/var/data/mathmadness.db` regularly (Render disk snapshots or download CSV).
