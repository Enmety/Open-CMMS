# Open-CMMS Quick-Start Guide

*Open-CMMS Quick-Start Guide*

Open-CMMS is a self-hosted maintenance tracker. It runs as one small Windows program with its own built-in database. Nothing goes to the cloud, and there's nothing else to install.

---

## 1. Pick how to run it

| | **Setup `.exe`** (`Open-CMMS-Setup.exe`) | **Portable `.zip`** (`Open-CMMS-Portable.zip`) |
| --- | --- | --- |
| Best for | A PC or server that will run it day to day | Trying it out, a USB stick, or moving between computers |
| Install | Guided installer with shortcuts and an uninstaller | Unzip, then double-click `Start-Open-CMMS.bat` |
| Admin rights | Not required (installs for your Windows user) | Not required |

### Setup .exe

1. Double-click `Open-CMMS-Setup.exe`.
2. On **Choose Components**, pick an install type:
   - **Basic (English Only)**
   - **Full (All Languages)** — all 16 language packs
   - **Custom** — tick only the languages you want (English is always included)
3. **Install folder** — default is `%LOCALAPPDATA%\Open-CMMS`.
4. **Data & Imports folder** — default is `Documents\Open-CMMS`. This is where the database and the `Imports\` folder live. Point it at another drive if you like.
5. Finish. Use the **Open-CMMS** Desktop or Start Menu shortcut. Your browser opens `http://127.0.0.1:8080`.

The uninstaller removes the program and shortcuts but **keeps your Data & Imports folder**.

### Portable .zip

1. Right-click `Open-CMMS-Portable.zip` → **Extract All…** and pick a folder.
2. Open the `Open-CMMS` folder and double-click `Start-Open-CMMS.bat`.
3. Your browser opens `http://127.0.0.1:8080`. Keep the console window open while you use it.

To move it, copy the whole `Open-CMMS` folder.

### The Imports folder

Drop files here and keep everything in one place:

```
Imports\
├── Assets\       bulk asset lists (CSV / JSON)
├── Pictures\     equipment photos
├── Floorplans\   floor plan images
└── Manuals\      PDF manuals
```

In the app, **Open Imports Folder** jumps straight to it. The folder path is shown in the storage panel.

The shortcuts and `Start-Open-CMMS.bat` listen on `127.0.0.1` only, so only this PC can open it. To let other machines on your LAN in, start it with `cmms.exe -addr :8080` and allow port 8080 through Windows Firewall for private networks only. Keep it on your LAN or Tailscale — don't expose port 8080 to the internet.

---

## 2. First login and accounts

1. Sign in as **`admin`** with the default password **`ChangeMe-Admin-1!`**.
2. Click **Change Password** in the top bar and set your own password (or a PIN, 4+ characters).
   - The "First-run demo" hint on the login screen disappears once the default admin password is changed.
3. Go to **Team & Audit** → **+ Add Member**.
   - Use the person's **Teams Email** as the login (for example `tech@yourdomain.com`) so sign-in and Teams alerts match.
   - Pick a role preset: **Administrator**, **Power User**, **Technician**, or **Requester**.
   - Leave the temporary password blank to auto-generate one, or type one (4+ characters). Share it with them once.
4. On their **first login**, they must set their own password or PIN before they can use the app.

### Permissions popup

On **Team & Audit**, each user row has a shield icon under **Permissions / Password**. It opens **User Permissions**:

- **Role presets** fill the grid in one click. Every box stays editable afterward.
- **Module grid** — View / Add / Edit / Delete / All for Work Orders, PM Schedules, Assets & Floor Plan, Inventory & Parts, and Users & Permissions.
- **Feature switches** — Enable Login, Submit WO Requests, Assign & Close WOs, Run & Share KPIs, Manage Integrations, Manage Settings & Backups, Receive Team Alerts.
- **Save Permissions** applies it. The server enforces the same rules, not just the buttons.

The **key icon** on a user row is **Reset Password**: set or auto-generate a temporary password, and they're forced to change it on next login. Turn off **Enable Login** to lock someone out without deleting them.

---

## 3. Ubiquiti UniFi discovery

Go to **Assets & Map** and scroll to **Ubiquiti UniFi Discovery & Health Monitor (Network · Protect · Access)**. The Welcome Wizard's step 4, **Search for Existing Assets**, offers the same thing.

### Try it safely first

1. Click **Try Demo Campus Scan**. It loads 14 sample campus devices — no controller, no network traffic.
2. Click **Import Discovered Assets** to add them to your asset list.
3. Click **Run Health Check**, then **Test Offline Auto-WO**. An offline device opens one Work Order; running it again does not create a duplicate.

### Connect your real controller

1. In your UniFi OS console, create a local **API key** for integrations (the exact menu name varies by UniFi OS version).
2. Enter the **UniFi Controller IP / URL** (for example `https://192.168.1.1`) and paste the key into **UniFi API Key**.
3. Leave **Allow self-signed LAN TLS** checked if your controller uses its default self-signed certificate.
4. Leave **Auto-open deduped Work Order when UniFi asset drops offline** checked if you want offline alerts as Work Orders.
5. Click **Save UniFi Settings**, then **Scan Live Controller**, review the list, and click **Import Discovered Assets**.

What gets imported:
- **Network** — gateways, switches, access points
- **Protect** — cameras
- **Access** — door readers (keypad, face, narrow face-scan)

The key is stored locally in the Open-CMMS database. Re-running an import updates existing devices instead of duplicating them.

---

## 4. Team Messaging Work Order push

Go to **Team & Audit** → **Team Messaging · Work Order Push (Microsoft Teams, Slack, Notion)**.

1. Set **App Base URL** to the address your team uses to reach Open-CMMS (for example `http://<server-lan-ip>:8080`). Links in messages use this.
2. Tick **Auto-push on Work Order create / assign** if you want pushes to happen automatically.
3. Turn on the apps you use:
   - **Microsoft Teams** — paste a Teams **Workflow / Power Automate webhook URL**. Messages are Adaptive Cards that @mention the technician's Teams Email and include an **Open Work Order** button.
   - **Slack** — paste a Slack **Incoming Webhook URL**. Messages are Block Kit posts that mention the technician's Slack handle.
   - **Notion** — paste a **Notion Integration Token** and the **Notion Database ID**. Each Work Order becomes a page with Status, Priority, Asset, Tech, and a direct link.
4. Fill in each person's **Teams Email / Account** and **Slack Handle** in the member table.
5. Click **Save Team Messaging Settings**, then **Send Test** to confirm each app receives a message.

Links in messages open `?wo=<id>`, which jumps straight to that Work Order.

---

## 5. KPI Share & Print

On the **Cockpit**, next to **Print KPI Report**, click **Share**:

- **Email KPI Summary** — opens your mail app with the summary filled in
- **Copy Summary** — copies it to the clipboard
- **Save PDF**
- **Send to Teams / Messaging** — uses the Team Messaging settings above
- **Windows Share Sheet** — Edge/Chrome on Windows; otherwise the summary is copied instead

---

## Quick troubleshooting

| Problem | Fix |
| --- | --- |
| Browser says the page can't be reached | Make sure `cmms.exe` is running (the console window from `Start-Open-CMMS.bat`). |
| Port 8080 is already in use | Close the other Open-CMMS copy, or start with `cmms.exe -addr 127.0.0.1:8081` and open that port. |
| Can't sign in | Check the username. An admin can use the key icon to reset a password. |
| UniFi scan fails | Check the controller IP, the API key, and that **Allow self-signed LAN TLS** is on. Try **Try Demo Campus Scan** to confirm the app side works. |
| Test message doesn't arrive | Re-check the webhook URL / token, make sure the app's Enable box is ticked, and save before sending the test. |
