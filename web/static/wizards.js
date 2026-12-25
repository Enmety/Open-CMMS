// First-Time Guided Wizards + Homestead Personal Template Reveal
(function () {
  const HIDE_ALL_KEY = "cmms_hide_all_help";
  const DONE_PREFIX = "cmms_wizard_done_";

  const wState = {
    openId: null,     // "welcome" | "add_asset" | "create_wo" | "pms" | "floorplan"
    step: 1,
    applying: false,
    shownThisSession: new Set(),
    hooks: {},
  };

  function t(key, fallback) {
    return window.CMMSI18n ? window.CMMSI18n.t(key, fallback) : (fallback || key);
  }
  function esc(v) {
    return String(v == null ? "" : v).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  }

  function isUrlSkipped() {
    try { return new URLSearchParams(window.location.search).get("skip_wizard") === "1"; }
    catch { return false; }
  }
  function isGloballyHidden() {
    try { return localStorage.getItem(HIDE_ALL_KEY) === "1"; }
    catch { return false; }
  }
  function isDone(id) {
    try { return localStorage.getItem(DONE_PREFIX + id) === "1"; }
    catch { return false; }
  }
  function shouldShow(id) {
    if (isUrlSkipped() || isGloballyHidden() || isDone(id)) return false;
    return true;
  }

  function markDone(id) {
    try { localStorage.setItem(DONE_PREFIX + id, "1"); } catch {}
  }
  function markHideAll() {
    try { localStorage.setItem(HIDE_ALL_KEY, "1"); } catch {}
  }
  function resetAllHelp() {
    try {
      localStorage.removeItem(HIDE_ALL_KEY);
      for (const id of ["welcome", "add_asset", "create_wo", "pms", "floorplan"]) {
        localStorage.removeItem(DONE_PREFIX + id);
      }
    } catch {}
    wState.shownThisSession.clear();
  }

  function applyCheckboxes(id) {
    const one = document.getElementById("wizChkOne");
    const all = document.getElementById("wizChkAll");
    if (one && one.checked) markDone(id);
    if (all && all.checked) markHideAll();
  }

  function closeWizard(id, forceMarkDone) {
    applyCheckboxes(id || wState.openId);
    if (forceMarkDone && (id || wState.openId)) markDone(id || wState.openId);
    wState.openId = null;
    wState.step = 1;
    wState.applying = false;
    renderOverlay();
  }

  function openWelcome(force) {
    if (!force && !shouldShow("welcome")) return false;
    wState.openId = "welcome";
    wState.step = 1;
    wState.applying = false;
    renderOverlay();
    return true;
  }

  function maybeShowContext(id) {
    if (wState.openId === "welcome") return false;
    if (wState.shownThisSession.has(id)) return false;
    if (!shouldShow(id)) return false;
    wState.shownThisSession.add(id);
    wState.openId = id;
    wState.step = 1;
    renderOverlay();
    return true;
  }

  function checkboxesHtml() {
    return `<div class="wiz-checks">
      <label class="wiz-check"><input type="checkbox" id="wizChkOne"> ${esc(t("wizard.chk_dont_show_one", "Don't show this message again"))}</label>
      <label class="wiz-check"><input type="checkbox" id="wizChkAll"> ${esc(t("wizard.chk_dont_show_all", "Don't show any help messages"))}</label>
    </div>`;
  }

  function welcomeHtml() {
  const s = wState.step;
  let body = "";
  if (s === 1) {
    body = `<h3>${esc(t("wizard.welcome_step1_title", "Everything You Own, In One Simple Place"))}</h3>
      <p>${esc(t("wizard.welcome_step1_body", "Open-CMMS keeps track of your buildings, equipment, repair jobs, and routine checkups."))}</p>
      <ul class="wiz-list">
        <li>${esc(t("wizard.welcome_step1_p1", "Assets & Map: see every building, room, and machine at a glance."))}</li>
        <li>${esc(t("wizard.welcome_step1_p2", "Work Orders: log what needs fixing and track progress step by step."))}</li>
        <li>${esc(t("wizard.welcome_step1_p3", "Preventive Maintenance (PMs): get ahead of breakdowns with simple checkup reminders."))}</li>
      </ul>`;
  } else if (s === 2) {
    body = `<h3>${esc(t("wizard.welcome_step2_title", "Helpful Tips Everywhere You Hover"))}</h3>
      <p>${esc(t("wizard.welcome_step2_body", "Move your mouse over buttons, form boxes, machines, or work orders to see instant game-style info cards."))}</p>
      <ul class="wiz-list">
        <li>${esc(t("wizard.welcome_step2_p1", "Hover any button to see what it does in plain English."))}</li>
        <li>${esc(t("wizard.welcome_step2_p2", "Hover any asset to inspect its stats, open repairs, and scheduled PMs."))}</li>
        <li>${esc(t("wizard.welcome_step2_p3", "Switch languages anytime from the top bar."))}</li>
      </ul>`;
  } else if (s === 3) {
    const currentTheme = document.documentElement.dataset.theme || "";
    body = `<h3>${esc(t("wizard.themes_title", "Themes"))}</h3>
      <p>${esc(t("wizard.themes_body", "Pick a look. It applies right away."))}</p>
      <div class="wiz-theme-grid">
        <button type="button" class="wiz-theme-card${currentTheme === "bright" ? " selected" : ""}" data-wiz-theme="bright" aria-pressed="${currentTheme === "bright" ? "true" : "false"}">Bright</button>
        <button type="button" class="wiz-theme-card${currentTheme === "shop" ? " selected" : ""}" data-wiz-theme="shop" aria-pressed="${currentTheme === "shop" ? "true" : "false"}">Shop</button>
        <button type="button" class="wiz-theme-card${currentTheme === "broadcast" ? " selected" : ""}" data-wiz-theme="broadcast" aria-pressed="${currentTheme === "broadcast" ? "true" : "false"}">Dark</button>
        <button type="button" class="wiz-theme-card${currentTheme === "glass" ? " selected" : ""}" data-wiz-theme="glass" aria-pressed="${currentTheme === "glass" ? "true" : "false"}">Glass</button>
      </div>
      <p class="wiz-note">${esc(t("wizard.themes_note", "You can switch themes anytime in the Esc Control Hub."))}</p>`;
  } else if (s === 4) {
    body = `<h3>${esc(t("wizard.unifi_title", "Search for Existing Assets"))}</h3>
      <p>${esc(t("wizard.unifi_body", "Already running Ubiquiti UniFi on your campus or shop? Pull your switches, access points, Protect cameras, and Access door readers into Open-CMMS in one click — and automatically open a Work Order whenever a device drops offline."))}</p>
      <div class="wiz-unifi-card stack">
        <div class="wiz-template-badge">📡 Ubiquiti UniFi · Network + Protect + Access</div>
        <ul class="wiz-list">
          <li><strong>UniFi Network:</strong> gateways, PoE switches, racks, and Wi-Fi access points.</li>
          <li><strong>UniFi Protect:</strong> security cameras with direct snapshot links.</li>
          <li><strong>UniFi Access:</strong> keypad + face door readers and narrow face-scan door readers.</li>
          <li><strong>Auto-WO Health Monitor:</strong> automatically opens a deduped Work Order if any device goes offline.</li>
        </ul>
        <div class="toolbar">
          <button type="button" class="btn primary" id="wizardUniFiDemoBtn" ${wState.applying ? "disabled" : ""}>${esc(wState.applying ? "Importing Demo Campus..." : "Try Demo Campus Scan (1-Click Import)")}</button>
          <button type="button" class="btn" id="wizardUniFiConfigBtn">Configure UniFi Controller</button>
        </div>
      </div>`;
  } else {
    body = `<h3>${esc(t("wizard.welcome_step4_title", "Ready-Made Templates"))}</h3>
      <p>${esc(t("wizard.welcome_step4_body", "Templates populate your buildings, rooms, equipment, and maintenance schedules in one click. Pick your starter template below:"))}</p>
      <div class="wiz-template-grid">
        <button type="button" class="wiz-template-card" id="wizardHomesteadBtn" ${wState.applying ? "disabled" : ""}>
          <div class="wiz-template-badge">🏡 Starter Template</div>
          <div class="wiz-template-name">${esc(t("wizard.homestead_name", "Homestead Personal"))}</div>
          <div class="wiz-template-desc">${esc(t("wizard.homestead_desc", "Main House, Detached Garage / Workshop, Pole Barn, and Utility & Well Pump House."))}</div>
          <div class="wiz-template-stats">${esc(t("wizard.homestead_stats", "4 Buildings · 15 Locations · 11 Assets · 6 PM Schedules"))}</div>
          <div class="btn primary wiz-template-cta">${esc(wState.applying ? t("wizard.homestead_applying", "Loading Homestead Personal...") : t("wizard.homestead_btn", "Load Homestead Personal"))}</div>
        </button>
      </div>`;
  }

  return `<div class="wizard-back" id="cmmsWelcomeWizard" data-wizard="welcome">
    <div class="wizard wiz-dialog stack">
      <div class="wiz-header">
        <div>
          <div class="wiz-step-pill">${s} / 5</div>
          <h2>${esc(t("wizard.welcome_title", "Welcome to Open-CMMS"))}</h2>
        </div>
        <button type="button" class="btn small" id="wizCloseX" aria-label="Close">✕</button>
      </div>
      <div class="wiz-body stack">${body}</div>
      ${checkboxesHtml()}
      <div class="toolbar wiz-footer">
        ${s > 1 ? `<button type="button" class="btn" id="wizPrev">${esc(t("actions.back", "Back"))}</button>` : ""}
        ${s < 5 ? `<button type="button" class="btn primary" id="wizNext">${esc(t("actions.next", "Next"))}</button>` : ""}
        ${s === 5 ? `<button type="button" class="btn" id="wizSkipClose">${esc(t("actions.close", "Close"))}</button>` : ""}
      </div>
    </div>
  </div>`;
}

  function contextHtml(id) {
    const map = {
      add_asset: ["wizard.ctx_add_asset_title", "wizard.ctx_add_asset_body"],
      create_wo: ["wizard.ctx_create_wo_title", "wizard.ctx_create_wo_body"],
      pms: ["wizard.ctx_pms_title", "wizard.ctx_pms_body"],
      floorplan: ["wizard.ctx_floorplan_title", "wizard.ctx_floorplan_body"],
    };
    const [tk, bk] = map[id] || ["wizard.welcome_title", "wizard.welcome_step1_body"];
    // Non-blocking floating card so #assetForm and modals stay immediately interactive
    return `<div class="wiz-context-card" id="cmmsContextWizard" data-wizard="${esc(id)}">
      <div class="wiz-header">
        <strong>💡 ${esc(t(tk, "Quick Tip"))}</strong>
        <button type="button" class="btn small" id="wizCloseX" aria-label="Close">✕</button>
      </div>
      <p class="wiz-ctx-body">${esc(t(bk, ""))}</p>
      ${checkboxesHtml()}
      <div class="toolbar">
        <button type="button" class="btn primary small" id="wizGotIt">${esc(t("actions.got_it", "Got it!"))}</button>
      </div>
    </div>`;
  }

  function ensureHost() {
    let host = document.getElementById("cmmsWizardHost");
    if (!host) {
      host = document.createElement("div");
      host.id = "cmmsWizardHost";
      document.body.appendChild(host);
    }
    return host;
  }

  function renderOverlay() {
    const host = ensureHost();
    if (!wState.openId) {
      host.innerHTML = "";
      return;
    }
    host.innerHTML = wState.openId === "welcome" ? welcomeHtml() : contextHtml(wState.openId);
    bindOverlay();
  }

  function bindOverlay() {
    const closeX = document.getElementById("wizCloseX");
    if (closeX) closeX.onclick = () => closeWizard(wState.openId, false);

    const prev = document.getElementById("wizPrev");
    if (prev) prev.onclick = () => { applyCheckboxes("welcome"); wState.step = Math.max(1, wState.step - 1); renderOverlay(); };

    const next = document.getElementById("wizNext");
    if (next) next.onclick = () => { applyCheckboxes("welcome"); wState.step = Math.min(5, wState.step + 1); renderOverlay(); };

    const skip = document.getElementById("wizSkipClose");
    if (skip) skip.onclick = () => closeWizard("welcome", true);

    const gotIt = document.getElementById("wizGotIt");
    if (gotIt) gotIt.onclick = () => closeWizard(wState.openId, true);


    const unifiDemoBtn = document.getElementById("wizardUniFiDemoBtn");
    if (unifiDemoBtn) {
      unifiDemoBtn.onclick = async () => {
        if (wState.applying) return;
        wState.applying = true;
        applyCheckboxes("welcome");
        renderOverlay();
        try {
          if (typeof wState.hooks.runUniFiDemoImport === "function") {
            await wState.hooks.runUniFiDemoImport();
          }
          markDone("welcome");
          wState.openId = null;
          wState.step = 1;
          wState.applying = false;
          renderOverlay();
        } catch (err) {
          wState.applying = false;
          renderOverlay();
          if (typeof wState.hooks.onError === "function") wState.hooks.onError(err);
        }
      };
    }

    const unifiCfgBtn = document.getElementById("wizardUniFiConfigBtn");
    if (unifiCfgBtn) {
      unifiCfgBtn.onclick = () => {
        closeWizard("welcome", true);
        if (typeof wState.hooks.openUniFiConfig === "function") {
          wState.hooks.openUniFiConfig();
        }
      };
    }

    const homesteadBtn = document.getElementById("wizardHomesteadBtn");
    if (homesteadBtn) {
      homesteadBtn.onclick = async () => {
        if (wState.applying) return;
        wState.applying = true;
        applyCheckboxes("welcome");
        renderOverlay();
        try {
          if (typeof wState.hooks.applyHomestead === "function") {
            await wState.hooks.applyHomestead();
          }
          markDone("welcome");
          wState.openId = null;
          wState.step = 1;
          wState.applying = false;
          renderOverlay();
        } catch (err) {
          wState.applying = false;
          renderOverlay();
          if (typeof wState.hooks.onError === "function") wState.hooks.onError(err);
        }
      };
    }

    document.querySelectorAll("[data-wiz-theme]").forEach(btn => {
      btn.onclick = () => {
        const theme = btn.getAttribute("data-wiz-theme");
        document.documentElement.dataset.theme = theme;
        if (typeof wState.hooks.setTheme === "function") {
          wState.hooks.setTheme(theme);
        }
        renderOverlay();
      };
    });
  }

  function init(hooks) {
    wState.hooks = hooks || {};
  }

  window.CMMSWizards = {
    init,
    openWelcome,
    maybeShowContext,
    resetAllHelp,
    shouldShow,
    renderOverlay,
    close: () => closeWizard(wState.openId, false),
  };
})();
