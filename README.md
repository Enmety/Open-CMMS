# Open-CMMS

## Your maintenance department. One app. Your own machine. Zero subscriptions.

**Open-CMMS is a fast, local-first maintenance tracker that puts the features big CMMS vendors keep behind enterprise price tags — and the five apps your team juggles to fill the gaps — into one small program you run yourself.**

No cloud account. No per-seat bill. No "contact sales." One Windows installer, one database file, and your data never leaves your building.

<p align="center">
  <img src="docs/screenshots/unifi-assets.png" alt="Assets page with Ubiquiti UniFi Network, Protect, and Access devices imported by 1-click discovery" width="900">
</p>

**Ubiquiti UniFi gear, pulled straight into your asset list.** One click finds your Network switches, gateways and access points, Protect cameras, and Access door readers — and opens a Work Order by itself when one drops offline.

<p align="center">
  <img src="docs/screenshots/team-messaging-wo.png" alt="Team Messaging Work Order push settings for Microsoft Teams, Slack, and Notion" width="900">
</p>

**Work Orders land where your team already talks.** Push them to **Microsoft Teams**, **Slack**, or **Notion**, tag the technician, and give them a direct link that opens that exact Work Order.

---

## Why we built it

Most teams don't have a maintenance problem. They have a **tool sprawl** problem:

- 💸 Asset tracking in one paid app, PM reminders in a spreadsheet, photos in a shared drive, manuals in email, and team updates in chat.
- 🔒 The good stuff — network device discovery, chat integrations, KPI dashboards, fine-grained permissions — sits in the "Enterprise" tier.
- ☁️ Your building layouts, camera locations, and door hardware live on somebody else's server.
- 📅 Every year the renewal comes back, and every year it's a new budget conversation.

We spent the work to put those pieces in **one local app** that installs in minutes and costs nothing to keep running.

---

## What you get

| | Feature | What it does for you |
| --- | --- | --- |
| 🛰️ | **Ubiquiti UniFi 1-click discovery** | Imports Network, Protect, and Access devices from your local UniFi OS controller. Health checks flag offline gear and auto-open **one** deduped Work Order per device. Try it safely first with **Try Demo Campus Scan**. |
| 💬 | **Team Messaging Work Order push** | Microsoft Teams (Adaptive Card + @mention), Slack (Block Kit + handle), and Notion (database page). Per-app on/off switches, auto-push on create/assign, direct `?wo=` links, and a Send Test button. |
| 🛡️ | **Hippo-style User Permissions** | A popup per user with 1-click role presets (Administrator, Power User, Technician, Requester), a View / Add / Edit / Delete grid across 5 modules, and 7 feature switches. Enforced in the app **and** on the server. |
| 🔑 | **Real account security** | Add staff by their Teams Email. Every new user gets a temporary password and **must set their own on first login** (PIN or password, 4+ characters). Change Password for everyone, admin Reset Password, and the default login hint disappears once the admin password changes. |
| 📤 | **KPI Share & Print** | One Share button: Email KPI Summary, Copy Summary, Save PDF, Send to Teams / Messaging, or the Windows Share Sheet. Plus a clean Print KPI Report. |
| 🏢 | **3D Campus & Floor Plan** | Walk your buildings in a rotatable 3D campus view, peel back roofs, and pin assets to floor plans. |
| 🔧 | **Inspect-first PM Schedules** | Every PM starts as an inspection. Log what you found, then decide whether to keep the interval or replace the part. |
| 📦 | **One clean Imports folder** | `Imports\Assets`, `Imports\Pictures`, `Imports\Floorplans`, `Imports\Manuals` — with a 1-click **Open Imports Folder** button. |
| 🌍 | **16 languages, including right-to-left** | English, Spanish, French, German, Japanese, Portuguese, Italian, Korean, Chinese, Russian, Arabic (RTL), Dutch, Polish, Swedish, Turkish, Vietnamese. |
| 🪟 | **Real Windows installer + portable zip** | Setup `.exe` or unzip-and-run `.zip`. Your pick. |

---

## See it in action

| Work Orders · List View | Work Orders · Column View |
| --- | --- |
| ![Work Orders List View with Print and Advance actions clearly separated, dark-navy sidebar, Sample Facility](docs/screenshots/work-orders-list.png) | ![Work Orders Column (Kanban) View with Open, In Progress, On Hold, and Done columns](docs/screenshots/work-orders-kanban.png) |
| **List View keeps Print and Advance side-by-side — no overlap, no clipped controls.** | **Column View boards every status so you can Advance a job without leaving the board.** |

| Work Orders · Calendar View | KPI dashboard with the Share menu |
| --- | --- |
| ![Work Orders Calendar View showing due dates across the month for Sample Facility](docs/screenshots/work-orders-calendar.png) | ![Analytics KPI dashboard with the Share menu open: Email KPI Summary, Copy Summary, Save PDF, Send to Teams / Messaging, Windows Share Sheet](docs/screenshots/kpi-share.png) |
| **Calendar View pins due Work Orders and upcoming PMs on the month grid.** | **Share the numbers with the boss in one click — email, PDF, chat, or the Windows Share Sheet.** |

| Walkthrough Wizard: Search for Existing Assets | User Permissions popup |
| --- | --- |
| ![Welcome Wizard step 4, Search for Existing Assets, offering Try Demo Campus Scan and Configure UniFi Controller](docs/screenshots/wizard-unifi.png) | ![User Permissions popup with Administrator, Power User, Technician, and Requester presets, a View/Add/Edit/Delete grid, and feature switches](docs/screenshots/permissions-modal.png) |
| **Step 4 of the Welcome Wizard offers a safe demo scan before you touch a real controller.** | **Role presets fill the grid in one click. Then fine-tune any box or switch.** |

| Inspect-first PM Schedules | People & Teams |
| --- | --- |
| ![Inspect-first PM Schedules with Log Inspect, Approve, gear, and trash actions](docs/screenshots/floorplan-and-pm.png) | ![People and Teams users matrix with role presets and permissions actions](docs/screenshots/people-teams.png) |
| **Inspect-first PMs with Log Inspect, Approve, and quick gear / trash buttons.** | **Users, role presets, and permissions in one place — Sample Facility demo accounts.** |

| First-run Welcome Wizard | Assets tree |
| --- | --- |
| ![Welcome Wizard showing the Homestead Personal starter template](docs/screenshots/01-welcome-wizard-homestead.png) | ![Assets view with buildings, rooms, and equipment for Sample Facility](docs/screenshots/02-dashboard-homestead.png) |

| Game-style hover cards | 16 languages |
| --- | --- |
| ![Asset hover card showing equipment stats and open Work Order and PM badges](docs/screenshots/03-wow-tooltips.png) | ![Cockpit switched to Japanese](docs/screenshots/04-multilang-ui.png) |

---

## Install on Windows

**Setup `.exe`** — `Open-CMMS-Setup.exe`
- **Basic** (English only), **Full** (all 16 languages), or **Custom** (pick your languages).
- Choose the **install folder** and the **Data & Imports folder** separately.
- Creates the `Imports\` folder with `Assets`, `Pictures`, `Floorplans`, and `Manuals`.
- Adds Desktop and Start Menu shortcuts, plus an uninstaller that leaves your data alone.

**Portable `.zip`** — `Open-CMMS-Portable.zip`
- Unzip anywhere — a USB stick, a spare laptop, a server folder — and run `Start-Open-CMMS.bat`.
- Comes with the `Imports\` folder ready to go. Move the whole folder whenever you like.

Then open `http://127.0.0.1:8080`. Full walkthrough: **[docs/QUICK-START.md](docs/QUICK-START.md)**.

---

## First login

On a fresh install, sign in with the demo admin account, then change the password right away with **Change Password** in the top bar.

| User | Password | Role |
| --- | --- | --- |
| `admin` | `ChangeMe-Admin-1!` | Admin |

The login screen shows this hint only while the default admin password is still in use. Once you change it, the hint is gone.

---

## Runs anywhere Go runs

Open-CMMS is one Go binary with a built-in SQLite database (no CGO, no separate database server).

```bash
CGO_ENABLED=0 go build -o cmms ./cmd/cmms
./cmms -addr :8080 -data ./data
```

Flags / environment:

- `-addr` / `CMMS_ADDR` (default `:8080`)
- `-data` / `CMMS_DATA` (database folder)
- `-imports` / `OPEN_CMMS_IMPORTS_DIR` (defaults to `<data>/Imports`)
- `-secure-cookies` / `CMMS_SECURE_COOKIES=true` behind TLS

Optional `config.json` next to the binary sets `data_dir`, `imports_dir`, and `enabled_languages`.

### Docker

```bash
docker compose up --build
```

### Cross-compile

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/cmms-windows-amd64.exe ./cmd/cmms
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -o dist/cmms-darwin-arm64 ./cmd/cmms
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o dist/cmms-linux-amd64 ./cmd/cmms
```

Or `make dist`.

---

## Read-only API

Create a token as Admin under **Team & Audit**. Then:

```bash
curl -H "Authorization: Bearer <token>" http://127.0.0.1:8080/api/v1/assets
curl http://127.0.0.1:8080/api/v1/openapi.yaml
```

Endpoints: `/api/v1/locations`, `/assets`, `/work-orders`, `/pm-schedules`, `/parts`, `/analytics`. Tokens are read-scoped.

---

## Keep it private

Open-CMMS holds your building layout, asset list, camera and door hardware, work history, and local accounts. Run it the way it was designed:

1. Change the default admin password on first login.
2. Keep it on your LAN or a private Tailscale/WireGuard network. Don't port-forward 8080 to the internet.
3. Put TLS in front (Caddy, nginx, or Tailscale HTTPS) and start with `-secure-cookies`.
4. Enable TOTP 2FA for admins under **Team & Audit**.
5. Back up regularly with the passphrase-encrypted `.cmms.enc` export.
6. Give each integration its own read-only API token, and revoke the ones you stop using.

---

## Quality & testing

- `go vet ./...` and `go test -count=1 ./...` pass.
- A 16-persona, 16-language browser break-test ran 1,300+ clicks across wizards, assets, PMs, Work Orders, the 3D campus, printing, and imports with no app bugs found.

```bash
go vet ./...
go test -count=1 ./...
go build ./...
```

---

## How It's Built & Tested

- **Hybrid Local + Cloud AI Build Loop:** High-volume repetitive UI and browser QA loops run locally (LM Studio / Qwen) to keep cloud token burn low, while **Grok Build** and **Grok Bot** handle multi-file Go + JS architecture, root-cause triage, and structured bug-to-PR fixes.
- **Adversarial Persona QA (Persona World):** Built alongside a separate private adversarial Playwright QA harness where 16 distinct AI worker personas test real browser workflows across 16 languages (1,300+ clicks and 1,000+ typed fields per full pass) with step-through debugging and structured bug handoffs — so AI coding agents stop grading their own homework.

Read more in [docs/BUILD-AND-QA.md](docs/BUILD-AND-QA.md).

---

## License

Open-CMMS is released under the **MIT License**. See [LICENSE](LICENSE).

## Contact

Questions or feedback: open a [GitHub Issue](https://github.com/Enmety/Open-CMMS/issues).
