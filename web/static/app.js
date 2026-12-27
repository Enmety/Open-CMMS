const PANEL_LABELS = {
  kpis: "KPIs",
  trends: "Trends",
  failing: "Failing",
  burn: "Burn Rate",
  life: "Life Comparison",
};
const TAG_STEPS = [
  ["building", "Building"],
  ["floor", "Floor"],
  ["room", "Room"],
  ["asset_name", "Asset Name"],
  ["pin_id", "Pin ID"],
];

const ROLE_PRESETS = {
  campus: {
    name: "Church / Campus",
    blurb: "Multi-building map, AV/studio and HVAC focus, balanced panels.",
    panels: { kpis: true, trends: true, failing: true, burn: true, life: true },
    view: "assets", fontScale: 1, barH: 56, density: "normal",
  },
  shop: {
    name: "Auto / Body & Metal Fab Shop",
    blurb: "Equipment bay, parts burn-rate and PM focus, big action buttons.",
    panels: { kpis: true, trends: true, failing: true, burn: true, life: false },
    view: "work", fontScale: 1.05, barH: 64, density: "large",
  },
  bakery: {
    name: "Bakery / Food & Retail",
    blurb: "Ovens, coolers, and retail equipment with inspect-first PMs.",
    panels: { kpis: true, trends: true, failing: true, burn: true, life: true },
    view: "assets", fontScale: 1.04, barH: 60, density: "large",
  },
  solo: {
    name: "Solo Tech",
    blurb: "Streamlined 3-panel layout, large icons, zero clutter.",
    panels: { kpis: true, trends: true, failing: true, burn: false, life: false },
    view: "cockpit", fontScale: 1.12, barH: 60, density: "large",
  },
  manager: {
    name: "Facility Manager",
    blurb: "Full analytics, KPI strip, and Team & Audit cockpit.",
    panels: { kpis: true, trends: true, failing: true, burn: true, life: true },
    view: "cockpit", fontScale: 1, barH: 56, density: "normal",
  },
};

const DEFAULT_PREFS = {
  theme: "bright",
  rolePreset: "",
  wizardDone: false,
  tutorialDone: false,
  tutorialStep: 0,
  unlockGrid: false,
  snapGrid: true,
  fontScale: 1,
  barH: 56,
  panelW: 360,
  accent: "",
  barColor: "",
  panelColor: "",
  panels: { kpis: true, trends: true, failing: true, burn: true, life: true },
  modules: {},
  chartRange: "1M",
  woViewMode: "list",
  woPageSize: 25,
};

function loadUIPrefs() {
  try {
    const rows = Number(localStorage.getItem("cmms.woPageSize") || DEFAULT_PREFS.woPageSize);
    const mode = localStorage.getItem("cmms.woViewMode") || DEFAULT_PREFS.woViewMode;
    return {
      woPageSize: [10, 25, 50, 100].includes(rows) ? rows : 25,
      woViewMode: ["list", "kanban", "calendar"].includes(mode) ? mode : "list",
    };
  } catch {
    return { woPageSize: 25, woViewMode: "list" };
  }
}

const state = {
  user: null, org: "Sample Facility", theme: "bright", view: "work",
  layout: { panels: { ...DEFAULT_PREFS.panels } },
  prefs: loadPrefs(),
  locations: [], assets: [], vendors: [], workOrders: [], pms: [], parts: [], usages: [],
  requests: [], pendingRequestCount: 0, meters: [], categories: [], files: [],
  storageInfo: null, assignees: [], messagingCfg: null, unifiInfo: null, unifiScan: null, kpiShareOpen: false, highlightWOId: null,
  analytics: null, users: [], audit: [], tokens: [], fields: [], photos: [], campus: { buildings: [] },
  selectedAsset: null, selectedPin: null, selectedCampusPin: null, selectedMeter: null,
  woFilter: "all", woSearch: "", woSort: { key: "id", dir: "desc" },
  woStatusFilter: [], woPriorityFilter: [],
  woPage: 1, woPageSize: loadUIPrefs().woPageSize, woViewMode: loadUIPrefs().woViewMode,
  calMonth: new Date(),
  sidebarOpen: false, accountMenuOpen: false,
  flash: "", error: "", needTotp: false, totpSetup: null,
  hubOpen: false, hubTab: "general", wizardOpen: false, wizardStep: 1, wizardPick: "campus",
  wizardStart: "demo", wizardFacility: "", includeWorkOrders: false, backupPass: "", tourProgress: {},
  wizardCompleted: false, locationCount: 0, assetCount: 0, printPack: null,
  hudMenuOpen: false, tagPhotoId: null, tagStep: 0, focusPanel: "",
  chart: null, burnChartObj: null, campusMap: null,
  campusCam: { yaw: 0.7, zoom: 1, rotate: true, building: null, floor: "Roof" },
  appVersion: "", importPreview: null, importEntity: "people", directoryPreview: null,
  directorySource: "ldap", industrialScan: null, directorySettings: null,
};

const NAV_ITEMS = [
  { id: "work", labelKey: "nav.work_orders", fallback: "Work Orders", tip: "tips.nav_work", badge: "wo" },
  { id: "pm", labelKey: "nav.pm", fallback: "Preventive Maintenance", tip: "tips.nav_work" },
  { id: "analytics", labelKey: "nav.analytics", fallback: "Analytics", tip: "tips.nav_cockpit" },
  { id: "requests", labelKey: "nav.requests", fallback: "Requests", tip: "tips.nav_work", badge: "req" },
  { id: "assets", labelKey: "nav.assets", fallback: "Assets", tip: "tips.nav_assets" },
  { id: "locations", labelKey: "nav.locations", fallback: "Locations", tip: "tips.nav_assets" },
  { id: "parts", labelKey: "nav.parts", fallback: "Parts / Inventory", tip: "tips.nav_work" },
  { id: "meters", labelKey: "nav.meters", fallback: "Meters", tip: "tips.nav_assets" },
  { id: "people", labelKey: "nav.people", fallback: "People & Teams", tip: "tips.nav_team" },
  { id: "vendors", labelKey: "nav.vendors", fallback: "Vendors & Contractors", tip: "tips.nav_team" },
  { id: "categories", labelKey: "nav.categories", fallback: "Categories", tip: "tips.nav_assets" },
  { id: "files", labelKey: "nav.files", fallback: "Files", tip: "tips.nav_exports" },
  { id: "import", labelKey: "nav.import", fallback: "Import Center", tip: "tips.nav_import" },
  { id: "unifi", labelKey: "nav.unifi", fallback: "UniFi Discovery", tip: "tips.nav_assets" },
  { id: "industrial", labelKey: "nav.industrial", fallback: "Industrial Discovery", tip: "tips.nav_industrial" },
  { id: "messaging", labelKey: "nav.messaging", fallback: "Team Messaging", tip: "tips.nav_team" },
  { id: "settings", labelKey: "nav.settings", fallback: "Settings", tip: "tips.nav_exports" },
];

const PERMS = [
  ["view_assets", "View Assets"],
  ["edit_custom_fields", "Edit Custom Fields"],
  ["manage_work_orders", "Manage Work Orders"],
  ["approve_pms", "Approve PMs"],
  ["export_reports", "Export Reports"],
];
const PRESETS = {
  Admin: { view_assets: true, edit_custom_fields: true, manage_work_orders: true, approve_pms: true, export_reports: true },
  Tech: { view_assets: true, edit_custom_fields: true, manage_work_orders: true, approve_pms: false, export_reports: false },
  Viewer: { view_assets: true, edit_custom_fields: false, manage_work_orders: false, approve_pms: false, export_reports: false },
};

function loadPrefs() {
  try { return { ...DEFAULT_PREFS, ...JSON.parse(localStorage.getItem("cmms.prefs") || "{}") }; }
  catch { return { ...DEFAULT_PREFS }; }
}
function savePrefs() {
  localStorage.setItem("cmms.prefs", JSON.stringify(state.prefs));
  applyPrefs();
}
function applyPrefs() {
  const p = state.prefs;
  document.documentElement.dataset.theme = p.theme || state.theme || "bright";
  document.documentElement.style.setProperty("--font-scale", String(p.fontScale || 1));
  document.documentElement.style.setProperty("--bar-h", (p.barH || 56) + "px");
  document.documentElement.style.setProperty("--panel-w", (p.panelW || 360) + "px");
  if (p.accent) document.documentElement.style.setProperty("--accent", p.accent);
  else document.documentElement.style.removeProperty("--accent");
  if (p.barColor) document.documentElement.style.setProperty("--bar-bg", p.barColor);
  else document.documentElement.style.removeProperty("--bar-bg");
  if (p.panelColor) document.documentElement.style.setProperty("--panel", p.panelColor);
  else document.documentElement.style.removeProperty("--panel");
  document.body.dataset.density = p.density || "normal";
}

async function api(path, opts = {}) {
  const headers = { ...(opts.headers || {}) };
  if (!(opts.body instanceof FormData) && !headers["Content-Type"]) headers["Content-Type"] = "application/json";
  const res = await fetch(path, { credentials: "same-origin", headers, ...opts });
  const text = await res.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = text; }
  if (!res.ok) {
    const err = new Error((data && data.error) || res.statusText);
    err.status = res.status;
    throw err;
  }
  return data;
}
function esc(v) {
  return String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
function t(key, fallback) {
  return window.CMMSI18n ? window.CMMSI18n.t(key, fallback) : (fallback !== undefined ? fallback : key);
}
let _modulesWired = false;
function wireFeatureModules() {
  if (_modulesWired) return;
  _modulesWired = true;
  if (window.CMMSTooltips) window.CMMSTooltips.init(() => state);
  if (window.CMMSWizards) {
    window.CMMSWizards.init({
      applyHomestead: async () => {
        await api("/api/templates/homestead/apply", { method: "POST", body: "{}" });
        await refresh();
        state.view = "assets";
        state.flash = t("wizard.homestead_done", "Homestead Personal loaded! Welcome home.");
        render();
      },
      setTheme: (theme) => setTheme(theme),
      runUniFiDemoImport: async () => {
        const res = await api("/api/integrations/unifi/import", { method: "POST", body: JSON.stringify({ demo: true }) });
        await refresh();
        state.view = "assets";
        state.flash = "Imported " + (res.total || 0) + " UniFi campus assets (" + (res.created || 0) + " new, " + (res.updated || 0) + " updated).";
        render();
      },
      openUniFiConfig: () => {
        state.view = "unifi";
        render();
      },
      applyHomesteadView: () => { state.view = "assets"; },
      onError: (err) => {
        state.error = (err && err.message) || "Failed to load template";
        render();
      },
    });
  }
}
function titleCaseLabel(value) {
  if (value == null || value === "") return "";
  const str = String(value).replace(/_/g, " ");
  return str
    .split(" ")
    .map((word) => {
      if (word.toLowerCase() === "hvac") return "HVAC";
      return word.charAt(0).toUpperCase() + word.slice(1).toLowerCase();
    })
    .join(" ");
}

function pill(status) {
  const s = String(status || "").toLowerCase();
  let cls = "info";
  if (["done", "operational", "working", "approved", "enabled"].includes(s)) cls = "ok";
  if (["open", "watch", "flickering", "in_progress", "normal", "off"].includes(s)) cls = "warn";
  if (["down", "out", "high", "cancelled"].includes(s)) cls = "bad";
  const raw = String(status || "");
  const pinCode = /\d/.test(raw) || (raw.includes("-") && raw === raw.toUpperCase());
  return `<span class="pill ${cls}">${esc(pinCode ? raw : titleCaseLabel(status))}</span>`;
}
function locName(id) { const l = state.locations.find((x) => x.id === id); return l ? l.name : "—"; }
function assetName(id) { const a = state.assets.find((x) => x.id === id); return a ? a.name : "—"; }
function panelOn(key) { return state.prefs.panels[key] !== false; }

async function boot() {
  applyPrefs();
  wireFeatureModules();
  if (window.CMMSI18n) {
    await window.CMMSI18n.init(() => {
      render();
      if (window.CMMSWizards) window.CMMSWizards.renderOverlay();
    });
  }
  if (window.CMMSFonts) await window.CMMSFonts.init();
  try {
    const me = await api("/api/me");
    if (me.need_totp) { state.needTotp = true; render(); return; }
    state.user = me.user;
    state.org = me.org_name;
    state.wizardCompleted = !!me.wizard_completed;
    state.locationCount = me.location_count || 0;
    state.assetCount = me.asset_count || 0;
    if (!state.prefs.theme) state.prefs.theme = me.theme || "bright";
    state.theme = state.prefs.theme;
    applyPrefs();
    if (state.user && state.user.must_change_password) {
      render();
      return;
    }
    await refresh();
    // Automation mode (?skip_wizard=1, used by Persona World): keep the classic
    // first-run setup wizard so scripted runs can choose "Start Empty".
    const deepWO = parseDeepLinkWO();
    if (deepWO) {
      state.view = "work";
      state.woViewMode = "list";
      state.woFilter = "all";
      state.woStatusFilter = [];
      state.woPriorityFilter = [];
      state.woSearch = "";
      state.highlightWOId = deepWO;
    }
    if (automationSkipWelcome() && !state.wizardCompleted) {
      state.wizardOpen = true;
      state.wizardStep = 1;
      state.wizardStart = (state.locationCount || state.assetCount) ? "demo" : "empty";
    }
  } catch { state.user = null; }
  if (!state.user) await loadLoginHint();
  render();
  if (state.user && !state.wizardCompleted && window.CMMSWizards) {
    window.CMMSWizards.openWelcome(false);
  }
}

function automationSkipWelcome() {
  try { return new URLSearchParams(window.location.search).get("skip_wizard") === "1"; }
  catch { return false; }
}

async function refresh() {
  const [locations, assets, vendors, workOrders, pms, parts, usages, analytics, fields, layout, photos, campus] = await Promise.all([
    api("/api/locations"), api("/api/assets"), api("/api/vendors"), api("/api/work-orders"),
    api("/api/pm-schedules"), api("/api/parts"), api("/api/part-usages"), api("/api/analytics"),
    api("/api/custom-fields"), api("/api/layout"), api("/api/photos"), api("/api/campus"),
  ]);
  Object.assign(state, { locations, assets, vendors, workOrders, pms, parts, usages, analytics, fields, photos, campus });
  if (layout.layout && layout.layout.panels) state.layout = layout.layout;
  try {
    const reqPayload = await api("/api/requests");
    state.requests = reqPayload.requests || reqPayload || [];
    state.pendingRequestCount = reqPayload.pending_count != null ? reqPayload.pending_count : (state.requests.filter((r) => r.status === "pending").length);
  } catch { state.requests = []; state.pendingRequestCount = 0; }
  try { state.meters = await api("/api/meters"); } catch { state.meters = []; }
  try { state.categories = await api("/api/categories"); } catch { state.categories = []; }
  try { state.files = await api("/api/files"); } catch { state.files = []; }
  if (canMod("users_permissions", "view")) {
    try { state.users = await api("/api/users"); } catch { state.users = []; }
  }
  if (state.user.role === "Admin") {
    try { state.audit = await api("/api/audit"); } catch { state.audit = []; }
    try { state.tokens = await api("/api/tokens"); } catch { state.tokens = []; }
  }
  try {
    const me = await api("/api/me");
    if (me.org_name) state.org = me.org_name;
    state.wizardCompleted = !!me.wizard_completed;
    state.locationCount = me.location_count || state.locations.length;
    state.assetCount = me.asset_count || state.assets.length;
  } catch { /* keep current org label */ }
  try { state.printPack = await api("/api/print/template"); } catch { /* print pack stays as last loaded */ }
  try { state.storageInfo = await api("/api/storage/info"); } catch {}
  try { state.assignees = await api("/api/assignees"); } catch {}
  try { state.messagingCfg = await api("/api/integrations/messaging"); } catch {}
  try { state.unifiInfo = await api("/api/integrations/unifi"); } catch {}
  try {
    const ver = await api("/api/version");
    state.appVersion = ver.version || "";
  } catch { /* version badge optional */ }
  try { state.directorySettings = await api("/api/directory/settings"); } catch {}
  if (!assets.length) state.selectedAsset = null;
  else if (!assets.find((a) => a.id === state.selectedAsset)) state.selectedAsset = assets[0].id;
  if (state.campusCam.building && !(campus.buildings || []).some((b) => b.name === state.campusCam.building)) {
    state.campusCam = { yaw: 0.7, zoom: 1, rotate: true, building: null, floor: "Roof" };
    state.selectedCampusPin = null;
  }
  ensureDeepLinkPage();
}

function openWOCount() {
  return (state.workOrders || []).filter((w) => w.status === "open" || w.status === "in_progress" || w.status === "on_hold").length;
}
function panelTitle() {
  const item = NAV_ITEMS.find((n) => n.id === state.view);
  return item ? t(item.labelKey, item.fallback) : t("nav.work_orders", "Work Orders");
}
function canSeeNav(id) {
  if (id === "people") return canMod("users_permissions", "view") || state.user.role === "Admin" || canFeat("manage_integrations");
  if (id === "messaging") return canFeat("manage_integrations") || state.user.role === "Admin";
  if (id === "unifi") return canFeat("manage_integrations") || state.user.role === "Admin" || state.user.permissions.manage_work_orders;
  if (id === "import") return canFeat("manage_integrations") || canFeat("manage_settings_backups") || canMod("users_permissions", "add") || state.user.role === "Admin";
  if (id === "industrial") return canFeat("manage_integrations") || state.user.role === "Admin";
  if (id === "settings") return true;
  if (id === "requests") return true;
  return true;
}
function canImportCenter() {
  return canSeeNav("import");
}
function importQuickBtn() {
  if (!canImportCenter()) return "";
  return `<button class="btn primary" type="button" data-view-jump="import">${esc(t("actions.open_import", "⬇ Import"))}</button>`;
}
function navIcon(id) {
  const paths = {
    work: '<path d="M9 5H7a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-2"/><rect x="9" y="3" width="6" height="4" rx="1"/><path d="M9 12h6M9 16h4"/>',
    pm: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
    analytics: '<path d="M4 19V5M4 19h16"/><path d="M8 17V10M12 17V7M16 17v-4"/>',
    requests: '<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>',
    assets: '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>',
    locations: '<path d="M12 21s7-4.5 7-11a7 7 0 1 0-14 0c0 6.5 7 11 7 11z"/><circle cx="12" cy="10" r="2.5"/>',
    parts: '<path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/>',
    meters: '<path d="M12 3v3M12 18v3M3 12h3M18 12h3"/><circle cx="12" cy="12" r="4"/>',
    people: '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>',
    vendors: '<path d="M3 21h18M5 21V7l7-4 7 4v14"/><path d="M9 21v-6h6v6"/>',
    categories: '<path d="M4 7h16M4 12h10M4 17h7"/>',
    files: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/>',
    import: '<path d="M12 3v12"/><path d="m8 11 4 4 4-4"/><path d="M4 19h16"/>',
    unifi: '<circle cx="12" cy="12" r="3"/><path d="M5 5a10 10 0 0 1 14 0M3 19a14 14 0 0 1 18 0"/>',
    industrial: '<rect x="3" y="10" width="18" height="10" rx="1"/><path d="M7 10V6h4v4M13 10V4h4v6M8 14h2M14 14h2"/>',
    messaging: '<path d="M21 11.5a8.4 8.4 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.4 8.4 0 0 1-3.8-.9L3 21l1.9-5.7a8.4 8.4 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.4 8.4 0 0 1 3.8-.9h.5a8.5 8.5 0 0 1 8 8v.5z"/>',
    settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9c.3.6.9 1 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
  };
  return `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths[id] || paths.work}</svg>`;
}
function sidebarNavHtml() {
  return NAV_ITEMS.filter((n) => canSeeNav(n.id)).map((n) => {
    const active = state.view === n.id ? "active" : "";
    let badge = "";
    if (n.badge === "wo") {
      const c = openWOCount();
      if (c > 0) badge = `<span class="nav-badge" title="Open work orders">${c}</span>`;
    }
    if (n.badge === "req") {
      const c = state.pendingRequestCount || 0;
      if (c > 0) badge = `<span class="nav-badge" title="Pending requests">${c}</span>`;
    }
    return `<button type="button" class="nav-item ${active}" data-view="${n.id}" data-tip="${n.tip}">${navIcon(n.id)}<span class="nav-label">${esc(t(n.labelKey, n.fallback))}</span>${badge}</button>`;
  }).join("");
}
function sidebarFootHtml() {
  return `<div class="sidebar-foot">
    <label class="sidebar-select">${esc(t("top.language", "Language"))}
      <select id="langSelect" data-testid="lang-select" data-tip="tips.btn_lang">${window.CMMSI18n ? window.CMMSI18n.optionsHtml() : '<option value="en-US">English (US)</option>'}</select>
    </label>
    <label class="sidebar-select">${esc(t("top.theme", "Theme"))}
      <select id="themeSel" data-tip="tips.btn_theme">
        <option value="bright">${esc(t("top.theme_bright", "Bright"))}</option>
        <option value="shop">${esc(t("top.theme_shop", "Shop"))}</option>
        <option value="broadcast">${esc(t("top.theme_dark", "Dark"))}</option>
        <option value="glass">${esc(t("top.theme_glass", "Glass"))}</option>
      </select>
    </label>
    <div class="sidebar-util">
      ${canImportCenter() ? `<button type="button" class="icon-btn" id="openImportCenterBtn" title="${esc(t("nav.import", "Import Center"))}" data-tip="tips.nav_import">${navIcon("import")}</button>` : ""}
      <button type="button" class="icon-btn" id="openImportsBtn" title="${esc(t("sidebar.imports", "Open Imports"))}" data-tip="tips.btn_menu">${navIcon("files")}</button>
      <button type="button" class="icon-btn" id="helpWizardBtn" title="${esc(t("sidebar.help", "Help / Wizard"))}">${navIcon("requests")}</button>
      <button type="button" class="icon-btn" id="quickCalBtn" title="${esc(t("sidebar.calendar", "Calendar"))}">${navIcon("pm")}</button>
      <button type="button" class="icon-btn" id="accountMenuBtn" title="${esc(t("sidebar.account", "Account"))}">${navIcon("people")}</button>
    </div>
    ${state.accountMenuOpen ? `<div class="account-pop">
      <div class="muted">${esc(headerIdentity())}</div>
      <button type="button" class="btn small" id="changePasswordBtn">${esc(t("sidebar.change_password", "Change Password"))}</button>
      <button type="button" class="btn small" id="logoutBtn" data-tip="tips.btn_logout">${esc(t("sidebar.sign_out", "Sign Out"))}</button>
    </div>` : ""}
    ${state.appVersion ? `<div class="sidebar-version muted" title="Open-CMMS">v${esc(state.appVersion)}</div>` : ""}
  </div>`;
}
function workspaceHeaderActions() {
  const canManage = state.user && state.user.permissions && state.user.permissions.manage_work_orders;
  if (state.view === "work" && canManage) {
    return `<button class="btn primary" id="newWOHeaderBtn" type="button">${esc(t("actions.new_wo", "+ Work Order"))}</button>`;
  }
  if (state.view === "analytics") {
    return `<button class="btn" id="menuBtn" data-tip="tips.btn_menu">${esc(t("top.menu", "Menu"))}</button>
      <div class="hud-menu">
        <button class="btn" id="hudMenuBtn" data-tip="tips.btn_hud">${esc(t("top.hud_panels", "HUD Panels"))}</button>
        ${state.hudMenuOpen ? `<div class="hud-menu-list">${Object.keys(PANEL_LABELS).map((k) => `<label><input type="checkbox" data-panel="${k}" ${panelOn(k) ? "checked" : ""}> ${esc(t("sections." + k, PANEL_LABELS[k]))}</label>`).join("")}</div>` : ""}
      </div>`;
  }
  if (state.view === "settings") {
    return `<button class="btn" id="menuBtn" data-tip="tips.btn_menu">${esc(t("top.menu", "Menu"))}</button>`;
  }
  return "";
}
function render() {
  const root = document.getElementById("app");
  if (!state.user && !state.needTotp) { root.innerHTML = loginView(); bindLogin(); return; }
  if (state.needTotp) { root.innerHTML = totpView(); bindTotp(); return; }
  if (state.user && state.user.must_change_password) { root.innerHTML = forcePasswordView(); bindForcePassword(); return; }
  // legacy view aliases
  if (state.view === "cockpit") state.view = "analytics";
  if (state.view === "team") state.view = "people";
  if (state.view === "exports") state.view = "settings";
  root.innerHTML = `
    <div class="shell ${state.sidebarOpen ? "sidebar-open" : ""}">
      <div class="sidebar-backdrop ${state.sidebarOpen ? "visible" : ""}" id="sidebarBackdrop"></div>
      <aside class="sidebar ${state.sidebarOpen ? "open" : ""}" id="appSidebar">
        <div class="sidebar-brand">
          <div class="brand-mark">OC</div>
          <div>
            <div class="brand">${esc(t("brand", "Open-CMMS"))}</div>
            <div class="brand-sub muted">${esc(state.org || "")}</div>
          </div>
        </div>
        <nav class="sidebar-nav">${sidebarNavHtml()}</nav>
        ${sidebarFootHtml()}
      </aside>
      <div class="workspace">
        <header class="workspace-header">
          <div class="workspace-header-left">
            <button type="button" class="menu-toggle" id="sidebarToggle" aria-label="Menu">☰</button>
            <h1 class="workspace-title">${esc(panelTitle())}</h1>
          </div>
          <div class="workspace-header-right">
            <span class="header-identity muted">${esc(headerIdentity())}</span>
            ${workspaceHeaderActions()}
          </div>
        </header>
        <main class="workspace-main main" id="mainView">
          ${tutorialView()}
          ${state.flash ? `<div class="flash">${esc(state.flash)}</div>` : ""}
          ${state.error ? `<div class="error">${esc(state.error)}</div>` : ""}
          ${viewBody()}
        </main>
      </div>
    </div>
    <div id="modalHost"></div>
    ${state.hubOpen ? hubView() : ""}
    ${state.wizardOpen ? wizardView() : ""}
  `;
  const themeSel = document.getElementById("themeSel");
  if (themeSel) themeSel.value = state.prefs.theme;
  bindShell();
  mountCharts();
  mountCampus();
  mountGrid();
  highlightTour();
}

function navBtn(id, label) {
  return `<button data-view="${id}" class="${state.view === id ? "active" : ""}" data-tip="tips.nav_${id}">${esc(label)}</button>`;
}
function viewBody() {
  if (state.view === "assets") return assetsPanelView();
  if (state.view === "locations") return locationsPanelView();
  if (state.view === "work") return workOrdersPanelView();
  if (state.view === "pm") return pmPanelView();
  if (state.view === "people" || state.view === "team") return teamView();
  if (state.view === "settings" || state.view === "exports") return exportsView();
  if (state.view === "requests") return requestsPanelView();
  if (state.view === "parts") return partsPanelView();
  if (state.view === "meters") return metersPanelView();
  if (state.view === "vendors") return vendorsPanelView();
  if (state.view === "categories") return categoriesPanelView();
  if (state.view === "files") return filesPanelView();
  if (state.view === "import") return importCenterView();
  if (state.view === "industrial") return industrialDiscoveryView();
  if (state.view === "unifi") return `<div id="unifiPanel">${panel(t("nav.unifi", "UniFi Discovery"), unifiPanel())}</div>`;
  if (state.view === "messaging") return `<div id="teamMessagingPanel">${panel(t("nav.messaging", "Team Messaging"), teamMessagingPanel())}</div>`;
  return cockpitView();
}
function headerIdentity() {
  const org = state.org || "";
  const username = state.user.username || "";
  const role = titleCaseLabel(state.user.role || "");
  if (username.toLowerCase() === String(state.user.role || "").toLowerCase()) {
    return org + " · " + role;
  }
  return org + " · " + username + " · " + role;
}

function loginView() {
  return `<div class="login-wrap"><form class="login-card stack" id="loginForm">
    <div class="login-lang-row">
      <label>${esc(t("top.language", "Language"))}
        <select id="langSelect" data-testid="lang-select" data-tip="tips.btn_lang">
          ${window.CMMSI18n ? window.CMMSI18n.optionsHtml() : '<option value="en-US">English (US)</option>'}
        </select>
      </label>
    </div>
    <h1>${esc(t("login.title", "Open-CMMS"))}</h1>
    <p class="muted">${esc(t("login.subtitle", "Self-hosted maintenance cockpit."))}</p>
    <label>${esc(t("login.username", "Username"))} <input name="username" autocomplete="username" value="admin"></label>
    <label>${esc(t("login.password", "Password"))} <input name="password" type="password" autocomplete="current-password"></label>
    <button class="btn primary" type="submit">${esc(t("login.submit", "Sign In"))}</button>
    ${state.showDefaultLoginHint ? `<p class="muted" id="defaultLoginHint">First-run demo: admin / ChangeMe-Admin-1!</p>` : ""}
    <div id="loginErr" class="error hidden"></div>
  </form></div>`;
}
function totpView() {
  return `<div class="login-wrap"><form class="login-card stack" id="totpForm">
    <h1>Two-Factor Code</h1>
    <label>Authenticator Code <input name="code" inputmode="numeric"></label>
    <button class="btn primary" type="submit">Verify</button>
    <div id="loginErr" class="error hidden"></div>
  </form></div>`;
}

function cockpitView() {
  const a = state.analytics || {};
  const unlocked = state.prefs.unlockGrid;
  const mods = [];
  if (panelOn("kpis")) mods.push(mod("kpis", "KPIs", `<section class="kpi-strip">
    ${kpi("Open Work Orders", a.open_work_orders ?? 0)}
    ${kpi("PM Compliance", (a.pm_compliance_pct ?? 0) + "%")}
    ${kpi("Avg MTBF", (a.avg_mtbf_days ?? 0) + " Days")}
    ${kpi("PM vs Reactive", a.pm_vs_reactive_ratio || "0 : 0")}
    ${kpi("Cost per Asset", "$" + (a.cost_per_asset ?? 0))}
  </section>`));
  if (panelOn("trends")) mods.push(mod("trends", "Trends", `
    <div class="range-btns">${["1D","1W","1M","3M","1Y","All"].map((r) => `<button class="btn small ${state.prefs.chartRange===r?"primary":""}" data-range="${r}">${r}</button>`).join("")}</div>
    <div class="chart-wrap"><canvas id="woChart" class="chart-canvas"></canvas></div>
    <p class="muted">Wheel to zoom, drag to pan, ${chartHint()}.</p>`));
  if (panelOn("failing")) mods.push(mod("failing", "Failing", table(["Asset", "Reactive Jobs"], (a.top_failing_assets || []).map((r) => [esc(r.name), r.count]))));
  if (panelOn("burn")) mods.push(mod("burn", "Burn Rate", `
    <div class="range-btns">${["1D","1W","1M","3M","1Y","All"].map((r) => `<button class="btn small ${state.prefs.chartRange===r?"primary":""}" data-range="${r}">${r}</button>`).join("")}</div>
    <div class="chart-wrap"><canvas id="burnChart" class="chart-canvas"></canvas></div>
    <p class="muted">Wheel to zoom, drag to pan, ${chartHint()}.</p>`));
  if (panelOn("life")) mods.push(mod("life", "Life Comparison", table(["Part", "Rated Days", "Actual Days", "Samples"], (a.life_comparison || []).map((r) => [esc(r.part), r.manufacturer_life_days, r.avg_actual_life_days, r.samples]))));
  mods.push(mod("pmqueue", "Inspect-First PM Queue", table(["PM", "Next Due", "Interval", "Approved"], state.pms.map((pm) => [esc(pm.name), esc(pm.next_due), pm.interval_days + " d", pm.approved ? pill("Approved") : pill("Open")]))));
  return `<div class="toolbar">
    <button class="btn" id="printKPI" type="button">Print KPI Report</button>
    <div class="kpi-share-wrap">
      <button class="btn kpi-share-btn" id="shareKPIBtn" type="button" title="Share KPI Report" aria-label="Share KPI Report" aria-expanded="${state.kpiShareOpen ? "true" : "false"}"><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8"/><polyline points="16 6 12 2 8 6"/><line x1="12" y1="2" x2="12" y2="15"/></svg><span>Share</span></button>
      ${state.kpiShareOpen ? `<div class="kpi-share-menu" id="kpiShareMenu" role="menu">
        <button class="btn small" type="button" role="menuitem" data-kpi-share="email">✉️ Email KPI Summary</button>
        <button class="btn small" type="button" role="menuitem" data-kpi-share="copy">📋 Copy Summary</button>
        <button class="btn small" type="button" role="menuitem" data-kpi-share="pdf">📄 Save PDF</button>
        <button class="btn small" type="button" role="menuitem" data-kpi-share="teams">💬 Send to Teams / Messaging</button>
        <button class="btn small" type="button" role="menuitem" data-kpi-share="native">🪟 Windows Share Sheet</button>
      </div>` : ""}
    </div>
  </div>
    <div class="hud-stage ${unlocked ? "unlocked" : "locked"}" id="hudStage">${mods.join("")}</div>`;
}
function mod(id, title, body) {
  const box = state.prefs.modules[id] || defaultBox(id);
  const style = state.prefs.unlockGrid ? `left:${box.x}px;top:${box.y}px;width:${box.w}px;height:${box.h}px;z-index:${box.z || 3};` : "";
  return `<section class="panel hud-mod" data-mod="${id}" style="${style}"><h2>${esc(title)}</h2><div class="body">${body}</div><span class="resize" data-resize="${id}"></span></section>`;
}
function defaultBox(id) {
  const map = {
    kpis: { x: 12, y: 12, w: 980, h: 120 },
    trends: { x: 12, y: 148, w: 640, h: 300 },
    failing: { x: 668, y: 148, w: 324, h: 300 },
    burn: { x: 12, y: 464, w: 490, h: 260 },
    life: { x: 518, y: 464, w: 474, h: 260 },
    pmqueue: { x: 12, y: 740, w: 980, h: 220 },
  };
  return map[id] || { x: 20, y: 20, w: 320, h: 200 };
}
function kpi(label, value) {
  const tone = { "Open Work Orders": "amber", "PM Compliance": "ok", "Avg MTBF": "cyan", "PM vs Reactive": "info", "Cost per Asset": "accent" }[label] || "info";
  return `<div class="kpi ${tone}"><div class="label">${esc(label)}</div><div class="value">${esc(value)}</div></div>`;
}
function panel(title, body) { return `<section class="panel"><h2>${esc(title)}</h2><div class="body">${body}</div></section>`; }
function table(headers, rows, rowAttrs) {
  if (!rows.length) return `<p class="muted">No rows yet.</p>`;
  return `<table><thead><tr>${headers.map((h) => `<th>${h}</th>`).join("")}</tr></thead><tbody>
    ${rows.map((r, i) => `<tr${rowAttrs && rowAttrs[i] ? " " + rowAttrs[i] : ""}>${r.map((c) => `<td>${c}</td>`).join("")}</tr>`).join("")}</tbody></table>`;
}

function assetsView() {
  const asset = state.assets.find((a) => a.id === state.selectedAsset) || state.assets[0];
  const history = state.workOrders.filter((w) => asset && w.asset_id === asset.id);
  const buildings = (state.campus.buildings || []);
  const current = buildings.find((b) => b.name === (state.campusMap && state.campusMap.building)) || buildings[0];
  const floors = current ? current.floors || [] : [];
  const pin = state.selectedCampusPin;
  const canSetup = state.user.role === "Admin";
  return `<div class="toolbar">
    ${canSetup ? `<button class="btn primary" id="addBuilding" data-tip="tips.btn_add_building">${esc(t("actions.add_building", "+ Add Building"))}</button>
      <button class="btn" id="addRoom" data-tip="tips.btn_add_room">${esc(t("actions.add_room", "+ Add Room / Floor"))}</button>` : ""}
    ${(state.user.role === "Admin" || state.user.permissions.manage_work_orders) ? `<button class="btn" id="addAsset" data-tip="tips.btn_add_asset">${esc(t("actions.add_asset", "+ Add Asset"))}</button>` : ""}
    <button class="btn" id="openImportsBtn" type="button" title="Open local Imports folder (Assets, Pictures, Floorplans, Manuals)">📂 Open Imports Folder</button>
  </div>
  <div class="grid-2">
    ${panel(t("sections.assets_tree", "Building → Room → Equipment → Components"), treeHtml())}
    ${panel(asset ? asset.name : "Asset", assetDetail(asset, history))}
  </div>
  ${panel(t("sections.campus_map", "Campus World Map"), buildings.length ? `
    <div class="toolbar">
      <button class="btn small" id="rotateToggle" data-tip="tips.btn_rotate">${state.campusCam.rotate === false ? "Rotate Campus" : "Keep Stationary"}</button>
      <button class="btn small" id="zoomIn" data-tip="tips.btn_zoom_in">Zoom In</button>
      <button class="btn small" id="zoomOut" data-tip="tips.btn_zoom_out">Zoom Out</button>
      ${buildings.map((b) => `<button class="btn small" data-bldg="${esc(b.name)}">${esc(b.name)}</button>`).join("")}
    </div>
    <div class="toolbar" id="floorBar">
      ${floors.map((f) => `<button class="btn small" data-floor="${esc(f.label)}">${esc(f.label)}</button>`).join("")}
    </div>
    <canvas id="campusCanvas" class="campus-canvas"></canvas>
    ${pin ? `<div class="stack" style="margin-top:10px"><div>${esc(pin.label)} ${pill(pin.status)}</div>
      <button class="btn primary" id="campusWO">1-Click Inspect Work Order</button></div>` : `<p class="muted">Zoom or click a building to peel the roof and inspect floor pins.</p>`}
  ` : `<div class="empty-card stack">
      <h3>Your campus map is ready for the first building.</h3>
      <p class="muted">Add a building, then rooms and assets. Each building appears here automatically.</p>
      ${canSetup ? `<button class="btn primary" id="addFirstBuilding">+ Add Your First Building</button>` : `<p class="muted">Ask an Admin to add the first building.</p>`}
    </div>`)}
  <div id="unifiPanel">${panel("Ubiquiti UniFi Discovery & Health Monitor (Network · Protect · Access)", unifiPanel())}</div>
  ${panel("Site Photos / Build From Parts", photoIntake())}
  ${panel("Custom Field Definitions · Assets", fieldEditor("asset"))}`;
}
function photoIntake() {
  const tagging = (state.photos || []).find((p) => p.id === state.tagPhotoId);
  const step = TAG_STEPS[state.tagStep] || TAG_STEPS[0];
  return `<div class="stack">
    <p class="muted">Collect photos piece by piece. Drop one image, then tag that photo one field at a time: Building, Floor, Room, and Asset Name. Link the finished photo to a map pin or floor layer. Files stay in local <code>data/photos/</code>.</p>
    <ol class="muted">
      <li>Create a folder on the host such as <code>data/photos/inbox</code> for unsorted shots.</li>
      <li>Upload one interior, exterior, or property photo.</li>
      <li>Tag Building, then Floor, then Room, then Asset Name, then Pin ID.</li>
      <li>Repeat for the next photo. Nothing is batched.</li>
    </ol>
    <div class="dropzone" id="dropzone">Drop a photo here or choose a file
      <input id="photoFile" type="file" accept="image/*">
    </div>
    ${tagging ? `<form class="stack tag-wizard" id="tagWizard">
      <strong>Tag ${esc(tagging.original_name)} · Step ${state.tagStep + 1} / ${TAG_STEPS.length}</strong>
      <img class="tag-preview" src="${esc(tagging.url)}" alt="${esc(tagging.original_name)}">
      <label>${step[1]} <input name="value" value="${esc(tagging[step[0]] || "")}" autofocus></label>
      <div class="toolbar">
        <button class="btn primary" type="submit">${state.tagStep + 1 === TAG_STEPS.length ? "Save Pin Link" : "Next Tag"}</button>
        <button class="btn" type="button" id="skipTag">Skip Field</button>
      </div>
    </form>` : ""}
    <div class="photo-grid">${(state.photos || []).map((p) => `
      <article class="photo-card">
        <img src="${esc(p.url)}" alt="${esc(p.original_name)}">
        <div class="body stack">
          <strong>${esc(p.original_name)}</strong>
          <div class="muted">${esc(p.building || "Untagged")} · ${esc(p.floor || "—")} · ${esc(p.room || "—")}</div>
          <div>${esc(p.asset_name || "No Asset")} ${p.pin_id ? pill(p.pin_id) : ""}</div>
          <button class="btn small" data-retag="${p.id}">Tag This Photo</button>
        </div>
      </article>`).join("") || "<p class='muted'>No photos yet.</p>"}</div>
  </div>`;
}
function iconEdit(attrs) {
  return `<button type="button" class="btn icon-btn" title="Edit" aria-label="Edit"${attrs}><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9c.3.6.9 1 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"></path></svg></button>`;
}

function iconDelete(attrs) {
  return `<button type="button" class="btn icon-btn icon-danger" title="Delete" aria-label="Delete"${attrs}><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 6h18"></path><path d="M8 6V4h8v2"></path><path d="M19 6l-1 14H6L5 6"></path><path d="M10 11v6"></path><path d="M14 11v6"></path></svg></button>`;
}

function treeHtml() {
  const locRoots = state.locations.filter((l) => !l.parent_id);
  const canSetup = state.user.role === "Admin";
  const renderLoc = (loc, depth) => {
    const kids = state.locations.filter((l) => l.parent_id === loc.id);
    const assets = state.assets.filter((a) => a.location_id === loc.id && !a.parent_asset_id);
    return `<div class="tree-row loc-row" style="--depth:${depth}">
      <span class="tree-main"><span class="tree-name">${esc(loc.name)}</span><span class="tree-type">${titleCaseLabel(loc.kind)}</span></span>
      <span class="tree-actions">${canSetup ? iconEdit(` data-edit-loc="${loc.id}"`) + iconDelete(` data-del-loc="${loc.id}"`) : ""}</span>
    </div>
    ${assets.map((a) => renderAsset(a, depth + 1)).join("")}${kids.map((k) => renderLoc(k, depth + 1)).join("")}`;
  };
  if (!locRoots.length) return `<p class="muted">No buildings yet. Use + Add Building to start.</p>`;
  return `<div class="tree">${locRoots.map((l) => `<div class="tree-group">${renderLoc(l, 0)}</div>`).join("")}</div>`;
}

function renderAsset(a, depth) {
  const kids = state.assets.filter((x) => x.parent_asset_id === a.id);
  return `<div class="tree-row loc-row" style="--depth:${depth}">
    <button class="row ${state.selectedAsset === a.id ? "active" : ""}" data-asset="${a.id}" data-asset-tip="${a.id}">${esc(a.name)}<span class="tree-type">${titleCaseLabel(a.kind)}</span>${pill(a.status)}</button>
    ${(state.user.role === "Admin" || state.user.permissions.manage_work_orders) ? iconEdit(` data-edit-asset="${a.id}"`) + iconDelete(` data-del-asset="${a.id}"`) : ""}
  </div>
  ${kids.map((k) => renderAsset(k, depth + 1)).join("")}`;
}

function assetDetail(asset, history) {
  if (!asset) return `<p class="muted">Select an asset.</p>`;
  const fields = fieldsForAsset(asset);
  const it = isITAsset(asset);
  return `<div class="stack">
    <div>${pill(asset.status)} ${titleCaseLabel(asset.kind)}</div>
    ${(state.user.role === "Admin" || state.user.permissions.manage_work_orders) ? `<div class="toolbar">${iconEdit(` data-edit-asset="${asset.id}"`)}${iconDelete(` data-del-asset="${asset.id}"`)}</div>` : ""}
    <div>Location: ${esc(locName(asset.location_id))}</div>
    <div>Serial: ${esc(asset.serial || "—")}</div>
    ${(it || asset.mac || asset.ip || asset.license_info) ? `<div>MAC: ${esc(asset.mac || "—")} · IP: ${esc(asset.ip || "—")}</div><div style="white-space:pre-wrap">License: ${esc(asset.license_info || "—")}</div>` : ""}
    <div><strong>Custom Fields</strong>${fields.map((f) => `<div>${esc(f.label)}: ${esc((asset.custom_fields || {})[f.field_key] || "—")}</div>`).join("") || "<div class='muted'>None</div>"}</div>
    <div><strong>Repair History</strong>${table(["WO", "Title", "Status", "Cost"], history.slice(0, 12).map((w) => [esc(w.number), esc(w.title), pill(w.status), "$" + w.cost]))}</div>
  </div>`;
}


function avatarHtml(userOrId, size) {
  const u = typeof userOrId === "object" && userOrId ? userOrId : (state.assignees || state.users || []).find((x) => x.id === userOrId);
  const name = u ? (u.username || "?") : (userOrId ? "User #" + userOrId : "Unassigned");
  const role = u ? (u.role || "") : "";
  const tip = esc(name + (role ? " · " + titleCaseLabel(role) : ""));
  const sz = size || 32;
  if (u && u.avatar_url) {
    return `<span class="avatar" title="${tip}" style="width:${sz}px;height:${sz}px"><img src="${esc(u.avatar_url)}" alt="${esc(name)}"></span>`;
  }
  if (u && u.avatar_icon) {
    return `<span class="avatar avatar-icon" title="${tip}" style="width:${sz}px;height:${sz}px">${esc(u.avatar_icon.slice(0, 2))}</span>`;
  }
  const initials = String(name).split(/\s+/).map((p) => p[0]).join("").slice(0, 2).toUpperCase() || "?";
  const hue = (String(name).split("").reduce((a, c) => a + c.charCodeAt(0), 0) % 360);
  return `<span class="avatar avatar-initials" title="${tip}" style="width:${sz}px;height:${sz}px;background:hsl(${hue} 55% 42%)">${esc(initials)}</span>`;
}
function statusDot(status) {
  const s = String(status || "open").toLowerCase();
  const cls = s === "done" ? "done" : s === "in_progress" ? "progress" : s === "on_hold" ? "hold" : "open";
  return `<span class="status-cell"><span class="status-dot ${cls}"></span>${esc(titleCaseLabel(s))}</span>`;
}
function prioPill(priority) {
  const p = String(priority || "none").toLowerCase();
  const map = { critical: "critical", high: "high", medium: "medium", normal: "medium", low: "low", none: "none", "": "none" };
  const cls = map[p] || "none";
  const label = p === "normal" ? "MEDIUM" : (p || "NONE").toUpperCase();
  return `<span class="prio ${cls}">${esc(label)}</span>`;
}
function persistWOUI() {
  try {
    localStorage.setItem("cmms.woPageSize", String(state.woPageSize));
    localStorage.setItem("cmms.woViewMode", state.woViewMode);
  } catch {}
}
function filteredWorkOrders() {
  let rows = (state.workOrders || []).slice();
  const q = String(state.woSearch || "").trim().toLowerCase();
  if (q) {
    rows = rows.filter((w) => {
      const hay = [w.number, w.title, w.description, assetName(w.asset_id), locName(w.location_id), assigneeName(w.assignee_id), w.status, w.priority].join(" ").toLowerCase();
      return hay.includes(q);
    });
  }
  if (state.woStatusFilter && state.woStatusFilter.length) {
    rows = rows.filter((w) => state.woStatusFilter.includes(w.status));
  } else if (state.woFilter && state.woFilter !== "all") {
    rows = rows.filter((w) => w.status === state.woFilter);
  }
  if (state.woPriorityFilter && state.woPriorityFilter.length) {
    rows = rows.filter((w) => {
      const p = String(w.priority || "none").toLowerCase();
      return state.woPriorityFilter.some((f) => f === p || (f === "medium" && p === "normal") || (f === "none" && !p));
    });
  }
  const sort = state.woSort || { key: "id", dir: "desc" };
  const dir = sort.dir === "asc" ? 1 : -1;
  rows.sort((a, b) => {
    const key = sort.key;
    let av, bv;
    if (key === "worker") { av = assigneeName(a.assignee_id); bv = assigneeName(b.assignee_id); }
    else if (key === "asset") { av = assetName(a.asset_id); bv = assetName(b.asset_id); }
    else if (key === "location") { av = locName(a.location_id); bv = locName(b.location_id); }
    else if (key === "title") { av = a.title || ""; bv = b.title || ""; }
    else if (key === "status") { av = a.status || ""; bv = b.status || ""; }
    else if (key === "priority") { av = a.priority || ""; bv = b.priority || ""; }
    else if (key === "due") { av = a.due_at || ""; bv = b.due_at || ""; }
    else { av = a.id; bv = b.id; }
    if (av < bv) return -1 * dir;
    if (av > bv) return 1 * dir;
    return 0;
  });
  return rows;
}
function ensureDeepLinkPage() {
  if (!state.highlightWOId) return;
  const rows = filteredWorkOrders();
  const idx = rows.findIndex((w) => w.id === state.highlightWOId);
  if (idx < 0) return;
  const size = state.woPageSize || 25;
  state.woPage = Math.floor(idx / size) + 1;
}
function sortHeader(key, label) {
  const active = state.woSort && state.woSort.key === key;
  const arrow = active ? (state.woSort.dir === "asc" ? " ▲" : " ▼") : "";
  return `<th class="sortable" data-sort="${key}">${esc(label)}${arrow}</th>`;
}
function woFiltersBar() {
  const statuses = [["open", t("filters.open", "Open")], ["in_progress", t("filters.in_progress", "In Progress")], ["on_hold", t("filters.on_hold", "On Hold")], ["done", t("filters.done", "Done")]];
  const priorities = [["none", t("filters.none", "None")], ["low", t("filters.low", "Low")], ["medium", t("filters.medium", "Medium")], ["high", t("filters.high", "High")], ["critical", t("filters.critical", "Critical")]];
  return `<div class="wo-toolbar">
    <div class="view-toggle" role="tablist">
      <button type="button" class="${state.woViewMode === "list" ? "active" : ""}" data-wo-mode="list">${esc(t("views.list", "List View"))}</button>
      <button type="button" class="${state.woViewMode === "kanban" ? "active" : ""}" data-wo-mode="kanban">${esc(t("views.kanban", "Column View"))}</button>
      <button type="button" class="${state.woViewMode === "calendar" ? "active" : ""}" data-wo-mode="calendar">${esc(t("views.calendar", "Calendar View"))}</button>
    </div>
    <div class="search-bar">
      <span class="search-icon" aria-hidden="true">🔍</span>
      <input id="woSearch" type="search" placeholder="${esc(t("table.search", "Search…"))}" value="${esc(state.woSearch || "")}">
    </div>
  </div>
  <div class="filter-pills">
    <span class="filter-label">${esc(t("filters.status", "Status"))}</span>
    ${statuses.map(([v, label]) => `<button type="button" class="${(state.woStatusFilter || []).includes(v) ? "active" : ""}" data-status-filter="${v}">${esc(label)}</button>`).join("")}
    <span class="filter-label">${esc(t("filters.priority", "Priority"))}</span>
    ${priorities.map(([v, label]) => `<button type="button" class="${(state.woPriorityFilter || []).includes(v) ? "active" : ""}" data-prio-filter="${v}">${esc(label)}</button>`).join("")}
    <button type="button" class="btn small" id="clearWOFilters">${esc(t("table.clear", "Clear"))}</button>
  </div>`;
}
function woListTable() {
  const rows = filteredWorkOrders();
  const size = state.woPageSize || 25;
  const total = rows.length;
  const pages = Math.max(1, Math.ceil(total / size));
  if (state.woPage > pages) state.woPage = pages;
  const start = (state.woPage - 1) * size;
  const pageRows = rows.slice(start, start + size);
  const canManage = state.user.permissions.manage_work_orders;
  const end = total === 0 ? 0 : Math.min(total, start + pageRows.length);
  return `<div class="data-table-wrap"><table class="data-table">
    <thead><tr>
      ${sortHeader("id", t("table.id", "ID"))}
      ${sortHeader("status", t("table.status", "STATUS"))}
      ${sortHeader("title", t("table.title", "TITLE"))}
      ${sortHeader("priority", t("table.priority", "PRIORITY"))}
      ${sortHeader("worker", t("table.worker", "WORKER"))}
      ${sortHeader("location", t("table.location", "LOCATION NAME"))}
      ${sortHeader("asset", t("table.asset", "ASSET NAME"))}
      ${sortHeader("due", t("table.due", "DUE DATE"))}
      <th></th>
    </tr></thead>
    <tbody>${pageRows.map((w) => `<tr data-wo-tip="${w.id}" data-wo-row="${w.id}"${state.highlightWOId === w.id ? ' class="wo-highlight"' : ""}>
      <td class="mono">${esc(w.number || w.id)}</td>
      <td>${statusDot(w.status)}</td>
      <td><strong>${esc(w.title)}</strong></td>
      <td>${prioPill(w.priority)}</td>
      <td class="worker-cell">${w.assignee_id ? avatarHtml(w.assignee_id) : '<span class="muted">—</span>'}<span>${esc(assigneeName(w.assignee_id))}</span></td>
      <td>${esc(locName(w.location_id))}</td>
      <td>${esc(assetName(w.asset_id))}</td>
      <td>${esc(w.due_at || "—")}</td>
      <td class="row-actions"><button class="btn small" data-print-wo="${w.id}">${esc(t("actions.print", "Print"))}</button>
        ${canManage && w.status !== "done" ? `<button class="btn small" data-advance="${w.id}">${esc(t("actions.advance", "Advance"))}</button>` : ""}</td>
    </tr>`).join("") || `<tr><td colspan="9" class="muted">No work orders match.</td></tr>`}</tbody>
  </table></div>
  <div class="table-footer">
    <label>${esc(t("table.rows_per_page", "Rows per page"))}
      <select id="woPageSize">${[10, 25, 50, 100].map((n) => `<option value="${n}" ${state.woPageSize === n ? "selected" : ""}>${n}</option>`).join("")}</select>
    </label>
    <span class="range-count">${total === 0 ? "0" : (start + 1)}–${end} ${esc(t("table.of", "of"))} ${total}</span>
    <div class="pager">
      <button type="button" class="btn small" id="woPrev" ${state.woPage <= 1 ? "disabled" : ""}>&lt;</button>
      <button type="button" class="btn small" id="woNext" ${state.woPage >= pages ? "disabled" : ""}>&gt;</button>
    </div>
  </div>`;
}
function woKanban() {
  const rows = filteredWorkOrders();
  const cols = [
    ["open", t("filters.open", "Open")],
    ["in_progress", t("filters.in_progress", "In Progress")],
    ["on_hold", t("filters.on_hold", "On Hold")],
    ["done", t("filters.done", "Done")],
  ];
  const canManage = state.user.permissions.manage_work_orders;
  return `<div class="kanban-board">${cols.map(([status, label]) => {
    const cards = rows.filter((w) => w.status === status);
    return `<section class="kanban-col" data-kanban-status="${status}">
      <header class="kanban-col-head"><strong>${esc(label)}</strong><span class="nav-badge">${cards.length}</span></header>
      <div class="kanban-cards">${cards.map((w) => `<article class="kanban-card" data-wo-tip="${w.id}" data-open-wo="${w.id}">
        <div class="kanban-card-top">${prioPill(w.priority)}${w.assignee_id ? avatarHtml(w.assignee_id, 28) : ""}</div>
        <strong>${esc(w.title)}</strong>
        <div class="muted">${esc(w.number)} · ${esc(assetName(w.asset_id))} · ${esc(locName(w.location_id))}</div>
        ${canManage && status !== "done" ? `<button type="button" class="btn small" data-advance="${w.id}">${esc(t("actions.advance", "Advance"))}</button>` : ""}
      </article>`).join("") || `<p class="muted">Empty</p>`}</div>
    </section>`;
  }).join("")}</div>`;
}
function woCalendar() {
  const base = state.calMonth instanceof Date ? state.calMonth : new Date();
  const year = base.getFullYear();
  const month = base.getMonth();
  const first = new Date(year, month, 1);
  const startPad = first.getDay();
  const daysInMonth = new Date(year, month + 1, 0).getDate();
  const title = first.toLocaleString(undefined, { month: "long", year: "numeric" });
  const cells = [];
  const todayIso = new Date().toISOString().slice(0, 10);
  for (let i = 0; i < startPad; i++) cells.push(`<div class="cal-day empty"></div>`);
  for (let d = 1; d <= daysInMonth; d++) {
    const iso = `${year}-${String(month + 1).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
    const wos = (state.workOrders || []).filter((w) => String(w.due_at || "").slice(0, 10) === iso);
    const pms = (state.pms || []).filter((p) => String(p.next_due || "").slice(0, 10) === iso);
    cells.push(`<div class="cal-day${iso === todayIso ? " today" : ""}">
      <div class="cal-day-num">${d}</div>
      ${wos.map((w) => `<button type="button" class="cal-chip wo" data-open-wo="${w.id}" title="${esc(w.title)}">${esc(w.title)}</button>`).join("")}
      ${pms.map((p) => `<button type="button" class="cal-chip pm" data-edit-pm="${p.id}" title="${esc(p.name)}">${esc(p.name)}</button>`).join("")}
    </div>`);
  }
  return `<div class="cal-toolbar toolbar">
    <button type="button" class="btn small" id="calPrev">&lt;</button>
    <strong>${esc(title)}</strong>
    <button type="button" class="btn small" id="calNext">&gt;</button>
    <button type="button" class="btn small" id="calToday">${esc(t("table.today", "Today"))}</button>
  </div>
  <div class="cal-grid">${["Sun","Mon","Tue","Wed","Thu","Fri","Sat"].map((d) => `<div class="cal-dow">${d}</div>`).join("")}${cells.join("")}</div>`;
}
function workOrdersPanelView() {
  const canManage = state.user.permissions.manage_work_orders;
  const big = state.prefs.density === "large" ? "big" : "";
  let body = woFiltersBar();
  if (state.woViewMode === "kanban") body += woKanban();
  else if (state.woViewMode === "calendar") body += woCalendar();
  else body += woListTable();
  return `${panel(t("sections.work_orders", "Work Orders"), body)}
    ${canManage && state.woViewMode === "list" ? panel(t("sections.quick_create_wo", "Quick-Create Work Order"), `<form id="woForm" class="stack">
      <label>Title <input name="title" required></label>
      <label>Asset <select name="asset_id">${state.assets.map((a) => `<option value="${a.id}">${esc(a.name)}</option>`).join("")}</select></label>
      <label>Assign Technician <select name="assignee_id"><option value="">Unassigned</option>${(state.assignees || []).map((u) => `<option value="${u.id}">${esc(u.username)}</option>`).join("")}</select></label>
      <label>Priority <select name="priority"><option value="low">Low</option><option value="normal" selected>Normal</option><option value="medium">Medium</option><option value="high">High</option><option value="critical">Critical</option></select></label>
      <label>Description / Notes <textarea name="description" rows="3"></textarea></label>
      <label>Due Date <input name="due_at" type="date"></label>
      <label>Inspect First <select name="inspect_first"><option value="true">Yes</option><option value="false">No</option></select></label>
      <div><button class="btn primary ${big}" type="submit">${esc(t("actions.create_wo", "Create Work Order"))}</button></div></form>`) : ""}
    ${panel("Custom Field Definitions · Work Orders", fieldEditor("work_order"))}`;
}
function pmPanelView() {
  const canManage = state.user.permissions.manage_work_orders;
  const big = state.prefs.density === "large" ? "big" : "";
  return `${canManage ? panel(t("sections.add_pm", "+ Add PM Schedule"), `<form id="pmForm" class="stack">
      <label>Title <input name="name" required></label>
      <label>Asset <select name="asset_id">${state.assets.map((a) => `<option value="${a.id}">${esc(a.name)}</option>`).join("")}</select></label>
      <label>Interval In Days <input name="interval_days" type="number" min="1" value="30"></label>
      <label>Checklist Notes <textarea name="checklist" rows="3"></textarea></label>
      <label>Inspect-First <select name="inspect_first"><option value="true" selected>Yes</option><option value="false">No</option></select></label>
      <button class="btn primary ${big}" type="submit">${esc(t("actions.create_pm", "Create PM Schedule"))}</button></form>`) : ""}
    ${panel(t("sections.pm_schedules", "Inspect-First PM Schedules"), table(["PM","Asset","Interval","Next Due","Finding","Approved",""], state.pms.map((pm) => [
      esc(pm.name), esc(assetName(pm.asset_id)), pm.interval_days + " d", `<span class="nowrap">${esc(pm.next_due)}</span>`, esc(pm.wear_notes || "—"),
      pm.approved ? pill("Approved") : pill("Open"),
      `${state.user.permissions.approve_pms && !pm.approved ? `<button class="btn small" data-approve="${pm.id}">${esc(t("actions.approve", "Approve"))}</button>` : ""}
       ${canManage ? `<button class="btn small" data-inspect="${pm.id}">${esc(t("actions.log_inspect", "Log Inspect"))}</button> ${iconEdit(` data-edit-pm="${pm.id}"`)}${iconDelete(` data-del-pm="${pm.id}"`)}` : ""}`])))}`;
}
function assetsPanelView() {
  const asset = state.assets.find((a) => a.id === state.selectedAsset) || state.assets[0];
  const history = state.workOrders.filter((w) => asset && w.asset_id === asset.id);
  const canSetup = state.user.role === "Admin";
  return `<div class="toolbar">
    ${importQuickBtn()}
    ${canSetup ? `<button class="btn primary" id="addBuilding" data-tip="tips.btn_add_building">${esc(t("actions.add_building", "+ Add Building"))}</button>
      <button class="btn" id="addRoom" data-tip="tips.btn_add_room">${esc(t("actions.add_room", "+ Add Room / Floor"))}</button>` : ""}
    ${(state.user.role === "Admin" || state.user.permissions.manage_work_orders) ? `<button class="btn" id="addAsset" data-tip="tips.btn_add_asset">${esc(t("actions.add_asset", "+ Add Asset"))}</button>` : ""}
  </div>
  <div class="grid-2">
    ${panel(t("sections.assets_tree", "Building → Room → Equipment → Components"), treeHtml())}
    ${panel(asset ? asset.name : "Asset", assetDetail(asset, history))}
  </div>
  ${panel("Custom Field Definitions · Assets", fieldEditor("asset"))}`;
}
function locationsPanelView() {
  const buildings = (state.campus.buildings || []);
  const current = buildings.find((b) => b.name === (state.campusMap && state.campusMap.building)) || buildings[0];
  const floors = current ? current.floors || [] : [];
  const pin = state.selectedCampusPin;
  const canSetup = state.user.role === "Admin";
  return `<div class="toolbar">${importQuickBtn()}</div>
  ${panel(t("nav.locations", "Locations"), table(["Name","Kind","Color",""], state.locations.map((l) => [
    esc(l.name), esc(titleCaseLabel(l.kind)), l.color ? `<span class="swatch" style="background:${esc(l.color)}"></span>` : "—",
    canSetup ? iconEdit(` data-edit-loc="${l.id}"`) + iconDelete(` data-del-loc="${l.id}"`) : ""
  ])))}
  ${panel(t("sections.campus_map", "Campus World Map"), buildings.length ? `
    <div class="toolbar">
      <button class="btn small" id="rotateToggle" data-tip="tips.btn_rotate">${state.campusCam.rotate === false ? "Rotate Campus" : "Keep Stationary"}</button>
      <button class="btn small" id="zoomIn" data-tip="tips.btn_zoom_in">Zoom In</button>
      <button class="btn small" id="zoomOut" data-tip="tips.btn_zoom_out">Zoom Out</button>
      ${buildings.map((b) => `<button class="btn small" data-bldg="${esc(b.name)}">${esc(b.name)}</button>`).join("")}
    </div>
    <div class="toolbar" id="floorBar">${floors.map((f) => `<button class="btn small" data-floor="${esc(f.label)}">${esc(f.label)}</button>`).join("")}</div>
    <canvas id="campusCanvas" class="campus-canvas"></canvas>
    ${pin ? `<div class="stack" style="margin-top:10px"><div>${esc(pin.label)} ${pill(pin.status)}</div>
      <button class="btn primary" id="campusWO">1-Click Inspect Work Order</button></div>` : `<p class="muted">Zoom or click a building to peel the roof and inspect floor pins.</p>`}
  ` : `<div class="empty-card stack"><h3>Your campus map is ready for the first building.</h3>
      ${canSetup ? `<button class="btn primary" id="addFirstBuilding">+ Add Your First Building</button>` : ""}</div>`)}
  ${panel(t("sections.site_photos", "Site Photos / Build From Parts"), photoIntake())}`;
}
function partsPanelView() {
  const canManage = state.user.permissions.manage_work_orders;
  return `<div class="toolbar">${importQuickBtn()}</div>
  ${panel(t("sections.parts_inventory", "Parts Inventory"), `
    ${canManage ? `<form id="partForm" class="toolbar"><input name="name" placeholder="Part name" required><input name="sku" placeholder="SKU"><input name="qty_on_hand" type="number" step="any" placeholder="Qty" value="0"><input name="reorder_level" type="number" step="any" placeholder="Reorder" value="0"><button class="btn primary" type="submit">Add Part</button></form>` : ""}
    <table class="data-table"><thead><tr><th>Part</th><th>SKU</th><th>On Hand</th><th>Reorder</th><th>Rated Life</th><th></th></tr></thead>
    <tbody>${state.parts.map((p) => {
      const low = p.reorder_level > 0 && p.qty_on_hand <= p.reorder_level;
      return `<tr class="${low ? "row-alert" : ""}"><td>${esc(p.name)}</td><td>${esc(p.sku)}</td><td>${p.qty_on_hand}</td><td>${p.reorder_level || 0}${low ? ' <span class="prio high">LOW</span>' : ""}</td><td>${p.manufacturer_life_days || "—"}</td>
      <td>${canManage ? `<button class="btn small" data-del-part="${p.id}">${esc(t("actions.delete", "Delete"))}</button>` : ""}</td></tr>`;
    }).join("") || `<tr><td colspan="6" class="muted">No parts yet.</td></tr>`}</tbody></table>`)}`;
}
function requestsPanelView() {
  const canManage = state.user.permissions.manage_work_orders;
  const canSubmit = canManage || canFeat("submit_wo_requests") || canMod("work_orders", "add");
  return `${canSubmit ? panel("Submit Work Request", `<form id="requestForm" class="stack">
      <label>Title <input name="title" required></label>
      <label>Asset <select name="asset_id"><option value="">—</option>${state.assets.map((a) => `<option value="${a.id}">${esc(a.name)}</option>`).join("")}</select></label>
      <label>Priority <select name="priority"><option value="low">Low</option><option value="normal" selected>Normal</option><option value="medium">Medium</option><option value="high">High</option><option value="critical">Critical</option></select></label>
      <label>Description <textarea name="description" rows="3"></textarea></label>
      <button class="btn primary" type="submit">${esc(t("actions.submit_request", "Submit Request"))}</button></form>`) : ""}
    ${panel(t("nav.requests", "Requests"), `<table class="data-table"><thead><tr><th>ID</th><th>Title</th><th>Priority</th><th>Status</th><th>Requester</th><th></th></tr></thead>
      <tbody>${(state.requests || []).map((r) => `<tr>
        <td>${r.id}</td><td><strong>${esc(r.title)}</strong><div class="muted">${esc(r.description || "")}</div></td>
        <td>${prioPill(r.priority)}</td><td>${statusDot(r.status)}</td><td>${esc(r.requester_name || "—")}</td>
        <td>${r.status === "pending" && canManage ? `<button class="btn small primary" data-approve-req="${r.id}">${esc(t("actions.approve", "Approve"))}</button>
          <button class="btn small" data-decline-req="${r.id}">${esc(t("actions.decline", "Decline"))}</button>` : (r.work_order_id ? `WO #${r.work_order_id}` : "")}</td>
      </tr>`).join("") || `<tr><td colspan="6" class="muted">No requests yet.</td></tr>`}</tbody></table>`)}`;
}
function metersPanelView() {
  const canManage = state.user.permissions.manage_work_orders;
  const meter = state.meters.find((m) => m.id === state.selectedMeter) || state.meters[0];
  return `<div class="grid-2">
    ${panel(t("nav.meters", "Meters"), `
      ${canManage ? `<form id="meterForm" class="toolbar"><input name="name" placeholder="Meter name" required>
        <select name="meter_type"><option value="runtime_hours">Runtime Hours</option><option value="mileage">Mileage</option><option value="cycles">Cycles</option><option value="kwh">kWh</option></select>
        <input name="threshold" type="number" step="any" placeholder="Alert threshold" value="0">
        <button class="btn primary" type="submit">Add Meter</button></form>` : ""}
      <table class="data-table"><thead><tr><th>Name</th><th>Type</th><th>Last</th><th>Threshold</th><th></th></tr></thead>
      <tbody>${state.meters.map((m) => `<tr class="${state.selectedMeter === m.id ? "wo-highlight" : ""}">
        <td><button type="button" class="linkish" data-select-meter="${m.id}">${esc(m.name)}</button></td>
        <td>${esc(m.meter_type)}</td><td>${m.last_value} ${esc(m.unit || "")}</td><td>${m.threshold || "—"}</td>
        <td>${canManage ? iconDelete(` data-del-meter="${m.id}"`) : ""}</td></tr>`).join("") || `<tr><td colspan="5" class="muted">No meters yet.</td></tr>`}</tbody></table>`)}
    ${panel("Readings", meter ? `
      ${canManage ? `<form id="meterReadingForm" class="toolbar" data-meter-id="${meter.id}"><input name="value" type="number" step="any" required placeholder="New reading"><input name="notes" placeholder="Notes"><button class="btn primary" type="submit">Log Reading</button></form>` : ""}
      <div id="meterReadingsHost" class="muted">Select a meter to load history, or log a reading.</div>
      <p class="muted">Selected: <strong>${esc(meter.name)}</strong> · Asset: ${esc(assetName(meter.asset_id))}</p>
    ` : `<p class="muted">Add a meter to begin logging readings.</p>`)}
  </div>`;
}
function vendorsPanelView() {
  const canManage = state.user.role === "Admin" || state.user.permissions.manage_work_orders;
  return `<div class="toolbar">${importQuickBtn()}</div>
  ${panel(t("nav.vendors", "Vendors & Contractors"), `
    ${canManage ? `<form id="vendorForm" class="stack toolbar-grid">
      <input name="name" placeholder="Vendor name" required>
      <input name="contact_name" placeholder="Contact">
      <input name="phone" placeholder="Phone">
      <input name="email" placeholder="Email">
      <input name="specialties" placeholder="Specialties">
      <button class="btn primary" type="submit">Add Vendor</button></form>` : ""}
    <table class="data-table"><thead><tr><th>Name</th><th>Contact</th><th>Phone</th><th>Email</th><th>Specialties</th><th></th></tr></thead>
    <tbody>${state.vendors.map((v) => `<tr>
      <td><strong>${esc(v.name)}</strong></td><td>${esc(v.contact_name || "—")}</td><td>${esc(v.phone || "—")}</td><td>${esc(v.email || "—")}</td><td>${esc(v.specialties || "—")}</td>
      <td>${canManage ? `<button class="btn small" data-del-vendor="${v.id}">${esc(t("actions.delete", "Delete"))}</button>` : ""}</td>
    </tr>`).join("") || `<tr><td colspan="6" class="muted">No vendors yet.</td></tr>`}</tbody></table>`)}`;
}
function categoriesPanelView() {
  const canManage = state.user.permissions.manage_work_orders || state.user.role === "Admin";
  return `${panel(t("nav.categories", "Categories"), `
    ${canManage ? `<form id="categoryForm" class="toolbar"><input name="name" placeholder="Category name" required>
      <select name="kind"><option value="both">Both</option><option value="asset">Asset</option><option value="work_order">Work Order</option></select>
      <input name="color" type="color" value="#6366f1"><button class="btn primary" type="submit">Add Category</button></form>` : ""}
    <table class="data-table"><thead><tr><th>Name</th><th>Kind</th><th>Color</th><th></th></tr></thead>
    <tbody>${(state.categories || []).map((c) => `<tr>
      <td><span class="cat-tag" style="--cat:${esc(c.color)}">${esc(c.name)}</span></td>
      <td>${esc(c.kind)}</td><td><span class="swatch" style="background:${esc(c.color)}"></span> ${esc(c.color)}</td>
      <td>${canManage ? `<button class="btn small" data-del-category="${c.id}">${esc(t("actions.delete", "Delete"))}</button>` : ""}</td>
    </tr>`).join("") || `<tr><td colspan="4" class="muted">No categories yet.</td></tr>`}</tbody></table>`)}`;
}
function filesPanelView() {
  const canManage = state.user.permissions.manage_work_orders || state.user.role === "Admin";
  return `${panel(t("nav.files", "Files"), `
    <div class="toolbar">${importQuickBtn()}<button class="btn" type="button" id="openImportsBtn">${esc(t("sidebar.imports", "Open Imports"))}</button></div>
    ${canManage ? `<form id="fileUploadForm" class="toolbar"><input type="file" name="file" required><input name="title" placeholder="Title"><select name="kind"><option value="document">Document</option><option value="manual">Manual</option><option value="photo">Photo</option><option value="other">Other</option></select><button class="btn primary" type="submit">Upload</button></form>` : ""}
    <table class="data-table"><thead><tr><th>Title</th><th>Kind</th><th>Size</th><th>Uploaded</th><th></th></tr></thead>
    <tbody>${(state.files || []).map((f) => `<tr>
      <td><a href="${esc(f.url)}" target="_blank" rel="noopener">${esc(f.title || f.original_name)}</a></td>
      <td>${esc(f.kind)}</td><td>${Math.round((f.size_bytes || 0) / 1024)} KB</td><td>${esc(f.uploaded_by || "—")}</td>
      <td>${canManage ? `<button class="btn small" data-del-file="${f.id}">${esc(t("actions.delete", "Delete"))}</button>` : ""}</td>
    </tr>`).join("") || `<tr><td colspan="5" class="muted">No files yet.</td></tr>`}</tbody></table>`)}
  ${panel(t("sections.site_photos", "Site Photos"), photoIntake())}`;
}
function workView() { return workOrdersPanelView(); }
function fieldEditor(entity) {
  const defs = state.fields.filter((f) => f.entity === entity);
  const can = state.user.permissions.edit_custom_fields;
  return `<div class="stack">${table(["Label","Key","Category","Hidden",""], defs.map((f) => [
    can ? `<input data-rename="${f.id}" value="${esc(f.label)}">` : esc(f.label), esc(f.field_key), esc(f.category || "all"), f.hidden ? "Yes" : "No",
    can ? `<button class="btn small" data-hide="${f.id}">${f.hidden ? "Show" : "Hide"}</button> <button class="btn small" data-up="${f.id}">Up</button>` : ""])) }
    ${can ? `<form class="toolbar" data-add-field="${entity}"><input name="label" placeholder="New field label" required><button class="btn" type="submit">Add Field</button></form>` : ""}</div>`;
}
function shieldIconSvg() {
  return '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><circle cx="12" cy="11" r="2"/><path d="M12 13v3"/></svg>';
}
function keyResetIconSvg() {
  return '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="7.5" cy="15.5" r="4.5"/><path d="m21 2-9.6 9.6"/><path d="m15.5 7.5 3 3L22 7l-3-3"/></svg>';
}
function teamView() {
  const canViewUsers = canMod("users_permissions", "view");
  const canAddUsers = canMod("users_permissions", "add");
  const canEditUsers = canMod("users_permissions", "edit");
  const canIntegrations = canFeat("manage_integrations");
  const isAdmin = state.user.role === "Admin";
  const securityPanel = panel("Account Security & Two-Factor Authentication", `<div class="stack">
    <div class="toolbar"><button class="btn primary" type="button" data-open-change-password>Change Password</button></div>
    ${totpPanel()}
  </div>`);
  if (!canViewUsers && !canIntegrations && !isAdmin) return securityPanel;
  const memberRows = (state.users || []).map((u) => {
    const presetLabel = (u.permissions && u.permissions.preset) ? u.permissions.preset : u.role;
    const badges = [
      u.login_enabled === false ? '<span class="status-badge danger">Login Disabled</span>' : '<span class="status-badge ok">Active</span>',
      u.must_change_password ? '<span class="status-badge warn">Must Set PW</span>' : ""
    ].join("");
    const actions = canEditUsers ? `<span class="member-actions">
      <button class="icon-btn" type="button" data-open-perms="${u.id}" title="Edit Permissions" aria-label="Edit Permissions">${shieldIconSvg()}</button>
      <button class="icon-btn" type="button" data-reset-pw="${u.id}" title="Reset Password" aria-label="Reset Password">${keyResetIconSvg()}</button>
    </span>` : '<span class="muted">View only</span>';
    return [
      `<div class="worker-cell">${avatarHtml(u)}<div><strong>${esc(u.username)}</strong>${badges}</div></div>`,
      pill(presetLabel),
      `<input type="email" data-user-teams="${u.id}" value="${esc(u.teams_email || "")}" placeholder="tech@org.com" ${canEditUsers ? "" : "disabled"}>`,
      `<input type="text" data-user-slack="${u.id}" value="${esc(u.slack_handle || "")}" placeholder="@handle" ${canEditUsers ? "" : "disabled"}>`,
      `${actions}${canEditUsers ? `<button class="btn small" type="button" data-avatar-user="${u.id}">Avatar</button>` : ""}`
    ];
  });
  return `${canAddUsers || canImportCenter() ? `<div class="toolbar">${importQuickBtn()}${canAddUsers ? '<button class="btn primary" id="addMember">+ Add Member</button>' : ""}</div>` : ""}
    ${canViewUsers ? panel("Users & Permissions Matrix", table(["Member","Role Preset","Teams Email / Account","Slack Handle","Permissions / Password"], memberRows)) : ""}
    ${canIntegrations || canImportCenter() ? panel(t("sections.directory_sync", "Master Directory / HR Sync"), directorySyncPanel()) : ""}
    ${canIntegrations ? `<div id="teamMessagingPanel">${panel("Team Messaging · Work Order Push (Microsoft Teams, Slack, Notion)", teamMessagingPanel())}</div>` : ""}
    ${securityPanel}
    ${isAdmin ? panel("Read-Only API Tokens", `<form id="tokenForm" class="toolbar"><input name="name" placeholder="Token name"><button class="btn" type="submit">Create Read-Only Token</button></form><div id="tokenOnce"></div>
      ${table(["Name","Prefix","Created"], state.tokens.map((t) => [esc(t.name), esc(t.token_prefix), esc(t.created_at)]))}`) : ""}
    ${isAdmin ? panel("Append-Only Audit Log", table(["When","Actor","Action","Entity","Details"], state.audit.map((e) => [esc(e.created_at), esc(e.actor_name), esc(e.action), esc(e.entity_type + " " + (e.entity_id || "")), esc(e.details)]))) : ""}`;
}
function totpPanel() {
  return `<div class="stack"><div>Status: ${state.user.totp_enabled ? pill("Enabled") : pill("Off")}</div>
    <button class="btn" id="totpSetupBtn">Start TOTP Enrollment</button>
    ${state.totpSetup ? `<p>Secret: <code>${esc(state.totpSetup.secret)}</code></p><p class="muted">${esc(state.totpSetup.otpauth_url)}</p>
      <form id="totpConfirm" class="toolbar"><input name="code" placeholder="123456"><button class="btn primary">Confirm Code</button></form>` : ""}
    ${state.user.totp_enabled ? `<button class="btn danger" id="totpOff">Disable 2FA</button>` : ""}</div>`;
}
function chartHint() {
  return state.prefs.chartRange === "1D" ? "hover for the exact hour" : "hover for the exact day";
}
function printTemplatesPanel() {
  const pack = state.printPack || {};
  const admin = state.user.role === "Admin";
  const sampleWO = (state.workOrders || [])[0];
  return `<div class="stack">
    <p class="muted">Baseline (Free) is active unless a branded pack is imported. Previews open a US Letter sheet. Use the Print button on that sheet.</p>
    <div class="toolbar">
      <button class="btn" id="previewWO" type="button" ${sampleWO ? "" : "disabled"}>Preview Work Order</button>
      <button class="btn" id="previewKPI" type="button">Preview KPI Summary</button>
      <button class="btn" id="exportPrintPack" type="button">Export Current Pack (.json)</button>
      <button class="btn" id="schemaPrintPack" type="button">Download Sample Pack Schema</button>
    </div>
    ${admin ? `<form id="printPackForm" class="stack">
      <label>Company Name <input name="companyName" value="${esc(pack.companyName || state.org || "")}"></label>
      <label>Address <input name="address" value="${esc(pack.address || "")}"></label>
      <label>Contact <input name="contactLine" value="${esc(pack.contactLine || "")}"></label>
      <label>Footer <input name="footerText" value="${esc(pack.footerText || "")}"></label>
      <div class="muted">Active pack: ${esc(pack.name || "Baseline (Free)")} · ${esc(pack.tier || "baseline")} · ${esc(pack.borderStyle || "clean")}</div>
      <button class="btn primary" type="submit">Save Letterhead</button>
    </form>
    <label>Import Template Pack (.json) <input id="importPrintPack" type="file" accept="application/json,.json"></label>` : ""}
  </div>`;
}
function exportsView() {
  const canExport = state.user.permissions.export_reports;
  return `${panel("Storage & Imports Folder", storagePanel())}
    ${panel("CSV Export", canExport ? `<div class="toolbar"><a class="btn" href="/api/export/assets.csv">Assets CSV</a><a class="btn" href="/api/export/work-orders.csv">Work Orders CSV</a><a class="btn" href="/api/export/parts.csv">Parts CSV</a></div>` : `<p class="muted">Export permission required.</p>`)}
    ${panel("JSON / YAML Templates", `<div class="toolbar">${canExport ? `<label class="check-inline"><input type="checkbox" id="includeWO" ${state.includeWorkOrders ? "checked" : ""}> Include Work Orders</label><button class="btn" id="exportJSON" type="button">Export JSON</button><button class="btn" id="exportYAML" type="button">Export YAML</button>` : ""}<button class="btn" id="exportStarter" type="button">Download Starter Template</button></div>
      ${state.user.role === "Admin" ? `<form id="importForm" class="stack"><label>Import JSON or YAML <textarea name="pack" rows="6"></textarea></label><button class="btn primary" type="submit">Import Template</button></form>` : ""}`)}
    ${canFeat("manage_settings_backups") ? panel("Encrypted Backup", `<div class="stack">
      <label>Passphrase <input id="backupPass" type="password" minlength="8" placeholder="At least 8 characters" value="${esc(state.backupPass || "")}"></label>
      <div class="toolbar"><button class="btn primary" id="exportBackup">Export Encrypted Backup (.cmms.enc)</button></div>
      <label>Restore Encrypted Backup <input id="restoreBackup" type="file" accept=".enc,.cmms.enc,application/octet-stream"></label>
      <button class="btn" id="restoreBackupBtn">Restore Encrypted Backup</button>
    </div>`) : ""}
    ${panel("Print Templates", printTemplatesPanel())}
    ${panel("Layout And Theme JSON", `<div class="toolbar"><button class="btn" id="exportLayout">Export Layout JSON</button><button class="btn" id="exportTheme">Export Theme JSON</button></div>
      <form id="importLayout" class="stack"><textarea name="layout" rows="5">${esc(JSON.stringify(layoutPayload(), null, 2))}</textarea><button class="btn" type="submit">Import Layout JSON</button></form>
      <form id="importTheme" class="stack"><textarea name="theme" rows="5" placeholder="Paste theme JSON"></textarea><button class="btn" type="submit">Import Theme JSON</button></form>`)}`;
}

function hubView() {
  const tabs = [["general","General / Workspace"],["layout","Layout & Free-Range Grid"],["themes","Themes & Glass"],["bars","Bars & Sizing"],["onboarding","Onboarding / Tutorial"],["io","Import / Export"]];
  const underTour = state.prefs.tutorialStep && !state.prefs.tutorialDone ? " hub-under-tour" : "";
  return `<div class="hub-back${underTour}" id="hubBack"><div class="hub">
    <nav>${tabs.map(([id,label]) => `<button class="btn ${state.hubTab===id?"active":""}" data-hub="${id}">${label}</button>`).join("")}</nav>
    <div class="pane">${hubPane()}</div>
  </div></div>`;
}
function hubPane() {
  if (state.hubTab === "layout") {
    return `<div class="stack"><h2>Layout & Free-Range Grid</h2>
      ${Object.keys(PANEL_LABELS).map((k) => `<label class="checkgrid"><span><input type="checkbox" data-panel="${k}" ${panelOn(k)?"checked":""}> ${PANEL_LABELS[k]}</span></label>`).join("")}
      <label><input type="checkbox" id="unlockGrid" ${state.prefs.unlockGrid?"checked":""}> Unlock Modules</label>
      <label><input type="checkbox" id="snapGrid" ${state.prefs.snapGrid?"checked":""}> Snap To Grid</label>
      <button class="btn" id="resetGrid">Reset Grid</button>
      <button class="btn" id="closeHub">Close</button></div>`;
  }
  if (state.hubTab === "themes") {
    const curFont = (window.CMMSFonts && window.CMMSFonts.currentName) || t("settings.font_default", "Default System Font");
    return `<div class="stack"><h2>${esc(t("settings.themes", "Themes & Glass"))}</h2>
      <label>${esc(t("top.theme", "Theme"))} <select id="hubTheme"><option value="bright">${esc(t("top.theme_bright", "High-Contrast Bright"))}</option><option value="shop">${esc(t("top.theme_shop", "Shop Floor"))}</option><option value="broadcast">${esc(t("top.theme_dark", "Broadcast Dark"))}</option><option value="glass">${esc(t("top.theme_glass", "Glass"))}</option></select></label>
      <label>Accent Color <input type="color" id="accentPick" value="${state.prefs.accent || "#0f8a5f"}"></label>
      <div class="settings-box">
        <strong>${esc(t("settings.custom_font", "Custom Font (.woff2, .ttf, .otf)"))}</strong>
        <div class="muted">${esc(t("settings.custom_font_hint", "Import a shop-floor, branded, or international font file."))}</div>
        <div id="customFontStatus">Active: <strong>${esc(curFont)}</strong></div>
        <input type="file" id="customFontFile" accept=".woff2,.ttf,.otf">
        <div><button type="button" class="btn small" id="resetCustomFont">${esc(t("settings.reset_font", "Reset to Default Font"))}</button></div>
      </div>
      <div class="settings-box">
        <strong>${esc(t("top.language", "Language"))} &amp; ${esc(t("settings.lang_pack", "Import Language Pack (.json)"))}</strong>
        <div class="muted">${esc(t("settings.lang_pack_hint", "Drop in a custom BCP 47 JSON translation file."))}</div>
        <select id="hubLangSelect">${window.CMMSI18n ? window.CMMSI18n.optionsHtml() : ""}</select>
        <input type="file" id="customLocaleFile" accept=".json,application/json">
      </div>
      <div class="toolbar"><button class="btn primary" type="button" data-open-change-password>Change Password</button><button class="btn" id="closeHub">${esc(t("actions.close", "Close"))}</button></div></div>`;
  }
  if (state.hubTab === "bars") {
    return `<div class="stack"><h2>Bars & Sizing</h2>
      <label>Bar Height <input type="range" id="barH" min="44" max="80" value="${state.prefs.barH}"></label>
      <label>Panel Width <input type="range" id="panelW" min="240" max="720" step="12" value="${state.prefs.panelW || 360}"></label>
      <label>Font Scale <input type="range" id="fontScale" min="0.9" max="1.3" step="0.02" value="${state.prefs.fontScale}"></label>
      <label>Accent Color <input type="color" id="accentPick" value="${state.prefs.accent || "#0f8a5f"}"></label>
      <label>Bar Color <input type="color" id="barColor" value="${state.prefs.barColor || "#fff7ec"}"></label>
      <label>Panel Color <input type="color" id="panelColor" value="${state.prefs.panelColor || "#fffaf3"}"></label>
      <button class="btn" id="closeHub">Close</button></div>`;
  }
  if (state.hubTab === "onboarding") {
    return `<div class="stack"><h2>${esc(t("settings.onboarding", "Onboarding / Tutorial"))}</h2>
      <button class="btn primary" id="openWelcomeWizard">${esc(t("settings.rerun_welcome", "Open Welcome Wizard"))}</button>
      <button class="btn" id="resetHelpWizards">${esc(t("settings.reset_help_btn", "Reset / Re-enable Help Wizards"))}</button>
      <button class="btn" id="rerunWizard">Re-Run Role Preset Wizard</button>
      <button class="btn" id="startTour">Start Guided Mode</button>
      <button class="btn" id="skipTour">Skip / Unlock All</button>
      <button class="btn" id="closeHub">${esc(t("actions.close", "Close"))}</button></div>`;
  }
  if (state.hubTab === "io") {
    return `<div class="stack"><h2>Import / Export</h2>
      <button class="btn" id="exportLayout">Export Layout JSON</button>
      <button class="btn" id="exportTheme">Export Theme JSON</button>
      <label>Import Layout JSON <textarea id="layoutPaste" rows="4"></textarea></label>
      <button class="btn" id="importLayoutBtn">Import Layout JSON</button>
      <label>Import Theme JSON <textarea id="themePaste" rows="5"></textarea></label>
      <button class="btn" id="importThemeBtn">Import Theme JSON</button>
      ${state.user.role === "Admin" ? `<label>Backup Passphrase <input id="hubBackupPass" type="password" value="${esc(state.backupPass || "")}"></label>
      <button class="btn" id="exportBackup">Export Encrypted Backup (.cmms.enc)</button>
      <label>Restore File <input id="restoreBackup" type="file"></label>
      <button class="btn" id="restoreBackupBtn">Restore Encrypted Backup</button>` : ""}
      <button class="btn" id="closeHub">Close</button></div>`;
  }
  return `<div class="stack"><h2>General / Workspace</h2>
    <p>Current preset: <strong>${esc((ROLE_PRESETS[state.prefs.rolePreset] || {}).name || "Custom")}</strong></p>
    ${state.user.role === "Admin" ? `<label>Facility Name <input id="facilityName" value="${esc(state.org)}"></label>
      <button class="btn" id="saveFacility">Save Facility Name</button>
      <button class="btn danger" id="clearSample">Clear All Sample / Start Blank</button>` : ""}
    <button class="btn primary" id="rerunWizard">Open Role Preset Wizard</button>
    <button class="btn" id="closeHub">Close</button></div>`;
}
function wizardView() {
  return `<div class="wizard-back"><div class="wizard stack">
    <h2>First-Run Role Preset</h2>
    ${state.wizardStep === 1 ? `<p>Pick the cockpit that matches how you work. You can change every panel later.</p>
      <div class="preset-grid">${Object.entries(ROLE_PRESETS).map(([id, p]) => `<button class="preset-card ${state.wizardPick===id?"active":""}" data-preset="${id}"><strong>${esc(p.name)}</strong><div class="muted">${esc(p.blurb)}</div></button>`).join("")}</div>
      <button class="btn primary" id="wizardNext">Continue</button>` :
      `<p>Preset <strong>${esc(ROLE_PRESETS[state.wizardPick].name)}</strong> configures ${esc(presetSummary(ROLE_PRESETS[state.wizardPick]))}.</p>
      <label>Facility Name <input id="wizardFacility" value="${esc(state.wizardFacility || state.org)}"></label>
      <label><input type="radio" name="wizardStart" value="empty" ${state.wizardStart === "empty" ? "checked" : ""}> Start Empty (My Own Facility)</label>
      <label><input type="radio" name="wizardStart" value="demo" ${state.wizardStart !== "empty" ? "checked" : ""}> Keep Existing Data</label>
      <p class="muted">Start Empty wipes buildings, rooms, assets, PMs, and work orders. Keep Existing Data leaves the current facility in place.</p>
      <button class="btn primary" id="wizardFinish">Apply Preset</button>
      <button class="btn" id="wizardBack">Back</button>`}
  </div></div>`;
}
function tutorialView() {
  if (state.prefs.tutorialDone || state.wizardOpen || !state.user) return "";
  if (!state.prefs.tutorialStep) return "";
  const steps = [
    "Tour The Map: open Assets & Map and click a campus building.",
    "Log A Work Order: create one from a pin or the work-order form.",
    "Check A PM Schedule: open PMs & Work Orders and review an inspect-first PM.",
    "Customize Your HUD: press Esc or Menu, then toggle a panel.",
  ];
  const i = state.prefs.tutorialStep - 1;
  const done = tourMilestoneDone(state.prefs.tutorialStep);
  const front = state.hubOpen ? " tour-card-front" : "";
  const nextLabel = state.prefs.tutorialStep >= 4 ? "Finish" : "Next Milestone";
  return `<div class="tour-card${front}"><strong>Guided Mode · ${state.prefs.tutorialStep} / 4</strong><p>${steps[i]}</p>
    <p class="muted">${done ? "Milestone complete." : "Waiting for this milestone."}</p>
    <div class="toolbar"><button class="btn primary" id="tourNext">${nextLabel}</button><button class="btn" id="skipTour">Skip / Unlock All</button></div></div>`;
}

function bindLogin() {
  const ls = document.getElementById("langSelect");
  if (ls && window.CMMSI18n) {
    ls.value = window.CMMSI18n.code;
    ls.onchange = () => window.CMMSI18n.setLanguage(ls.value);
  }
  document.getElementById("loginForm").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    try {
      const res = await api("/api/auth/login", { method: "POST", body: JSON.stringify({ username: fd.get("username"), password: fd.get("password") }) });
      if (res.need_totp) { state.needTotp = true; render(); return; }
      await boot();
    } catch (err) {
      const box = document.getElementById("loginErr"); box.textContent = err.message; box.classList.remove("hidden");
    }
  };
}
function bindTotp() {
  document.getElementById("totpForm").onsubmit = async (e) => {
    e.preventDefault();
    try {
      await api("/api/auth/totp", { method: "POST", body: JSON.stringify({ code: new FormData(e.target).get("code") }) });
      state.needTotp = false; await boot();
    } catch (err) {
      const box = document.getElementById("loginErr"); box.textContent = err.message; box.classList.remove("hidden");
    }
  };
}

function bindShell() {
  const ls = document.getElementById("langSelect");
  if (ls && window.CMMSI18n) {
    ls.value = window.CMMSI18n.code;
    ls.onchange = () => window.CMMSI18n.setLanguage(ls.value);
  }
  document.querySelectorAll(".nav-item[data-view], .nav button[data-view]").forEach((b) => b.onclick = () => {
    state.view = b.dataset.view;
    state.flash = "";
    state.error = "";
    state.sidebarOpen = false;
    state.accountMenuOpen = false;
    render();
    if (window.CMMSWizards) {
      if (state.view === "assets" || state.view === "locations") window.CMMSWizards.maybeShowContext("floorplan");
      if (state.view === "work" || state.view === "pm") window.CMMSWizards.maybeShowContext("pms");
    }
  });
  const sidebarToggle = document.getElementById("sidebarToggle");
  if (sidebarToggle) sidebarToggle.onclick = () => { state.sidebarOpen = !state.sidebarOpen; render(); };
  const backdrop = document.getElementById("sidebarBackdrop");
  if (backdrop) backdrop.onclick = () => { state.sidebarOpen = false; render(); };
  const accountBtn = document.getElementById("accountMenuBtn");
  if (accountBtn) accountBtn.onclick = () => { state.accountMenuOpen = !state.accountMenuOpen; render(); };
  const helpBtn = document.getElementById("helpWizardBtn");
  if (helpBtn) helpBtn.onclick = () => { if (window.CMMSWizards) window.CMMSWizards.openWelcome(true); };
  const quickCal = document.getElementById("quickCalBtn");
  if (quickCal) quickCal.onclick = () => { state.view = "work"; state.woViewMode = "calendar"; persistWOUI(); render(); };
  const logoutBtn = document.getElementById("logoutBtn");
  if (logoutBtn) logoutBtn.onclick = async () => { await api("/api/auth/logout", { method: "POST", body: "{}" }); state.user = null; await loadLoginHint(); render(); };
  const menuBtn = document.getElementById("menuBtn");
  if (menuBtn) menuBtn.onclick = () => { state.hubOpen = true; state.hudMenuOpen = false; if (state.prefs.tutorialStep === 4) state.tourProgress.hud = true; render(); };
  const hudMenuBtn = document.getElementById("hudMenuBtn");
  if (hudMenuBtn) hudMenuBtn.onclick = () => { state.hudMenuOpen = !state.hudMenuOpen; render(); };
  const themeSel = document.getElementById("themeSel");
  if (themeSel) themeSel.onchange = async (e) => { await setTheme(e.target.value); };
  const newWO = document.getElementById("newWOHeaderBtn");
  if (newWO) newWO.onclick = () => { state.view = "work"; state.woViewMode = "list"; render(); setTimeout(() => { const f = document.getElementById("woForm"); if (f) { f.scrollIntoView({ behavior: "smooth" }); f.querySelector("input[name=title]")?.focus(); } }, 30); };
  document.querySelectorAll("[data-wo-mode]").forEach((b) => b.onclick = () => { state.woViewMode = b.dataset.woMode; persistWOUI(); render(); });
  const woSearch = document.getElementById("woSearch");
  if (woSearch) woSearch.oninput = () => {
    state.woSearch = woSearch.value;
    state.woPage = 1;
    const pos = woSearch.selectionStart;
    render();
    const again = document.getElementById("woSearch");
    if (again) { again.focus(); try { again.setSelectionRange(pos, pos); } catch {} }
  };
  document.querySelectorAll("[data-status-filter]").forEach((b) => b.onclick = () => {
    const v = b.dataset.statusFilter;
    const set = new Set(state.woStatusFilter || []);
    if (set.has(v)) set.delete(v); else set.add(v);
    state.woStatusFilter = [...set]; state.woPage = 1; render();
  });
  document.querySelectorAll("[data-prio-filter]").forEach((b) => b.onclick = () => {
    const v = b.dataset.prioFilter;
    const set = new Set(state.woPriorityFilter || []);
    if (set.has(v)) set.delete(v); else set.add(v);
    state.woPriorityFilter = [...set]; state.woPage = 1; render();
  });
  const clearF = document.getElementById("clearWOFilters");
  if (clearF) clearF.onclick = () => { state.woStatusFilter = []; state.woPriorityFilter = []; state.woSearch = ""; state.woFilter = "all"; state.woPage = 1; render(); };
  document.querySelectorAll("[data-sort]").forEach((th) => th.onclick = () => {
    const key = th.dataset.sort;
    if (state.woSort.key === key) state.woSort = { key, dir: state.woSort.dir === "asc" ? "desc" : "asc" };
    else state.woSort = { key, dir: key === "id" ? "desc" : "asc" };
    render();
  });
  const pageSize = document.getElementById("woPageSize");
  if (pageSize) pageSize.onchange = () => { state.woPageSize = Number(pageSize.value) || 25; state.woPage = 1; persistWOUI(); render(); };
  const woPrev = document.getElementById("woPrev");
  if (woPrev) woPrev.onclick = () => { state.woPage = Math.max(1, state.woPage - 1); render(); };
  const woNext = document.getElementById("woNext");
  if (woNext) woNext.onclick = () => { state.woPage += 1; render(); };
  const calPrev = document.getElementById("calPrev");
  if (calPrev) calPrev.onclick = () => { const d = new Date(state.calMonth); d.setMonth(d.getMonth() - 1); state.calMonth = d; render(); };
  const calNext = document.getElementById("calNext");
  if (calNext) calNext.onclick = () => { const d = new Date(state.calMonth); d.setMonth(d.getMonth() + 1); state.calMonth = d; render(); };
  const calToday = document.getElementById("calToday");
  if (calToday) calToday.onclick = () => { state.calMonth = new Date(); render(); };
  document.querySelectorAll("[data-open-wo]").forEach((b) => b.onclick = () => { state.highlightWOId = Number(b.dataset.openWo); state.woViewMode = "list"; ensureDeepLinkPage(); render(); });
  document.querySelectorAll("[data-approve-req]").forEach((b) => b.onclick = () => approveRequest(Number(b.dataset.approveReq)));
  document.querySelectorAll("[data-decline-req]").forEach((b) => b.onclick = () => declineRequest(Number(b.dataset.declineReq)));
  document.querySelectorAll("[data-del-vendor]").forEach((b) => b.onclick = () => deleteVendor(Number(b.dataset.delVendor)));
  document.querySelectorAll("[data-del-category]").forEach((b) => b.onclick = () => deleteCategory(Number(b.dataset.delCategory)));
  document.querySelectorAll("[data-del-file]").forEach((b) => b.onclick = () => deleteFile(Number(b.dataset.delFile)));
  document.querySelectorAll("[data-del-meter]").forEach((b) => b.onclick = () => deleteMeter(Number(b.dataset.delMeter)));
  document.querySelectorAll("[data-del-part]").forEach((b) => b.onclick = () => deletePart(Number(b.dataset.delPart)));
  document.querySelectorAll("[data-select-meter]").forEach((b) => b.onclick = () => { state.selectedMeter = Number(b.dataset.selectMeter); render(); loadMeterReadings(state.selectedMeter); });
  document.querySelectorAll("[data-avatar-user]").forEach((b) => b.onclick = () => openAvatarModal(Number(b.dataset.avatarUser)));
  const requestForm = document.getElementById("requestForm"); if (requestForm) requestForm.onsubmit = submitRequest;
  const vendorForm = document.getElementById("vendorForm"); if (vendorForm) vendorForm.onsubmit = createVendor;
  const categoryForm = document.getElementById("categoryForm"); if (categoryForm) categoryForm.onsubmit = createCategory;
  const meterForm = document.getElementById("meterForm"); if (meterForm) meterForm.onsubmit = createMeter;
  const meterReadingForm = document.getElementById("meterReadingForm"); if (meterReadingForm) meterReadingForm.onsubmit = createMeterReading;
  const partForm = document.getElementById("partForm"); if (partForm) partForm.onsubmit = createPart;
  const fileUploadForm = document.getElementById("fileUploadForm"); if (fileUploadForm) fileUploadForm.onsubmit = uploadFile;
  if (state.selectedMeter) loadMeterReadings(state.selectedMeter);
  document.querySelectorAll("[data-asset]").forEach((b) => b.onclick = () => { state.selectedAsset = Number(b.dataset.asset); advanceMapTour(); render(); });
  document.querySelectorAll("[data-filter]").forEach((b) => b.onclick = () => { state.woFilter = b.dataset.filter; render(); });
  document.querySelectorAll("[data-advance]").forEach((b) => b.onclick = () => advanceWO(Number(b.dataset.advance)));
  document.querySelectorAll("[data-print-wo]").forEach((b) => b.onclick = () => openPrint("/api/print/work-orders/" + b.dataset.printWo));
  const printKPI = document.getElementById("printKPI");
  if (printKPI) printKPI.onclick = () => openPrint("/api/print/kpis?range=" + encodeURIComponent(state.prefs.chartRange || "1M"));
  const shareKPIBtn = document.getElementById("shareKPIBtn");
  if (shareKPIBtn) shareKPIBtn.onclick = (e) => { e.stopPropagation(); state.kpiShareOpen = !state.kpiShareOpen; render(); };
  document.querySelectorAll("[data-kpi-share]").forEach((b) => b.onclick = () => handleKPIShare(b.dataset.kpiShare));
  document.querySelectorAll("#openImportsBtn, [data-open-imports]").forEach((b) => b.onclick = openImportsFolder);
  const openImportCenterBtn = document.getElementById("openImportCenterBtn");
  if (openImportCenterBtn) openImportCenterBtn.onclick = () => { state.view = "import"; state.sidebarOpen = false; render(); };
  document.querySelectorAll("[data-view-jump]").forEach((b) => b.onclick = () => { state.view = b.dataset.viewJump; state.flash = ""; render(); });
  bindImportCenter();
  bindDirectorySync();
  bindIndustrialDiscovery();
  document.querySelectorAll("[data-user-teams]").forEach((inp) => inp.onchange = () => saveUserHandle(Number(inp.dataset.userTeams), "teams_email", inp.value));
  document.querySelectorAll("[data-user-slack]").forEach((inp) => inp.onchange = () => saveUserHandle(Number(inp.dataset.userSlack), "slack_handle", inp.value));
  const msgForm = document.getElementById("teamMessagingForm");
  if (msgForm) msgForm.onsubmit = saveMessagingSettings;
  const testMsgBtn = document.getElementById("testMessagingBtn");
  if (testMsgBtn) testMsgBtn.onclick = () => testMessaging("");
  const unifiForm = document.getElementById("unifiConfigForm");
  if (unifiForm) unifiForm.onsubmit = saveUniFiSettings;
  const unifiScanBtn = document.getElementById("unifiScanBtn");
  if (unifiScanBtn) unifiScanBtn.onclick = scanUniFiController;
  const unifiDemoBtn = document.getElementById("unifiDemoScanBtn");
  if (unifiDemoBtn) unifiDemoBtn.onclick = demoScanUniFi;
  const unifiImportBtn = document.getElementById("unifiImportBtn");
  if (unifiImportBtn) unifiImportBtn.onclick = importUniFiDevices;
  const unifiHealthBtn = document.getElementById("unifiHealthBtn");
  if (unifiHealthBtn) unifiHealthBtn.onclick = () => runUniFiHealthCheck(false);
  const unifiTestOfflineBtn = document.getElementById("unifiTestOfflineBtn");
  if (unifiTestOfflineBtn) unifiTestOfflineBtn.onclick = () => runUniFiHealthCheck(true);
  document.querySelectorAll("[data-approve]").forEach((b) => b.onclick = () => approvePM(Number(b.dataset.approve)));
  document.querySelectorAll("[data-inspect]").forEach((b) => b.onclick = () => inspectPM(Number(b.dataset.inspect)));
  document.querySelectorAll("[data-range]").forEach((b) => b.onclick = () => { state.prefs.chartRange = b.dataset.range; savePrefs(); if (state.chart) state.chart.setRange(b.dataset.range); if (state.burnChartObj) state.burnChartObj.setRange(b.dataset.range); render(); });
  const woForm = document.getElementById("woForm");
  if (woForm) {
    woForm.onsubmit = createWO;
    woForm.addEventListener("focusin", () => { if (window.CMMSWizards) window.CMMSWizards.maybeShowContext("create_wo"); }, { once: true });
  }
  const pmForm = document.getElementById("pmForm"); if (pmForm) pmForm.onsubmit = createPM;
  bindCRUD();
  document.querySelectorAll("[data-add-field]").forEach((f) => f.onsubmit = addField);
  document.querySelectorAll("[data-rename]").forEach((inp) => inp.onchange = () => renameField(Number(inp.dataset.rename), inp.value));
  document.querySelectorAll("[data-hide]").forEach((b) => b.onclick = () => toggleHide(Number(b.dataset.hide)));
  document.querySelectorAll("[data-up]").forEach((b) => b.onclick = () => moveField(Number(b.dataset.up)));
  const chPwBtn = document.getElementById("changePasswordBtn");
  if (chPwBtn) chPwBtn.onclick = openChangePasswordModal;
  document.querySelectorAll("[data-open-change-password]").forEach((b) => b.onclick = () => { state.hubOpen = false; openChangePasswordModal(); });
  const addMember = document.getElementById("addMember"); if (addMember) addMember.onclick = openMemberModal;
  document.querySelectorAll("[data-open-perms]").forEach((b) => b.onclick = () => openPermissionsModal(Number(b.dataset.openPerms)));
  document.querySelectorAll("[data-reset-pw]").forEach((b) => b.onclick = () => openResetPasswordModal(Number(b.dataset.resetPw)));
  document.querySelectorAll("[data-user]").forEach((box) => box.onchange = () => savePerm(box));
  const totpSetupBtn = document.getElementById("totpSetupBtn"); if (totpSetupBtn) totpSetupBtn.onclick = startTotp;
  const totpConfirm = document.getElementById("totpConfirm"); if (totpConfirm) totpConfirm.onsubmit = confirmTotp;
  const totpOff = document.getElementById("totpOff"); if (totpOff) totpOff.onclick = disableTotp;
  const tokenForm = document.getElementById("tokenForm"); if (tokenForm) tokenForm.onsubmit = createToken;
  const importForm = document.getElementById("importForm"); if (importForm) importForm.onsubmit = importPack;
  const exportLayout = document.getElementById("exportLayout"); if (exportLayout) exportLayout.onclick = () => download("cmms-layout.json", JSON.stringify(layoutPayload(), null, 2));
  const exportTheme = document.getElementById("exportTheme"); if (exportTheme) exportTheme.onclick = exportThemeJSON;
  const importLayout = document.getElementById("importLayout"); if (importLayout) importLayout.onsubmit = importLayoutJSON;
  const importTheme = document.getElementById("importTheme"); if (importTheme) importTheme.onsubmit = (e) => { e.preventDefault(); applyThemeJSON(new FormData(e.target).get("theme")); };
  bindHub(); bindWizard(); bindTour(); bindCampusUi(); bindPhotos(); bindBackup();
  const includeWO = document.getElementById("includeWO");
  if (includeWO) includeWO.onchange = () => { state.includeWorkOrders = includeWO.checked; render(); };
  const exportJSON = document.getElementById("exportJSON");
  if (exportJSON) exportJSON.onclick = () => downloadAuthed("/api/templates/export" + (state.includeWorkOrders ? "?include_work_orders=1" : ""), "cmms-template.json");
  const exportYAML = document.getElementById("exportYAML");
  if (exportYAML) exportYAML.onclick = () => downloadAuthed("/api/templates/export?format=yaml" + (state.includeWorkOrders ? "&include_work_orders=1" : ""), "cmms-template.yaml");
  const exportStarter = document.getElementById("exportStarter");
  if (exportStarter) exportStarter.onclick = () => downloadAuthed("/api/templates/starter", "starter-media-studio-shop.yaml");
  bindPrintTemplates();
}

function bindCRUD() {
  const addBuilding = document.getElementById("addBuilding"); if (addBuilding) addBuilding.onclick = () => openLocationModal("building");
  const addFirst = document.getElementById("addFirstBuilding"); if (addFirst) addFirst.onclick = () => openLocationModal("building");
  const addRoom = document.getElementById("addRoom"); if (addRoom) addRoom.onclick = () => openLocationModal("room");
  const addAsset = document.getElementById("addAsset"); if (addAsset) addAsset.onclick = () => openAssetModal();
  document.querySelectorAll("[data-edit-loc]").forEach((b) => b.onclick = () => openLocationModal("edit", Number(b.dataset.editLoc)));
  document.querySelectorAll("[data-del-loc]").forEach((b) => b.onclick = () => confirmDelete("location", Number(b.dataset.delLoc)));
  document.querySelectorAll("[data-edit-asset]").forEach((b) => b.onclick = () => openAssetModal(Number(b.dataset.editAsset)));
  document.querySelectorAll("[data-del-asset]").forEach((b) => b.onclick = () => confirmDelete("asset", Number(b.dataset.delAsset)));
  document.querySelectorAll("[data-edit-pm]").forEach((b) => b.onclick = () => openPMModal(Number(b.dataset.editPm)));
  document.querySelectorAll("[data-del-pm]").forEach((b) => b.onclick = () => confirmDelete("pm", Number(b.dataset.delPm)));
}
function locationOptions(selected) {
  return state.locations.map((l) => `<option value="${l.id}" ${Number(selected) === l.id ? "selected" : ""}>${titleCaseLabel(l.kind)} · ${esc(l.name)}</option>`).join("");
}
function buildingOptions(selected) {
  return state.locations.filter((l) => !l.parent_id).map((l) => `<option value="${l.id}" ${Number(selected) === l.id ? "selected" : ""}>${esc(l.name)}</option>`).join("");
}
function openLocationModal(mode, id) {
  const host = document.getElementById("modalHost");
  const loc = id ? state.locations.find((l) => l.id === id) : null;
  const isBuilding = mode === "building" || (loc && !loc.parent_id);
  const title = loc ? "Edit Location" : (mode === "building" ? "+ Add Building" : "+ Add Room / Floor");
  if (!loc && mode === "room" && !state.locations.some((l) => !l.parent_id)) {
    state.error = "Add a building first.";
    render();
    return;
  }
  host.innerHTML = `<div class="modal-back"><form class="modal stack" id="locForm">
    <h2>${title}</h2>
    <label>Name <input name="name" required value="${esc(loc ? loc.name : "")}"></label>
    ${isBuilding ? `<label>Roof / Building Color <input name="color" type="color" value="${esc((loc && loc.color) || "#2f6f9f")}"></label>` : `
      <label>Building <select name="parent_id" required>${buildingOptions(loc ? loc.parent_id : "")}</select></label>
      <label>Kind <select name="kind"><option value="room" ${!loc || loc.kind === "room" ? "selected" : ""}>Room</option><option value="floor" ${loc && loc.kind === "floor" ? "selected" : ""}>Floor</option><option value="area" ${loc && loc.kind === "area" ? "selected" : ""}>Area</option></select></label>`}
    <button class="btn primary" type="submit">Save</button>
    <button class="btn" type="button" id="closeModal">Cancel</button>
  </form></div>`;
  document.getElementById("closeModal").onclick = () => { host.innerHTML = ""; };
  document.getElementById("locForm").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const payload = {
      name: fd.get("name"),
      kind: isBuilding ? "building" : (fd.get("kind") || "room"),
      color: isBuilding ? fd.get("color") : "",
      parent_id: isBuilding ? null : Number(fd.get("parent_id")),
      notes: loc ? loc.notes : "",
    };
    try {
      if (loc) await api("/api/locations/" + loc.id, { method: "PUT", body: JSON.stringify(payload) });
      else await api("/api/locations", { method: "POST", body: JSON.stringify(payload) });
      host.innerHTML = "";
      state.flash = loc ? "Location updated." : "Location added.";
      await refresh(); render();
    } catch (err) { state.error = err.message; host.innerHTML = ""; render(); }
  };
}
function assetKindOptions(selected) {
  const kinds = ["oven", "cooler", "hvac", "welder", "lift", "mixer", "compressor", "equipment", "workstation", "server", "network", "camera", "ups", "other"];
  return kinds.map((k) => `<option value="${k}" ${selected === k ? "selected" : ""}>${titleCaseLabel(k)}</option>`).join("");
}
function openAssetModal(id) {
  if (!id && window.CMMSWizards) window.CMMSWizards.maybeShowContext("add_asset");
  syncViewportHeight();
  const host = document.getElementById("modalHost");
  const asset = id ? state.assets.find((a) => a.id === id) : null;
  const kind = asset ? asset.kind : "equipment";
  const preview = { kind, custom_fields: (asset && asset.custom_fields) || {} };
  host.innerHTML = `<div class="modal-back"><form class="modal stack" id="assetForm">
    <h2>${asset ? "Edit Asset" : "+ Add Asset"}</h2>
    <label>Name <input name="name" required value="${esc(asset ? asset.name : "")}"></label>
    <label>Category / Kind <select name="kind" id="assetKind">${assetKindOptions(kind)}</select></label>
    <label>Location <select name="location_id"><option value="">Unassigned</option>${locationOptions(asset ? asset.location_id : "")}</select></label>
    <label>Status <select name="status"><option value="operational" ${!asset || asset.status === "operational" ? "selected" : ""}>Operational</option><option value="watch" ${asset && asset.status === "watch" ? "selected" : ""}>Watch</option><option value="down" ${asset && (asset.status === "down" || asset.status === "failing") ? "selected" : ""}>Down</option></select></label>
    <label>Serial # <input name="serial" value="${esc(asset ? asset.serial : "")}"></label>
    <div id="assetCustomFields">${fieldsForAsset(preview).map((f) => `<label>${esc(f.label)} <input name="cf_${esc(f.field_key)}" value="${esc((preview.custom_fields || {})[f.field_key] || "")}"></label>`).join("")}</div>
    <details id="assetNetFields" ${isITAsset(preview) || (asset && (asset.mac || asset.ip || asset.license_info)) ? "open" : ""}>
      <summary>Network & Licenses</summary>
      <div class="stack">
        <label>MAC <input name="mac" value="${esc(asset ? asset.mac : "")}"></label>
        <label>IP <input name="ip" value="${esc(asset ? asset.ip : "")}"></label>
        <label>License <textarea name="license_info" rows="4" placeholder="One license per line">${esc(asset ? asset.license_info : "")}</textarea></label>
      </div>
    </details>
    <div class="modal-actions">
      <button class="btn primary" type="submit">Save</button>
      <button class="btn" type="button" id="closeModal">Cancel</button>
    </div>
  </form></div>`;
  document.getElementById("closeModal").onclick = () => { host.innerHTML = ""; };
  const kindSel = document.getElementById("assetKind");
  kindSel.onchange = () => {
    const next = { kind: kindSel.value, custom_fields: preview.custom_fields };
    document.getElementById("assetCustomFields").innerHTML = fieldsForAsset(next).map((f) => `<label>${esc(f.label)} <input name="cf_${esc(f.field_key)}" value="${esc((preview.custom_fields || {})[f.field_key] || "")}"></label>`).join("");
    const net = document.getElementById("assetNetFields");
    if (net && isITAsset(next)) net.open = true;
  };
  document.getElementById("assetForm").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const custom = { ...((asset && asset.custom_fields) || {}) };
    fieldsForAsset({ kind: fd.get("kind") }).forEach((f) => { custom[f.field_key] = fd.get("cf_" + f.field_key) || ""; });
    const loc = fd.get("location_id");
    const payload = {
      ...(asset || {}),
      name: fd.get("name"), kind: fd.get("kind"), status: fd.get("status"), serial: fd.get("serial"),
      location_id: loc ? Number(loc) : null, custom_fields: custom,
      mac: fd.get("mac") || (asset ? asset.mac : ""), ip: fd.get("ip") || (asset ? asset.ip : ""),
      license_info: fd.get("license_info") || (asset ? asset.license_info : ""),
    };
    try {
      if (asset) await api("/api/assets/" + asset.id, { method: "PUT", body: JSON.stringify(payload) });
      else {
        const created = await api("/api/assets", { method: "POST", body: JSON.stringify(payload) });
        state.selectedAsset = created.id;
      }
      host.innerHTML = "";
      state.flash = asset ? "Asset updated." : "Asset added.";
      await refresh(); render();
    } catch (err) { state.error = err.message; host.innerHTML = ""; render(); }
  };
}
function openPMModal(id) {
  const pm = state.pms.find((p) => p.id === id);
  if (!pm) return;
  const host = document.getElementById("modalHost");
  host.innerHTML = `<div class="modal-back"><form class="modal stack" id="pmEditForm">
    <h2>Edit PM Schedule</h2>
    <label>Title <input name="name" required value="${esc(pm.name)}"></label>
    <label>Asset <select name="asset_id">${state.assets.map((a) => `<option value="${a.id}" ${pm.asset_id === a.id ? "selected" : ""}>${esc(a.name)}</option>`).join("")}</select></label>
    <label>Interval In Days <input name="interval_days" type="number" min="1" value="${pm.interval_days}"></label>
    <label>Next Due <input name="next_due" type="date" value="${esc(pm.next_due || "")}"></label>
    <p class="muted">Changing the interval recalculates next due. Type a different date to keep a custom next due.</p>
    <label>Checklist Notes <textarea name="checklist" rows="3">${esc((pm.checklist || []).join("\n"))}</textarea></label>
    <label>Inspect-First <select name="inspect_first"><option value="true" ${pm.inspect_first ? "selected" : ""}>Yes</option><option value="false" ${!pm.inspect_first ? "selected" : ""}>No</option></select></label>
    <button class="btn primary" type="submit">Save</button>
    <button class="btn" type="button" id="closeModal">Cancel</button>
  </form></div>`;
  document.getElementById("closeModal").onclick = () => { host.innerHTML = ""; };
  document.getElementById("pmEditForm").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const asset = state.assets.find((a) => a.id === Number(fd.get("asset_id")));
    try {
      await api("/api/pm-schedules/" + pm.id, { method: "PUT", body: JSON.stringify({
        ...pm, name: fd.get("name"), asset_id: Number(fd.get("asset_id")), location_id: asset ? asset.location_id : pm.location_id,
        interval_days: Number(fd.get("interval_days") || 30), next_due: fd.get("next_due") || pm.next_due, inspect_first: fd.get("inspect_first") === "true",
        checklist: String(fd.get("checklist") || "").split(/\n+/).map((s) => s.trim()).filter(Boolean),
      }) });
      host.innerHTML = "";
      state.flash = "PM schedule updated.";
      await refresh(); render();
    } catch (err) { state.error = err.message; host.innerHTML = ""; render(); }
  };
}
function confirmDelete(kind, id) {
  const host = document.getElementById("modalHost");
  const labels = { location: "location and its rooms/assets", asset: "asset", pm: "PM schedule" };
  host.innerHTML = `<div class="modal-back"><div class="modal stack">
    <h2>Delete ${esc(kind)}</h2>
    <p>This removes the ${esc(labels[kind] || kind)}. Continue?</p>
    <button class="btn danger" id="confirmDel">Delete</button>
    <button class="btn" type="button" id="closeModal">Cancel</button>
  </div></div>`;
  document.getElementById("closeModal").onclick = () => { host.innerHTML = ""; };
  document.getElementById("confirmDel").onclick = async () => {
    const path = kind === "location" ? "/api/locations/" : kind === "asset" ? "/api/assets/" : "/api/pm-schedules/";
    try {
      await api(path + id, { method: "DELETE" });
      host.innerHTML = "";
      state.flash = "Deleted.";
      await refresh(); render();
    } catch (err) { state.error = err.message; host.innerHTML = ""; render(); }
  };
}
async function createPM(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  const asset = state.assets.find((a) => a.id === Number(fd.get("asset_id")));
  await api("/api/pm-schedules", { method: "POST", body: JSON.stringify({
    name: fd.get("name"), asset_id: Number(fd.get("asset_id")), location_id: asset ? asset.location_id : null,
    interval_days: Number(fd.get("interval_days") || 30), inspect_first: fd.get("inspect_first") !== "false",
    checklist: String(fd.get("checklist") || "").split(/\n+/).map((s) => s.trim()).filter(Boolean),
  }) });
  state.flash = "PM schedule created.";
  await refresh(); render();
}
async function saveFacilityName() {
  const name = document.getElementById("facilityName").value.trim();
  try {
    const res = await api("/api/workspace", { method: "PUT", body: JSON.stringify({ facility_name: name }) });
    state.org = res.org_name;
    state.flash = "Facility name saved.";
    render();
  } catch (err) { state.error = err.message; render(); }
}
function openBlankModal() {
  const host = document.getElementById("modalHost");
  host.innerHTML = `<div class="modal-back"><form class="modal stack" id="blankForm">
    <h2>Clear All Sample / Start Blank</h2>
    <p>This wipes buildings, rooms, assets, PMs, work orders, parts, vendors, and photos. Type <strong>START BLANK</strong> to confirm.</p>
    <label>Facility Name <input name="facility_name" value="${esc(state.org)}"></label>
    <label>Confirmation <input name="confirm" placeholder="START BLANK" required></label>
    <button class="btn danger" type="submit">Start Blank</button>
    <button class="btn" type="button" id="closeModal">Cancel</button>
  </form></div>`;
  document.getElementById("closeModal").onclick = () => { host.innerHTML = ""; };
  document.getElementById("blankForm").onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    try {
      await api("/api/workspace/reset", { method: "POST", body: JSON.stringify({ confirm: fd.get("confirm"), facility_name: fd.get("facility_name") }) });
      host.innerHTML = "";
      state.hubOpen = false;
      state.selectedAsset = null;
      state.campusCam = { yaw: 0.7, zoom: 1, rotate: true, building: null, floor: "Roof" };
      state.selectedCampusPin = null;
      state.flash = "Workspace is blank.";
      await refresh(); render();
    } catch (err) { state.error = err.message; host.innerHTML = ""; render(); }
  };
}
function backupPassphrase() {
  const a = document.getElementById("backupPass");
  const b = document.getElementById("hubBackupPass");
  const typed = ((a && a.value) || (b && b.value) || "").trim();
  if (typed) state.backupPass = typed;
  return (state.backupPass || "").trim();
}
function bindBackup() {
  const exportBtn = document.getElementById("exportBackup");
  if (exportBtn) exportBtn.onclick = exportEncryptedBackup;
  const restoreBtn = document.getElementById("restoreBackupBtn");
  if (restoreBtn) restoreBtn.onclick = restoreEncryptedBackup;
  ["backupPass", "hubBackupPass"].forEach((id) => {
    const el = document.getElementById(id);
    if (el) el.oninput = () => { state.backupPass = el.value; };
  });
}
async function downloadAuthed(path, filename) {
  try {
    const res = await fetch(path, { credentials: "same-origin" });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      throw new Error(data.error || "download failed");
    }
    const blob = await res.blob();
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = filename;
    a.click();
    state.error = "";
    state.flash = filename + " downloaded.";
    render();
  } catch (err) { state.flash = ""; state.error = err.message; render(); }
}
async function exportEncryptedBackup() {
  const passphrase = backupPassphrase();
  try {
    const res = await fetch("/api/backup/export", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ passphrase }) });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      throw new Error(data.error || "backup export failed");
    }
    const blob = await res.blob();
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "workspace.cmms.enc";
    a.click();
    state.error = "";
    state.flash = "Encrypted backup downloaded.";
    render();
  } catch (err) { state.flash = ""; state.error = err.message; render(); }
}
async function restoreEncryptedBackup() {
  const input = document.getElementById("restoreBackup");
  const file = input && input.files && input.files[0];
  const passphrase = backupPassphrase();
  if (!file) { state.flash = ""; state.error = "Choose a .cmms.enc backup file."; render(); return; }
  const fd = new FormData();
  fd.append("backup", file);
  fd.append("passphrase", passphrase);
  try {
    await api("/api/backup/restore", { method: "POST", body: fd, headers: {} });
    state.hubOpen = false;
    state.error = "";
    state.flash = "Encrypted backup restored.";
    await refresh(); render();
  } catch (err) { state.flash = ""; state.error = err.message; render(); }
}

function bindHub() {
  document.querySelectorAll("[data-hub]").forEach((b) => b.onclick = () => { state.hubTab = b.dataset.hub; render(); });
  const closeHub = document.getElementById("closeHub"); if (closeHub) closeHub.onclick = () => { state.hubOpen = false; render(); };
  const hubBack = document.getElementById("hubBack"); if (hubBack) hubBack.onclick = (e) => { if (e.target.id === "hubBack") { state.hubOpen = false; render(); } };
  document.querySelectorAll("[data-panel]").forEach((c) => c.onchange = async () => {
    await togglePanel(c.dataset.panel, c.checked);
  });
  const unlock = document.getElementById("unlockGrid"); if (unlock) unlock.onchange = () => { state.prefs.unlockGrid = unlock.checked; savePrefs(); render(); };
  const snap = document.getElementById("snapGrid"); if (snap) snap.onchange = () => { state.prefs.snapGrid = snap.checked; savePrefs(); };
  const reset = document.getElementById("resetGrid"); if (reset) reset.onclick = () => { state.prefs.modules = {}; savePrefs(); render(); };
  const hubTheme = document.getElementById("hubTheme"); if (hubTheme) { hubTheme.value = state.prefs.theme; hubTheme.onchange = () => setTheme(hubTheme.value); }
  const accent = document.getElementById("accentPick"); if (accent) accent.oninput = () => { state.prefs.accent = accent.value; savePrefs(); };
  const barH = document.getElementById("barH"); if (barH) barH.oninput = () => { state.prefs.barH = Number(barH.value); savePrefs(); };
  const panelW = document.getElementById("panelW"); if (panelW) panelW.oninput = () => { state.prefs.panelW = Number(panelW.value); savePrefs(); };
  const barColor = document.getElementById("barColor"); if (barColor) barColor.oninput = () => { state.prefs.barColor = barColor.value; savePrefs(); };
  const panelColor = document.getElementById("panelColor"); if (panelColor) panelColor.oninput = () => { state.prefs.panelColor = panelColor.value; savePrefs(); };
  const fontScale = document.getElementById("fontScale"); if (fontScale) fontScale.oninput = () => { state.prefs.fontScale = Number(fontScale.value); savePrefs(); };
  const rerun = document.getElementById("rerunWizard"); if (rerun) rerun.onclick = () => {
    state.hubOpen = false; state.wizardOpen = true; state.wizardStep = 1;
    state.wizardStart = (state.locations.length || state.assets.length) ? "demo" : "empty";
    render();
  };
  const startTour = document.getElementById("startTour"); if (startTour) startTour.onclick = () => { state.prefs.tutorialDone = false; state.prefs.tutorialStep = 1; savePrefs(); state.hubOpen = false; state.view = "assets"; render(); };
  document.querySelectorAll("#skipTour").forEach((b) => b.onclick = skipTour);
  const importThemeBtn = document.getElementById("importThemeBtn"); if (importThemeBtn) importThemeBtn.onclick = () => applyThemeJSON(document.getElementById("themePaste").value);
  const importLayoutBtn = document.getElementById("importLayoutBtn"); if (importLayoutBtn) importLayoutBtn.onclick = () => applyLayoutJSON(document.getElementById("layoutPaste").value);
  const saveFacility = document.getElementById("saveFacility"); if (saveFacility) saveFacility.onclick = saveFacilityName;
  const clearSample = document.getElementById("clearSample"); if (clearSample) clearSample.onclick = openBlankModal;
  const hubLang = document.getElementById("hubLangSelect");
  if (hubLang && window.CMMSI18n) {
    hubLang.value = window.CMMSI18n.code;
    hubLang.onchange = () => window.CMMSI18n.setLanguage(hubLang.value);
  }
  const localeFile = document.getElementById("customLocaleFile");
  if (localeFile && window.CMMSI18n) {
    localeFile.onchange = async () => {
      const f = localeFile.files && localeFile.files[0];
      if (!f) return;
      try {
        const info = await window.CMMSI18n.importLocalePack(f);
        state.flash = "Loaded language pack: " + info.name + " (" + info.code + ")";
        render();
      } catch (err) {
        state.error = err.message;
        render();
      }
    };
  }
  const fontFile = document.getElementById("customFontFile");
  if (fontFile && window.CMMSFonts) {
    fontFile.onchange = async () => {
      const f = fontFile.files && fontFile.files[0];
      if (!f) return;
      try {
        const name = await window.CMMSFonts.importFontFile(f);
        state.flash = "Applied custom font: " + name;
        render();
      } catch (err) {
        state.error = err.message;
        render();
      }
    };
  }
  const resetFontBtn = document.getElementById("resetCustomFont");
  if (resetFontBtn && window.CMMSFonts) {
    resetFontBtn.onclick = async () => {
      await window.CMMSFonts.resetFont();
      state.flash = "Reset to default system font.";
      render();
    };
  }
  const openWelcomeBtn = document.getElementById("openWelcomeWizard");
  if (openWelcomeBtn && window.CMMSWizards) {
    openWelcomeBtn.onclick = () => {
      state.hubOpen = false;
      render();
      window.CMMSWizards.openWelcome(true);
    };
  }
  const resetHelpBtn = document.getElementById("resetHelpWizards");
  if (resetHelpBtn && window.CMMSWizards) {
    resetHelpBtn.onclick = () => {
      window.CMMSWizards.resetAllHelp();
      state.flash = "Help wizards re-enabled.";
      render();
    };
  }
  bindBackup();
}
function bindWizard() {
  document.querySelectorAll("[data-preset]").forEach((b) => b.onclick = () => { state.wizardPick = b.dataset.preset; render(); });
  const next = document.getElementById("wizardNext"); if (next) next.onclick = () => { state.wizardStep = 2; state.wizardFacility = state.wizardFacility || state.org; render(); };
  document.querySelectorAll("[name=wizardStart]").forEach((r) => r.onchange = () => { state.wizardStart = r.value; });
  const wizFac = document.getElementById("wizardFacility"); if (wizFac) wizFac.oninput = () => { state.wizardFacility = wizFac.value; };
  const back = document.getElementById("wizardBack"); if (back) back.onclick = () => { state.wizardStep = 1; render(); };
  const finish = document.getElementById("wizardFinish"); if (finish) finish.onclick = applyWizard;
}
function bindTour() {
  const next = document.getElementById("tourNext"); if (next) next.onclick = () => {
    if (state.prefs.tutorialStep >= 4) { skipTour(); return; }
    state.prefs.tutorialStep += 1;
    if (state.prefs.tutorialStep === 2) state.view = "work";
    if (state.prefs.tutorialStep === 3) state.view = "work";
    if (state.prefs.tutorialStep === 4) state.hubOpen = true;
    savePrefs(); render();
  };
}
function skipTour() { state.prefs.tutorialDone = true; state.prefs.tutorialStep = 0; savePrefs(); render(); }
function highlightTour() {
  document.querySelectorAll(".spotlight").forEach((n) => n.classList.remove("spotlight"));
  if (state.focusPanel) {
    const panel = document.querySelector(`[data-mod="${state.focusPanel}"]`);
    if (panel) { panel.classList.add("spotlight"); panel.scrollIntoView({ block: "nearest" }); }
    state.focusPanel = "";
  }
  if (!state.prefs.tutorialStep || state.prefs.tutorialDone) return;
  const sel = { 1: "[data-view=assets]", 2: "#woForm, #campusWO", 3: "[data-view=work]", 4: "#menuBtn" }[state.prefs.tutorialStep];
  const el = sel && document.querySelector(sel);
  if (el) el.classList.add("spotlight");
}

async function togglePanel(key, on) {
  state.prefs.panels[key] = on;
  state.view = "cockpit";
  state.hudMenuOpen = true;
  state.focusPanel = on ? key : "";
  if (state.prefs.tutorialStep === 4) state.tourProgress.hud = true;
  savePrefs();
  await persistLayout();
  render();
}

async function applyWizard() {
  const preset = ROLE_PRESETS[state.wizardPick];
  const facility = (document.getElementById("wizardFacility") && document.getElementById("wizardFacility").value) || state.wizardFacility || state.org;
  const start = (document.querySelector("[name=wizardStart]:checked") || {}).value || state.wizardStart || "empty";
  try {
    if (start === "empty") {
      await api("/api/workspace/reset", { method: "POST", body: JSON.stringify({ confirm: "START BLANK", facility_name: facility || "My Facility" }) });
      state.selectedAsset = null;
      state.selectedCampusPin = null;
      state.campusCam = { yaw: 0.7, zoom: 1, rotate: true, building: null, floor: "Roof" };
    } else if (facility && facility !== state.org) {
      await api("/api/workspace", { method: "PUT", body: JSON.stringify({ facility_name: facility }) });
    }
  } catch (err) {
    state.error = err.message;
    render();
    return;
  }
  state.prefs.rolePreset = state.wizardPick;
  state.prefs.panels = { ...preset.panels };
  state.prefs.fontScale = preset.fontScale;
  state.prefs.barH = preset.barH;
  state.prefs.density = preset.density;
  try { await api("/api/workspace/wizard", { method: "POST", body: "{}" }); state.wizardCompleted = true; }
  catch (err) { state.error = err.message; render(); return; }
  state.prefs.wizardDone = true;
  state.view = preset.view;
  state.wizardOpen = false;
  if (!state.prefs.tutorialDone) state.prefs.tutorialStep = 1;
  savePrefs();
  await persistLayout();
  await refresh();
  state.org = facility || state.org;
  state.flash = start === "empty" ? "Workspace started empty." : "Sample demo data kept.";
  render();
}
function presetSummary(p) {
  const panels = Object.keys(PANEL_LABELS).filter((k) => p.panels[k]).map((k) => PANEL_LABELS[k]).join(", ");
  return `panels ${panels}; bar height ${p.barH}px; ${p.density} icon density`;
}
function isITAsset(asset) {
  return ["workstation", "computer", "server", "network", "camera", "ups", "laptop"].includes(String(asset.kind || "").toLowerCase());
}
function fieldsForAsset(asset) {
  const it = isITAsset(asset);
  return state.fields.filter((f) => f.entity === "asset" && !f.hidden && (
    !f.category || f.category === "all" || (f.category === "it" && it) || (f.category === "equipment" && !it)
  ));
}
function tourMilestoneDone(step) {
  if (step === 1) return state.view === "assets" && !!(state.campusCam && state.campusCam.building);
  if (step === 2) return (state.workOrders || []).some((w) => String(w.title || "").length > 0) && state.tourProgress.wo;
  if (step === 3) return state.view === "work";
  if (step === 4) return !!state.tourProgress.hud;
  return false;
}
async function setTheme(theme) {
  state.prefs.theme = theme; state.theme = theme; savePrefs();
  await persistLayout();
  render();
}
function layoutPayload() { return { theme: state.prefs.theme, layout: { panels: state.prefs.panels, modules: state.prefs.modules, unlockGrid: state.prefs.unlockGrid } }; }
async function persistLayout() {
  await api("/api/layout", { method: "PUT", body: JSON.stringify(layoutPayload()) });
}
function themePayload() {
  return {
    schema: "open-cmms-theme-v1", theme: state.prefs.theme, accent: state.prefs.accent,
    fontScale: state.prefs.fontScale, barH: state.prefs.barH, panelW: state.prefs.panelW,
    barColor: state.prefs.barColor, panelColor: state.prefs.panelColor,
  };
}
function exportThemeJSON() { download("cmms-theme.json", JSON.stringify(themePayload(), null, 2)); }
function applyThemeJSON(raw) {
  let parsed;
  try { parsed = JSON.parse(raw); } catch { state.flash = ""; state.error = "Theme JSON is not valid."; render(); return; }
  if (parsed.schema !== "open-cmms-theme-v1" || !["bright","shop","broadcast","glass"].includes(parsed.theme)) {
    state.flash = ""; state.error = "Theme JSON failed schema validation."; render(); return;
  }
  state.prefs.theme = parsed.theme;
  state.prefs.accent = parsed.accent || "";
  state.prefs.fontScale = parsed.fontScale || 1;
  state.prefs.barH = parsed.barH || 56;
  state.prefs.panelW = parsed.panelW || 360;
  state.prefs.barColor = parsed.barColor || "";
  state.prefs.panelColor = parsed.panelColor || "";
  state.error = "";
  savePrefs(); state.flash = "Theme imported."; render();
}
async function applyLayoutJSON(raw) {
  let parsed;
  try { parsed = typeof raw === "string" ? JSON.parse(raw) : raw; } catch { state.error = "Layout JSON is not valid."; render(); return; }
  if (parsed.theme) state.prefs.theme = parsed.theme;
  if (parsed.layout && parsed.layout.panels) state.prefs.panels = parsed.layout.panels;
  if (parsed.layout && parsed.layout.modules) state.prefs.modules = parsed.layout.modules;
  if (parsed.layout && typeof parsed.layout.unlockGrid === "boolean") state.prefs.unlockGrid = parsed.layout.unlockGrid;
  savePrefs(); await persistLayout(); await refresh(); render();
}

function mountCharts() {
  const daily = (state.analytics && state.analytics.daily_series) || [];
  const hourly = (state.analytics && state.analytics.hourly_series) || [];
  const series = state.prefs.chartRange === "1D" ? hourly : daily;
  const wo = document.getElementById("woChart");
  if (wo) { state.chart = new StockChart(wo, series, "work_orders", getComputedStyle(document.documentElement).getPropertyValue("--accent").trim() || "#0f8a5f"); state.chart.setRange(state.prefs.chartRange === "1D" ? "All" : state.prefs.chartRange); }
  const burn = document.getElementById("burnChart");
  if (burn) { state.burnChartObj = new StockChart(burn, series, "burn", getComputedStyle(document.documentElement).getPropertyValue("--cyan").trim() || "#0b78a8"); state.burnChartObj.setRange(state.prefs.chartRange === "1D" ? "All" : state.prefs.chartRange); }
}
function mountCampus() {
  const canvas = document.getElementById("campusCanvas");
  if (!canvas) return;
  const cam = state.campusCam;
  state.campusMap = new CampusMap(canvas, state.campus, (hit) => {
    saveCampusCam();
    if (hit.type === "pin") state.selectedCampusPin = hit.pin;
    advanceMapTour();
    render();
  });
  state.campusMap.yaw = cam.yaw;
  state.campusMap.zoom = cam.zoom;
  state.campusMap.rotate = cam.rotate;
  state.campusMap.building = cam.building;
  state.campusMap.floor = cam.floor;
  state.campusMap.draw();
  canvas.addEventListener("wheel", saveCampusCam, { passive: true });
  canvas.addEventListener("pointerup", saveCampusCam);
  canvas.addEventListener("pointermove", (e) => {
    if (!window.CMMSTooltips || !state.campusMap) return;
    const cm = state.campusMap;
    const b = cm.building ? cm.currentBuilding() : null;
    if (!b || cm.zoom < 1.2) return;
    const rect = canvas.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;
    const peel = cm.peeled(b);
    const floorName = (!peel && cm.floor === "Roof") ? "Roof" : cm.floor;
    const floor = (b.floors || []).find((f) => f.label === floorName) || (b.floors || [])[0];
    for (const p of (floor && floor.pins) || []) {
      if (p._sx && Math.hypot(p._sx - x, p._sy - y) < 16) {
        const asset = state.assets.find((a) => a.id === p.asset_id) || state.assets.find((a) => a.name === p.label);
        if (asset) {
          window.CMMSTooltips.showAssetCard(asset, e.clientX, e.clientY);
          return;
        }
      }
    }
    window.CMMSTooltips.hide();
  });
  canvas.addEventListener("pointerleave", () => { if (window.CMMSTooltips) window.CMMSTooltips.hide(); });
}
function saveCampusCam() {
  if (!state.campusMap) return;
  state.campusCam = {
    yaw: state.campusMap.yaw, zoom: state.campusMap.zoom, rotate: state.campusMap.rotate,
    building: state.campusMap.building, floor: state.campusMap.floor,
  };
}
function bindCampusUi() {
  const rotate = document.getElementById("rotateToggle");
  if (rotate) rotate.onclick = () => { if (state.campusMap) { state.campusMap.setRotate(!state.campusMap.rotate); saveCampusCam(); render(); } };
  const zoomIn = document.getElementById("zoomIn");
  if (zoomIn) zoomIn.onclick = () => { if (state.campusMap) { state.campusMap.zoomBy(1.18); saveCampusCam(); render(); } };
  const zoomOut = document.getElementById("zoomOut");
  if (zoomOut) zoomOut.onclick = () => { if (state.campusMap) { state.campusMap.zoomBy(0.84); saveCampusCam(); render(); } };
  document.querySelectorAll("[data-bldg]").forEach((b) => b.onclick = () => { if (state.campusMap) state.campusMap.setBuilding(b.dataset.bldg); saveCampusCam(); state.selectedCampusPin = null; advanceMapTour(); render(); });
  document.querySelectorAll("[data-floor]").forEach((b) => b.onclick = () => { if (state.campusMap) state.campusMap.setFloor(b.dataset.floor); saveCampusCam(); render(); });
  const wo = document.getElementById("campusWO"); if (wo) wo.onclick = createCampusWO;
}
async function createCampusWO() {
  const pin = state.selectedCampusPin;
  if (!pin) return;
  await api("/api/work-orders", { method: "POST", body: JSON.stringify({
    title: "Inspect " + pin.label, asset_id: pin.asset_id, location_id: pin.location_id,
    priority: pin.status === "out" ? "high" : "normal", inspect_first: true, status: "open",
  }) });
  state.flash = "Inspect work order created for " + pin.label;
  state.tourProgress.wo = true;
  await refresh(); render();
}
function bindPhotos() {
  const input = document.getElementById("photoFile");
  const zone = document.getElementById("dropzone");
  if (input) input.onchange = () => input.files[0] && uploadPhoto(input.files[0]);
  if (zone) {
    zone.ondragover = (e) => e.preventDefault();
    zone.ondrop = (e) => { e.preventDefault(); if (e.dataTransfer.files[0]) uploadPhoto(e.dataTransfer.files[0]); };
  }
  document.querySelectorAll("[data-retag]").forEach((b) => b.onclick = () => { state.tagPhotoId = Number(b.dataset.retag); state.tagStep = 0; render(); });
  const tagWizard = document.getElementById("tagWizard");
  if (tagWizard) tagWizard.onsubmit = saveTagStep;
  const skipTag = document.getElementById("skipTag");
  if (skipTag) skipTag.onclick = () => advanceTag();
}
async function uploadPhoto(file) {
  const fd = new FormData();
  fd.append("photo", file);
  const photo = await api("/api/photos", { method: "POST", body: fd, headers: {} });
  state.tagPhotoId = photo.id;
  state.tagStep = 0;
  state.flash = "Photo uploaded. Tag Building, Floor, Room, and Asset Name one field at a time.";
  await refresh(); render();
}
async function saveTagStep(e) {
  e.preventDefault();
  const photo = state.photos.find((p) => p.id === state.tagPhotoId);
  if (!photo) return;
  const field = TAG_STEPS[state.tagStep][0];
  const next = { ...photo, [field]: new FormData(e.target).get("value") };
  await api("/api/photos/" + photo.id, { method: "PUT", body: JSON.stringify(next) });
  await refresh();
  advanceTag();
}
function advanceTag() {
  if (state.tagStep + 1 >= TAG_STEPS.length) {
    state.tagPhotoId = null;
    state.tagStep = 0;
    state.flash = "Photo tags saved and linked.";
  } else {
    state.tagStep += 1;
  }
  render();
}

function mountGrid() {
  if (!state.prefs.unlockGrid) return;
  document.querySelectorAll(".hud-mod").forEach((el) => {
    const id = el.dataset.mod;
    const box = state.prefs.modules[id] || defaultBox(id);
    el.style.zIndex = String(box.z || 3);
    el.querySelector("h2").onpointerdown = (e) => startDrag(e, el, id, false);
    const handle = el.querySelector("[data-resize]");
    if (handle) handle.onpointerdown = (e) => startDrag(e, el, id, true);
  });
}
function startDrag(e, el, id, resize) {
  e.preventDefault();
  state.modZ = (state.modZ || 8) + 1;
  const startBox = { ...(state.prefs.modules[id] || defaultBox(id)), z: state.modZ };
  state.prefs.modules[id] = startBox;
  el.style.zIndex = String(state.modZ);
  const start = { x: e.clientX, y: e.clientY, box: { ...startBox } };
  const move = (ev) => {
    const dx = ev.clientX - start.x, dy = ev.clientY - start.y;
    const box = { ...start.box };
    if (resize) { box.w = Math.max(220, start.box.w + dx); box.h = Math.max(120, start.box.h + dy); }
    else { box.x = start.box.x + dx; box.y = start.box.y + dy; }
    if (state.prefs.snapGrid) {
      box.x = Math.round(box.x / 24) * 24; box.y = Math.round(box.y / 24) * 24;
      box.w = Math.round(box.w / 24) * 24; box.h = Math.round(box.h / 24) * 24;
    }
    state.prefs.modules[id] = box;
    el.style.left = box.x + "px"; el.style.top = box.y + "px"; el.style.width = box.w + "px"; el.style.height = box.h + "px";
  };
  const up = () => { window.removeEventListener("pointermove", move); window.removeEventListener("pointerup", up); savePrefs(); };
  window.addEventListener("pointermove", move);
  window.addEventListener("pointerup", up);
}

const HIPPO_MODULES = [
  ["work_orders", "Work Orders"],
  ["pm_schedules", "PM Schedules"],
  ["assets_floorplan", "Assets & Floor Plan"],
  ["inventory_parts", "Inventory & Parts"],
  ["users_permissions", "Users & Permissions"],
];

const HIPPO_FEATURES = [
  ["enable_login", "Enable Login"],
  ["submit_wo_requests", "Submit WO Requests"],
  ["assign_close_wos", "Assign & Close WOs"],
  ["run_share_kpis", "Run & Share KPIs"],
  ["manage_integrations", "Manage Integrations"],
  ["manage_settings_backups", "Manage Settings & Backups"],
  ["receive_team_alerts", "Receive Team Alerts"],
];

const HIPPO_PRESETS = {
  Administrator: {
    modules: {
      work_orders: { view: true, add: true, edit: true, delete: true },
      pm_schedules: { view: true, add: true, edit: true, delete: true },
      assets_floorplan: { view: true, add: true, edit: true, delete: true },
      inventory_parts: { view: true, add: true, edit: true, delete: true },
      users_permissions: { view: true, add: true, edit: true, delete: true },
    },
    features: {
      enable_login: true, submit_wo_requests: true, assign_close_wos: true,
      run_share_kpis: true, manage_integrations: true, manage_settings_backups: true, receive_team_alerts: true,
    },
  },
  "Power User": {
    modules: {
      work_orders: { view: true, add: true, edit: true, delete: true },
      pm_schedules: { view: true, add: true, edit: true, delete: true },
      assets_floorplan: { view: true, add: true, edit: true, delete: true },
      inventory_parts: { view: true, add: true, edit: true, delete: true },
      users_permissions: { view: true, add: false, edit: false, delete: false },
    },
    features: {
      enable_login: true, submit_wo_requests: true, assign_close_wos: true,
      run_share_kpis: true, manage_integrations: true, manage_settings_backups: false, receive_team_alerts: true,
    },
  },
  Technician: {
    modules: {
      work_orders: { view: true, add: true, edit: true, delete: false },
      pm_schedules: { view: true, add: true, edit: true, delete: false },
      assets_floorplan: { view: true, add: false, edit: false, delete: false },
      inventory_parts: { view: true, add: false, edit: false, delete: false },
      users_permissions: { view: false, add: false, edit: false, delete: false },
    },
    features: {
      enable_login: true, submit_wo_requests: true, assign_close_wos: true,
      run_share_kpis: false, manage_integrations: false, manage_settings_backups: false, receive_team_alerts: true,
    },
  },
  Requester: {
    modules: {
      work_orders: { view: true, add: true, edit: false, delete: false },
      pm_schedules: { view: false, add: false, edit: false, delete: false },
      assets_floorplan: { view: true, add: false, edit: false, delete: false },
      inventory_parts: { view: false, add: false, edit: false, delete: false },
      users_permissions: { view: false, add: false, edit: false, delete: false },
    },
    features: {
      enable_login: true, submit_wo_requests: true, assign_close_wos: false,
      run_share_kpis: false, manage_integrations: false, manage_settings_backups: false, receive_team_alerts: false,
    },
  },
};

function canMod(mod, act) {
  if (!state.user) return false;
  const m = state.user.permissions && state.user.permissions.modules && state.user.permissions.modules[mod];
  if (m && typeof m[act] === "boolean") return m[act];
  return state.user.role === "Admin";
}

function canFeat(feat) {
  if (!state.user) return false;
  const f = state.user.permissions && state.user.permissions.features;
  if (f && typeof f[feat] === "boolean") return f[feat];
  return state.user.role === "Admin";
}

function forcePasswordView() {
  return `<div class="force-pw-wrap"><form class="modal pw-modal stack" id="forcePwForm">
    <h2>Set Your New Password</h2>
    <p class="muted">Welcome, <strong>${esc(state.user.username)}</strong>. Please choose your own password or PIN (at least 4 characters) before continuing.</p>
    <label>New Password or PIN <input name="new_password" type="password" minlength="4" autocomplete="new-password" required placeholder="At least 4 characters"></label>
    <label>Confirm New Password <input name="confirm_password" type="password" minlength="4" autocomplete="new-password" required placeholder="Re-enter password or PIN"></label>
    <div id="forcePwErr" class="error hidden"></div>
    <button class="btn primary" type="submit">Save Password &amp; Continue</button>
    <button class="btn" type="button" id="forcePwLogout">Log Out</button>
  </form></div>`;
}

function bindForcePassword() {
  const form = document.getElementById("forcePwForm");
  const errBox = document.getElementById("forcePwErr");
  const lo = document.getElementById("forcePwLogout");
  if (lo) lo.onclick = async () => { await api("/api/auth/logout", { method: "POST", body: "{}" }); state.user = null; await loadLoginHint(); render(); };
  if (!form) return;
  form.onsubmit = async (e) => {
    e.preventDefault();
    errBox.classList.add("hidden");
    const np = form.new_password.value;
    const cp = form.confirm_password.value;
    if (np.length < 4) { errBox.textContent = "Password or PIN must be at least 4 characters."; errBox.classList.remove("hidden"); return; }
    if (np !== cp) { errBox.textContent = "Passwords do not match."; errBox.classList.remove("hidden"); return; }
    try {
      const res = await api("/api/auth/change-password", { method: "POST", body: JSON.stringify({ new_password: np }) });
      if (res.user) state.user = res.user;
      else state.user.must_change_password = false;
      state.flash = "Password updated. Welcome to Open-CMMS!";
      await boot();
    } catch (err) {
      errBox.textContent = err.message; errBox.classList.remove("hidden");
    }
  };
}

function openChangePasswordModal() {
  const host = document.getElementById("modalHost");
  host.innerHTML = `<div class="modal-back"><form class="modal pw-modal stack" id="changePwForm">
    <div class="perm-modal-head">
      <div>
        <h2>Change Password</h2>
        <div class="perm-user-meta">Signed in as ${esc(state.user.username)} · PINs or passwords &ge; 4 characters</div>
      </div>
      <button class="perm-close-btn" type="button" id="closeModal" aria-label="Close">&times;</button>
    </div>
    <label>Current Password <input name="current_password" type="password" autocomplete="current-password" required></label>
    <label>New Password or PIN <input name="new_password" type="password" minlength="4" autocomplete="new-password" required placeholder="At least 4 characters"></label>
    <label>Confirm New Password <input name="confirm_password" type="password" minlength="4" autocomplete="new-password" required placeholder="Re-enter new password"></label>
    <div id="changePwErr" class="error hidden"></div>
    <div class="perm-modal-footer">
      <button class="btn" type="button" id="cancelChangePw">Cancel</button>
      <button class="btn primary" type="submit">Update Password</button>
    </div>
  </form></div>`;
  const close = () => { host.innerHTML = ""; };
  document.getElementById("closeModal").onclick = close;
  document.getElementById("cancelChangePw").onclick = close;
  const form = document.getElementById("changePwForm");
  const errBox = document.getElementById("changePwErr");
  form.onsubmit = async (e) => {
    e.preventDefault();
    errBox.classList.add("hidden");
    const cur = form.current_password.value;
    const np = form.new_password.value;
    const cp = form.confirm_password.value;
    if (np.length < 4) { errBox.textContent = "Password or PIN must be at least 4 characters."; errBox.classList.remove("hidden"); return; }
    if (np !== cp) { errBox.textContent = "New passwords do not match."; errBox.classList.remove("hidden"); return; }
    try {
      const res = await api("/api/auth/change-password", { method: "POST", body: JSON.stringify({ current_password: cur, new_password: np }) });
      if (res.user) state.user = res.user;
      await loadLoginHint();
      host.innerHTML = "";
      state.flash = "Password changed successfully.";
      render();
    } catch (err) {
      errBox.textContent = err.message; errBox.classList.remove("hidden");
    }
  };
}

function openTempPasswordDialog(title, username, tempPw) {
  const host = document.getElementById("modalHost");
  host.innerHTML = `<div class="modal-back"><div class="modal pw-modal stack">
    <div class="perm-modal-head">
      <div>
        <h2>${esc(title)}</h2>
        <div class="perm-user-meta">User: <strong>${esc(username)}</strong></div>
      </div>
      <button class="perm-close-btn" type="button" id="closeModal" aria-label="Close">&times;</button>
    </div>
    <p class="muted">Share this temporary password once. They will be required to set their own password or PIN on next login.</p>
    <div class="temp-pw-box">
      <span id="tempPwText">${esc(tempPw)}</span>
      <button class="btn small" type="button" id="copyTempPwBtn">Copy</button>
    </div>
    <div class="perm-modal-footer">
      <button class="btn primary" type="button" id="doneTempPwBtn">Done</button>
    </div>
  </div></div>`;
  const close = () => { host.innerHTML = ""; };
  document.getElementById("closeModal").onclick = close;
  document.getElementById("doneTempPwBtn").onclick = close;
  document.getElementById("copyTempPwBtn").onclick = async () => {
    try { await navigator.clipboard.writeText(tempPw); document.getElementById("copyTempPwBtn").textContent = "Copied!"; } catch {}
  };
}

function openResetPasswordModal(userId) {
  const u = (state.users || []).find((x) => x.id === userId);
  if (!u) return;
  const host = document.getElementById("modalHost");
  host.innerHTML = `<div class="modal-back"><form class="modal pw-modal stack" id="resetPwForm">
    <div class="perm-modal-head">
      <div>
        <h2>Reset Password</h2>
        <div class="perm-user-meta">Target user: <strong>${esc(u.username)}</strong></div>
      </div>
      <button class="perm-close-btn" type="button" id="closeModal" aria-label="Close">&times;</button>
    </div>
    <p class="muted">Sets a temporary password (or auto-generates one if blank) and forces <strong>${esc(u.username)}</strong> to choose a new password on next login.</p>
    <label>Temporary Password or PIN (optional) <input name="temp_password" type="text" placeholder="Leave blank to auto-generate (or >= 4 chars)"></label>
    <div id="resetPwErr" class="error hidden"></div>
    <div class="perm-modal-footer">
      <button class="btn" type="button" id="cancelResetPw">Cancel</button>
      <button class="btn primary" type="submit">Reset Password</button>
    </div>
  </form></div>`;
  const close = () => { host.innerHTML = ""; };
  document.getElementById("closeModal").onclick = close;
  document.getElementById("cancelResetPw").onclick = close;
  const form = document.getElementById("resetPwForm");
  const errBox = document.getElementById("resetPwErr");
  form.onsubmit = async (e) => {
    e.preventDefault();
    errBox.classList.add("hidden");
    const tp = form.temp_password.value;
    if (tp && tp.length < 4) { errBox.textContent = "Temporary password or PIN must be at least 4 characters."; errBox.classList.remove("hidden"); return; }
    try {
      const res = await api("/api/users/" + u.id + "/reset-password", { method: "POST", body: JSON.stringify({ temp_password: tp }) });
      await refresh();
      render();
      openTempPasswordDialog("Temporary Password Ready", u.username, res.temp_password || tp);
    } catch (err) {
      errBox.textContent = err.message; errBox.classList.remove("hidden");
    }
  };
}

function openPermissionsModal(userId) {
  const u = (state.users || []).find((x) => x.id === userId);
  if (!u) return;
  const curMods = JSON.parse(JSON.stringify((u.permissions && u.permissions.modules) || HIPPO_PRESETS.Technician.modules));
  const curFeats = JSON.parse(JSON.stringify((u.permissions && u.permissions.features) || HIPPO_PRESETS.Technician.features));
  let curPreset = (u.permissions && u.permissions.preset) || (u.role === "Admin" ? "Administrator" : u.role === "Tech" ? "Technician" : "Requester");
  curFeats.enable_login = u.login_enabled !== false;

  const host = document.getElementById("modalHost");
  function renderPermModal() {
    const presetButtons = Object.keys(HIPPO_PRESETS).map((name) =>
      `<button type="button" class="perm-preset-btn ${curPreset === name ? "active" : ""}" data-preset="${esc(name)}">${esc(name)}</button>`
    ).join("");
    const modRows = HIPPO_MODULES.map(([key, label]) => {
      const row = curMods[key] || { view: false, add: false, edit: false, delete: false };
      const allOn = row.view && row.add && row.edit && row.delete;
      return `<tr>
        <td>${esc(label)}</td>
        <td><input type="checkbox" data-mod="${key}" data-act="view" ${row.view ? "checked" : ""}></td>
        <td><input type="checkbox" data-mod="${key}" data-act="add" ${row.add ? "checked" : ""}></td>
        <td><input type="checkbox" data-mod="${key}" data-act="edit" ${row.edit ? "checked" : ""}></td>
        <td><input type="checkbox" data-mod="${key}" data-act="delete" ${row.delete ? "checked" : ""}></td>
        <td><input type="checkbox" data-mod-all="${key}" ${allOn ? "checked" : ""}></td>
      </tr>`;
    }).join("");
    const featSwitches = HIPPO_FEATURES.map(([key, label]) => `<label class="perm-switch-row">
      <span>${esc(label)}</span>
      <span class="perm-switch">
        <input type="checkbox" data-feat="${key}" ${curFeats[key] ? "checked" : ""}>
        <span class="perm-slider"></span>
      </span>
    </label>`).join("");

    host.innerHTML = `<div class="modal-back"><form class="modal perm-modal stack" id="permModalForm">
      <div class="perm-modal-head">
        <div>
          <h2>User Permissions · ${esc(u.username)}</h2>
          <div class="perm-user-meta">${u.teams_email ? esc(u.teams_email) + " · " : ""}Preset: <strong>${esc(curPreset)}</strong></div>
        </div>
        <button class="perm-close-btn" type="button" id="closePermModal" aria-label="Close">&times;</button>
      </div>
      <div>
        <div class="perm-section-label">Role Presets (1-Click Fill · Individually Editable)</div>
        <div class="perm-presets">${presetButtons}</div>
      </div>
      <div>
        <div class="perm-section-label">Module Access (CRUD)</div>
        <div class="perm-table-wrap">
          <table class="perm-grid-table">
            <thead><tr><th>Module</th><th>View</th><th>Add</th><th>Edit</th><th>Delete</th><th>All</th></tr></thead>
            <tbody>${modRows}</tbody>
          </table>
        </div>
      </div>
      <div>
        <div class="perm-section-label">Feature Switches</div>
        <div class="perm-features-grid">${featSwitches}</div>
      </div>
      <div id="permModalErr" class="error hidden"></div>
      <div class="perm-modal-footer">
        <button class="btn" type="button" id="cancelPermModal">Cancel</button>
        <button class="btn primary" type="submit">Save Permissions</button>
      </div>
    </form></div>`;

    const close = () => { host.innerHTML = ""; };
    document.getElementById("closePermModal").onclick = close;
    document.getElementById("cancelPermModal").onclick = close;

    host.querySelectorAll("[data-preset]").forEach((btn) => {
      btn.onclick = () => {
        const name = btn.dataset.preset;
        const p = HIPPO_PRESETS[name];
        if (!p) return;
        curPreset = name;
        Object.keys(p.modules).forEach((k) => { curMods[k] = { ...p.modules[k] }; });
        Object.keys(p.features).forEach((k) => { curFeats[k] = p.features[k]; });
        renderPermModal();
      };
    });

    host.querySelectorAll("[data-mod]").forEach((cb) => {
      cb.onchange = () => {
        const mod = cb.dataset.mod;
        const act = cb.dataset.act;
        if (!curMods[mod]) curMods[mod] = { view: false, add: false, edit: false, delete: false };
        curMods[mod][act] = cb.checked;
        curPreset = "Custom";
        const allBox = host.querySelector(`[data-mod-all="${mod}"]`);
        if (allBox) allBox.checked = curMods[mod].view && curMods[mod].add && curMods[mod].edit && curMods[mod].delete;
        host.querySelectorAll("[data-preset]").forEach((b) => b.classList.remove("active"));
      };
    });

    host.querySelectorAll("[data-mod-all]").forEach((cb) => {
      cb.onchange = () => {
        const mod = cb.dataset.modAll;
        curMods[mod] = { view: cb.checked, add: cb.checked, edit: cb.checked, delete: cb.checked };
        curPreset = "Custom";
        host.querySelectorAll(`[data-mod="${mod}"]`).forEach((c) => { c.checked = cb.checked; });
        host.querySelectorAll("[data-preset]").forEach((b) => b.classList.remove("active"));
      };
    });

    host.querySelectorAll("[data-feat]").forEach((cb) => {
      cb.onchange = () => {
        curFeats[cb.dataset.feat] = cb.checked;
        curPreset = "Custom";
        host.querySelectorAll("[data-preset]").forEach((b) => b.classList.remove("active"));
      };
    });

    document.getElementById("permModalForm").onsubmit = async (e) => {
      e.preventDefault();
      const errBox = document.getElementById("permModalErr");
      errBox.classList.add("hidden");
      const roleForPreset = curPreset === "Administrator" ? "Admin" : (curPreset === "Requester" ? "Viewer" : (curPreset === "Custom" ? u.role : "Tech"));
      try {
        await api("/api/users/" + u.id + "/permissions", {
          method: "PUT",
          body: JSON.stringify({ role: roleForPreset, preset: curPreset, modules: curMods, features: curFeats }),
        });
        host.innerHTML = "";
        state.flash = "Permissions saved for " + u.username + ".";
        await refresh();
        render();
      } catch (err) {
        errBox.textContent = err.message; errBox.classList.remove("hidden");
      }
    };
  }
  renderPermModal();
}

function openMemberModal() {
  const host = document.getElementById("modalHost");
  host.innerHTML = `<div class="modal-back"><form class="modal pw-modal stack" id="memberForm">
    <div class="perm-modal-head">
      <div>
        <h2>+ Add Member</h2>
        <div class="perm-user-meta">Tip: Use the technician's Teams Email as login so alerts &amp; sign-in match.</div>
      </div>
      <button class="perm-close-btn" type="button" id="closeModal" aria-label="Close">&times;</button>
    </div>
    <label>Login / Username (Teams Email recommended) <input name="username" required placeholder="tech@example.com"></label>
    <label>Temporary Password or PIN (optional) <input name="password" type="text" placeholder="Leave blank to auto-generate (or >= 4 chars)"></label>
    <label>Role Preset <select name="role">
      <option value="Technician">Technician</option>
      <option value="Power User">Power User</option>
      <option value="Requester">Requester</option>
      <option value="Administrator">Administrator</option>
    </select></label>
    <label>Teams Email / Account <input name="teams_email" type="email" placeholder="tech@example.com"></label>
    <label>Slack Handle <input name="slack_handle" type="text" placeholder="@tech_handle"></label>
    <div id="memberErr" class="error hidden"></div>
    <div class="perm-modal-footer">
      <button class="btn" type="button" id="cancelMember">Cancel</button>
      <button class="btn primary" type="submit">Create Member</button>
    </div>
  </form></div>`;
  const form = document.getElementById("memberForm");
  const close = () => { host.innerHTML = ""; };
  document.getElementById("closeModal").onclick = close;
  document.getElementById("cancelMember").onclick = close;
  form.username.onchange = () => {
    if (form.username.value.includes("@") && !form.teams_email.value) {
      form.teams_email.value = form.username.value.trim();
    }
  };
  form.onsubmit = async (e) => {
    e.preventDefault();
    const errBox = document.getElementById("memberErr");
    errBox.classList.add("hidden");
    const pw = form.password.value;
    if (pw && pw.length < 4) { errBox.textContent = "Password or PIN must be at least 4 characters."; errBox.classList.remove("hidden"); return; }
    const presetName = form.role.value;
    const p = HIPPO_PRESETS[presetName] || HIPPO_PRESETS.Technician;
    try {
      const created = await api("/api/users", {
        method: "POST",
        body: JSON.stringify({
          username: form.username.value.trim(),
          password: pw,
          role: presetName,
          detailed_permissions: { preset: presetName, modules: p.modules, features: p.features },
          teams_email: form.teams_email ? form.teams_email.value.trim() : "",
          slack_handle: form.slack_handle ? form.slack_handle.value.trim() : "",
        }),
      });
      host.innerHTML = "";
      state.flash = "Member added. They will set their own password on first login.";
      await refresh();
      render();
      if (created && created.temp_password) {
        openTempPasswordDialog("Member Created · Temporary Password", created.username, created.temp_password);
      }
    } catch (err) {
      errBox.textContent = err.message; errBox.classList.remove("hidden");
    }
  };
}
async function createWO(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  const asset = state.assets.find((a) => a.id === Number(fd.get("asset_id")));
  await api("/api/work-orders", { method: "POST", body: JSON.stringify({
    title: fd.get("title"), description: fd.get("description") || "", asset_id: Number(fd.get("asset_id")), location_id: asset ? asset.location_id : null,
    assignee_id: fd.get("assignee_id") ? Number(fd.get("assignee_id")) : null, priority: fd.get("priority"), inspect_first: fd.get("inspect_first") === "true",
    due_at: fd.get("due_at") || "",
    custom_fields: fd.get("parts_on_hand") ? { parts_on_hand: fd.get("parts_on_hand") } : {},
  }) });
  state.flash = "Work order created."; state.tourProgress.wo = true; await refresh(); render();
}
async function advanceWO(id) {
  const w = state.workOrders.find((x) => x.id === id);
  const next = w.status === "open" ? "in_progress" : w.status === "in_progress" ? "on_hold" : w.status === "on_hold" ? "done" : "done";
  await api("/api/work-orders/" + id, { method: "PUT", body: JSON.stringify({ ...w, status: next }) });
  await refresh(); render();
}
async function submitRequest(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  await api("/api/requests", { method: "POST", body: JSON.stringify({
    title: fd.get("title"), description: fd.get("description") || "", priority: fd.get("priority"),
    asset_id: fd.get("asset_id") ? Number(fd.get("asset_id")) : null,
  }) });
  state.flash = "Request submitted."; await refresh(); render();
}
async function approveRequest(id) {
  const res = await api("/api/requests/" + id + "/approve", { method: "POST", body: "{}" });
  state.flash = "Request approved" + (res.work_order ? " → " + res.work_order.number : "");
  await refresh(); render();
}
async function declineRequest(id) {
  await api("/api/requests/" + id + "/decline", { method: "POST", body: "{}" });
  state.flash = "Request declined."; await refresh(); render();
}
async function createVendor(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  await api("/api/vendors", { method: "POST", body: JSON.stringify({
    name: fd.get("name"), contact_name: fd.get("contact_name") || "", phone: fd.get("phone") || "",
    email: fd.get("email") || "", specialties: fd.get("specialties") || "", notes: "",
  }) });
  state.flash = "Vendor added."; await refresh(); render();
}
async function deleteVendor(id) {
  if (!confirm("Delete this vendor?")) return;
  await api("/api/vendors/" + id, { method: "DELETE" });
  await refresh(); render();
}
async function createCategory(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  await api("/api/categories", { method: "POST", body: JSON.stringify({ name: fd.get("name"), kind: fd.get("kind"), color: fd.get("color") }) });
  state.flash = "Category added."; await refresh(); render();
}
async function deleteCategory(id) {
  if (!confirm("Delete this category?")) return;
  await api("/api/categories/" + id, { method: "DELETE" });
  await refresh(); render();
}
async function createMeter(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  await api("/api/meters", { method: "POST", body: JSON.stringify({
    name: fd.get("name"), meter_type: fd.get("meter_type"), threshold: Number(fd.get("threshold") || 0),
  }) });
  state.flash = "Meter added."; await refresh(); render();
}
async function deleteMeter(id) {
  if (!confirm("Delete this meter?")) return;
  await api("/api/meters/" + id, { method: "DELETE" });
  state.selectedMeter = null; await refresh(); render();
}
async function createMeterReading(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  const meterId = Number(e.target.dataset.meterId || state.selectedMeter);
  const res = await api("/api/meters/" + meterId + "/readings", { method: "POST", body: JSON.stringify({ value: Number(fd.get("value")), notes: fd.get("notes") || "" }) });
  state.flash = res.threshold_alert ? "Reading logged — threshold alert!" : "Reading logged.";
  await refresh(); render();
}
async function loadMeterReadings(id) {
  try {
    const list = await api("/api/meters/" + id + "/readings");
    const host = document.getElementById("meterReadingsHost");
    if (!host) return;
    host.innerHTML = `<table class="data-table"><thead><tr><th>When</th><th>Value</th><th>By</th><th>Notes</th></tr></thead><tbody>
      ${(list || []).map((r) => `<tr><td>${esc(r.recorded_at)}</td><td>${r.value}</td><td>${esc(r.recorded_by || "—")}</td><td>${esc(r.notes || "")}</td></tr>`).join("") || "<tr><td colspan='4' class='muted'>No readings</td></tr>"}
    </tbody></table>`;
  } catch {}
}
async function createPart(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  await api("/api/parts", { method: "POST", body: JSON.stringify({
    name: fd.get("name"), sku: fd.get("sku") || "", qty_on_hand: Number(fd.get("qty_on_hand") || 0),
    reorder_level: Number(fd.get("reorder_level") || 0), unit_cost: 0,
  }) });
  state.flash = "Part added."; await refresh(); render();
}
async function deletePart(id) {
  if (!confirm("Delete this part?")) return;
  await api("/api/parts/" + id, { method: "DELETE" });
  await refresh(); render();
}
async function uploadFile(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  const res = await fetch("/api/files", { method: "POST", credentials: "same-origin", body: fd });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "Upload failed");
  state.flash = "File uploaded."; await refresh(); render();
}
async function deleteFile(id) {
  if (!confirm("Delete this file?")) return;
  await api("/api/files/" + id, { method: "DELETE" });
  await refresh(); render();
}
function openAvatarModal(userId) {
  const u = (state.users || []).find((x) => x.id === userId);
  if (!u) return;
  const host = document.getElementById("modalHost");
  host.innerHTML = `<div class="modal-back"><form class="modal stack" id="avatarForm">
    <h2>Avatar · ${esc(u.username)}</h2>
    <div class="worker-cell">${avatarHtml(u, 48)}<span class="muted">Current</span></div>
    <label>Icon / Initials Code <input name="avatar_icon" value="${esc(u.avatar_icon || "")}" placeholder="e.g. wrench or AB"></label>
    <label>Upload Image <input type="file" name="avatar" accept="image/*"></label>
    <div class="modal-actions"><button class="btn primary" type="submit">Save</button><button class="btn" type="button" id="closeModal">Cancel</button></div>
  </form></div>`;
  document.getElementById("closeModal").onclick = () => { host.innerHTML = ""; };
  document.getElementById("avatarForm").onsubmit = async (ev) => {
    ev.preventDefault();
    const fd = new FormData(ev.target);
    try {
      if (fd.get("avatar") && fd.get("avatar").size > 0) {
        await fetch("/api/users/" + userId + "/avatar", { method: "POST", credentials: "same-origin", body: fd });
      } else {
        await api("/api/users/" + userId + "/avatar", { method: "POST", body: JSON.stringify({ avatar_icon: fd.get("avatar_icon") || "" }) });
      }
      host.innerHTML = "";
      state.flash = "Avatar updated.";
      await refresh(); render();
    } catch (err) { state.error = err.message; host.innerHTML = ""; render(); }
  };
}
async function approvePM(id) { await api("/api/pm-schedules/" + id + "/approve", { method: "POST", body: "{}" }); await refresh(); render(); }
async function inspectPM(id) {
  const finding = prompt("Inspection finding", "Inspected; replace only if worn");
  if (finding === null) return;
  const pm = state.pms.find((p) => p.id === id);
  const interval = pm && Number(pm.interval_days) > 0 ? Number(pm.interval_days) : 30;
  await api("/api/pm-schedules/" + id + "/complete-inspect", { method: "POST", body: JSON.stringify({ finding, interval_days: interval, replace: false }) });
  await refresh(); render();
}
async function addField(e) {
  e.preventDefault();
  try {
    await api("/api/custom-fields", { method: "POST", body: JSON.stringify({ entity: e.target.dataset.addField, label: new FormData(e.target).get("label") }) });
  } catch (err) {
    state.flash = "";
    state.error = err.message;
    render();
    return;
  }
  state.error = "";
  await refresh(); render();
}
async function renameField(id, label) {
  const f = state.fields.find((x) => x.id === id);
  await api("/api/custom-fields/" + id, { method: "PUT", body: JSON.stringify({ ...f, label }) });
  await refresh();
}
async function toggleHide(id) {
  const f = state.fields.find((x) => x.id === id);
  await api("/api/custom-fields/" + id, { method: "PUT", body: JSON.stringify({ ...f, hidden: !f.hidden }) });
  await refresh(); render();
}
async function moveField(id) {
  const f = state.fields.find((x) => x.id === id);
  const group = state.fields.filter((x) => x.entity === f.entity);
  const idx = group.findIndex((x) => x.id === id);
  if (idx <= 0) return;
  const ids = group.map((x) => x.id);
  [ids[idx - 1], ids[idx]] = [ids[idx], ids[idx - 1]];
  await api("/api/custom-fields/reorder", { method: "POST", body: JSON.stringify({ entity: f.entity, ids }) });
  await refresh(); render();
}
async function savePerm(box) {
  const user = state.users.find((u) => u.id === Number(box.dataset.user));
  await api("/api/users/" + user.id, { method: "PUT", body: JSON.stringify({ role: user.role, permissions: { ...user.permissions, [box.dataset.perm]: box.checked } }) });
  await refresh();
}
async function startTotp() { state.totpSetup = await api("/api/auth/totp/setup", { method: "POST", body: "{}" }); render(); }
async function confirmTotp(e) {
  e.preventDefault();
  await api("/api/auth/totp/confirm", { method: "POST", body: JSON.stringify({ code: new FormData(e.target).get("code") }) });
  state.totpSetup = null; await boot();
}
async function disableTotp() { await api("/api/auth/totp/disable", { method: "POST", body: "{}" }); await boot(); }
async function createToken(e) {
  e.preventDefault();
  const tok = await api("/api/tokens", { method: "POST", body: JSON.stringify({ name: new FormData(e.target).get("name") || "read-only" }) });
  await refresh(); render();
  const box = document.getElementById("tokenOnce");
  if (box) box.innerHTML = `<div class="flash">Copy now: ${esc(tok.token)}</div>`;
}
async function importPack(e) {
  e.preventDefault();
  try {
    const res = await fetch("/api/templates/import", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "text/plain" }, body: new FormData(e.target).get("pack") });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || "Template import failed");
    state.error = "";
    state.flash = "Template imported.";
    await refresh();
    render();
  } catch (err) {
    state.flash = "";
    state.error = err.message;
    render();
  }
}
function openPrint(path) {
  window.open(path, "_blank", "noopener");
}
function advanceMapTour() {
  if (state.prefs.tutorialDone || state.prefs.tutorialStep !== 1) return;
  state.tourProgress.map = true;
  state.prefs.tutorialStep = 2;
  state.view = "work";
  savePrefs();
}
function bindPrintTemplates() {
  const previewWO = document.getElementById("previewWO");
  if (previewWO) previewWO.onclick = () => {
    const wo = (state.workOrders || [])[0];
    if (!wo) { state.flash = ""; state.error = "Create a work order before previewing the print sheet."; render(); return; }
    openPrint("/api/print/work-orders/" + wo.id);
  };
  const previewKPI = document.getElementById("previewKPI");
  if (previewKPI) previewKPI.onclick = () => openPrint("/api/print/kpis?range=" + encodeURIComponent(state.prefs.chartRange || "1M"));
  const exportPrint = document.getElementById("exportPrintPack");
  if (exportPrint) exportPrint.onclick = () => downloadAuthed("/api/print/template/export", "print-template-pack.json");
  const schemaPrint = document.getElementById("schemaPrintPack");
  if (schemaPrint) schemaPrint.onclick = () => downloadAuthed("/api/print/template/schema", "print-template-schema.json");
  const form = document.getElementById("printPackForm");
  if (form) form.onsubmit = savePrintPack;
  const file = document.getElementById("importPrintPack");
  if (file) file.onchange = () => file.files[0] && importPrintPack(file.files[0]);
}
async function savePrintPack(e) {
  e.preventDefault();
  const fd = new FormData(e.target);
  const pack = {
    ...(state.printPack || {}),
    companyName: fd.get("companyName"),
    address: fd.get("address"),
    contactLine: fd.get("contactLine"),
    footerText: fd.get("footerText"),
  };
  try {
    state.printPack = await api("/api/print/template", { method: "PUT", body: JSON.stringify(pack) });
    state.error = "";
    state.flash = "Print letterhead saved.";
    render();
  } catch (err) { state.flash = ""; state.error = err.message; render(); }
}
async function importPrintPack(file) {
  try {
    const text = await file.text();
    state.printPack = await api("/api/print/template/import", { method: "POST", body: text });
    state.error = "";
    state.flash = "Print template pack imported.";
    render();
  } catch (err) { state.flash = ""; state.error = err.message; render(); }
}
async function importLayoutJSON(e) {
  e.preventDefault();
  await applyLayoutJSON(new FormData(e.target).get("layout"));
}
function download(name, text) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([text], { type: "application/json" }));
  a.download = name; a.click();
}

function syncViewportHeight() {
  const z = parseFloat(getComputedStyle(document.body).zoom) || 1;
  const h = Math.max(240, Math.floor(window.innerHeight / z));
  document.documentElement.style.setProperty("--vp-h", h + "px");
}
window.addEventListener("resize", syncViewportHeight);
if (typeof MutationObserver !== "undefined") {
  new MutationObserver(syncViewportHeight).observe(document.body, { attributes: true, attributeFilter: ["style", "class"] });
}
syncViewportHeight();

document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape" || !state.user) return;
  const modalHost = document.getElementById("modalHost");
  if (modalHost && modalHost.querySelector(".modal-back")) {
    e.preventDefault();
    e.stopPropagation();
    modalHost.innerHTML = "";
    return;
  }
  const tag = (e.target && e.target.tagName) || "";
  if (["INPUT", "TEXTAREA", "SELECT"].includes(tag)) return;
  if (state.prefs.tutorialStep === 4 && !state.prefs.tutorialDone) {
    state.hubOpen = true;
    state.tourProgress.hud = true;
    render();
    return;
  }
  state.hubOpen = !state.hubOpen;
  render();
});

// Double-submit guard: while a form's submit is still being saved, ignore further
// submits of that same form (rapid clicks, repeated Enter, slow network).
(() => {
  const busy = new WeakSet();
  const origFetch = window.fetch.bind(window);
  let inFlight = 0;
  const waiting = [];
  window.fetch = (...args) => {
    inFlight++;
    const done = () => {
      inFlight--;
      if (inFlight === 0) { while (waiting.length) waiting.shift()(); }
    };
    let p;
    try { p = origFetch(...args); } catch (err) { done(); throw err; }
    return p.then((r) => { done(); return r; }, (err) => { done(); throw err; });
  };
  const releaseWhenIdle = (form) => {
    // Let the submit handler start its request first, then release once all requests settle.
    setTimeout(() => {
      if (inFlight === 0) busy.delete(form);
      else waiting.push(() => releaseWhenIdle(form));
    }, 0);
  };
  document.addEventListener("submit", (e) => {
    const form = e.target;
    if (!(form instanceof HTMLFormElement)) return;
    if (busy.has(form)) {
      e.preventDefault();
      e.stopImmediatePropagation();
      return;
    }
    busy.add(form);
    releaseWhenIdle(form);
  }, true);
})();

boot();


function parseDeepLinkWO() {
  try {
    const q = new URLSearchParams(window.location.search).get("wo");
    if (q && Number(q) > 0) return Number(q);
    const m = (window.location.hash || "").match(/^#wo-(\d+)$/);
    if (m) return Number(m[1]);
  } catch {}
  return null;
}

function assigneeName(id) {
  if (!id) return "Unassigned";
  const u = (state.assignees || state.users || []).find((x) => x.id === id);
  return u ? u.username : "User #" + id;
}

function storagePanel() {
  const info = state.storageInfo || {};
  const subs = info.subfolders || {};
  return `<div class="stack">
    <p class="muted">Drop bulk CSV/JSON assets, equipment pictures, floorplans, or PDF manuals into the single clean <code>Imports\</code> folder below.</p>
    <div class="storage-path-box">${esc(info.imports_dir || "./data/Imports")}</div>
    <div class="toolbar">
      <button class="btn primary" type="button" data-open-imports="1">📂 Open Imports Folder</button>
    </div>
    <div class="muted" style="font-size:12px">
      Subfolders: <code>Assets</code> · <code>Pictures</code> · <code>Floorplans</code> · <code>Manuals</code>
      ${subs.assets ? ` (Data dir: <code>${esc(info.data_dir || "")}</code>)` : ""}
    </div>
  </div>`;
}

async function openImportsFolder() {
  try {
    const res = await api("/api/storage/open-imports", { method: "POST", body: "{}" });
    state.error = "";
    state.flash = res.message || ("Imports folder: " + (res.path || ""));
    render();
  } catch (err) {
    state.error = err.message || "Could not open Imports folder";
    render();
  }
}

function formatKPISummary() {
  const a = state.analytics || {};
  return [
    (state.org || "Open-CMMS") + " — KPI Report",
    "Open Work Orders: " + (a.open_work_orders ?? 0),
    "PM Compliance: " + (a.pm_compliance_pct ?? 0) + "%",
    "Avg MTBF: " + (a.avg_mtbf_days ?? 0) + " Days",
    "PM vs Reactive: " + (a.pm_vs_reactive_ratio || "0 : 0"),
    "Cost per Asset: $" + (a.cost_per_asset ?? 0),
    "Generated: " + new Date().toLocaleString(),
  ].join("\n");
}

async function copyTextFallback(text) {
  if (navigator.clipboard && navigator.clipboard.writeText) {
    await navigator.clipboard.writeText(text);
    return;
  }
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.style.position = "fixed";
  ta.style.opacity = "0";
  document.body.appendChild(ta);
  ta.select();
  document.execCommand("copy");
  document.body.removeChild(ta);
}

async function handleKPIShare(action) {
  state.kpiShareOpen = false;
  const summary = formatKPISummary();
  if (action === "email") {
    const subject = encodeURIComponent((state.org || "Open-CMMS") + " KPI Report");
    const body = encodeURIComponent(summary);
    window.location.href = "mailto:?subject=" + subject + "&body=" + body;
    state.flash = "Opened email draft with KPI summary.";
    render();
    return;
  }
  if (action === "copy") {
    try {
      await copyTextFallback(summary);
      state.error = "";
      state.flash = "KPI summary copied to clipboard.";
    } catch (err) {
      state.error = "Clipboard copy failed: " + err.message;
    }
    render();
    return;
  }
  if (action === "pdf") {
    render();
    openPrint("/api/print/kpis?range=" + encodeURIComponent(state.prefs.chartRange || "1M"));
    return;
  }
  if (action === "teams") {
    try {
      const res = await api("/api/integrations/messaging/share-kpi", { method: "POST", body: "{}" });
      const sent = (res.results || []).filter((r) => r.ok).map((r) => r.provider).join(", ");
      state.error = "";
      state.flash = "KPI summary sent via Team Messaging (" + (sent || "ok") + ").";
    } catch (err) {
      state.error = err.message || "Could not send KPI summary to Team Messaging.";
    }
    render();
    return;
  }
  if (action === "native") {
    if (navigator.share) {
      try {
        await navigator.share({ title: (state.org || "Open-CMMS") + " KPI Report", text: summary });
        state.flash = "Shared KPI summary via Windows Share Sheet.";
      } catch (err) {
        if (err && err.name !== "AbortError") state.error = err.message;
      }
    } else {
      try { await copyTextFallback(summary); } catch {}
      state.flash = "Windows Share Sheet is available in Edge/Chrome on Windows — KPI summary copied to clipboard instead.";
    }
    render();
  }
}

async function saveUserHandle(userId, field, value) {
  const user = (state.users || []).find((u) => u.id === userId);
  if (!user) return;
  try {
    await api("/api/users/" + userId, {
      method: "PUT",
      body: JSON.stringify({ role: user.role, permissions: user.permissions, [field]: value }),
    });
    state.error = "";
    state.flash = "Updated " + user.username + " messaging handle.";
    await refresh();
    render();
  } catch (err) {
    state.error = err.message;
    render();
  }
}

function teamMessagingPanel() {
  const c = state.messagingCfg || {};
  return `<form id="teamMessagingForm" class="stack">
    <p class="muted">Automatically push Work Orders to Microsoft Teams, Slack, and/or Notion when created or assigned, tagging the technician with a direct clickable link to the Work Order.</p>
    <div class="toolbar">
      <label class="check-inline"><input type="checkbox" name="auto_push_wo" ${c.auto_push_wo !== false ? "checked" : ""}> Auto-push on Work Order create / assign</label>
    </div>
    <label>App Base URL (for clickable Work Order links) <input name="app_base_url" value="${esc(c.app_base_url || "")}" placeholder="http://127.0.0.1:8080"></label>
    <div class="messaging-grid">
      <div class="provider-card">
        <div class="provider-head">
          <span>Microsoft Teams</span>
          <span class="provider-badge ${c.teams_enabled ? "on" : ""}">${c.teams_enabled ? "Enabled" : "Off"}</span>
        </div>
        <label class="check-inline"><input type="checkbox" name="teams_enabled" ${c.teams_enabled ? "checked" : ""}> Enable Microsoft Teams</label>
        <label>Teams Workflow / Power Automate Webhook URL <input name="teams_webhook_url" value="${esc(c.teams_webhook_url || "")}" placeholder="https://prod-xx.westus.logic.azure.com/..."></label>
        <span class="muted" style="font-size:12px">Sends Adaptive Card mentioning technician's Teams Email + Open Work Order button.</span>
      </div>
      <div class="provider-card">
        <div class="provider-head">
          <span>Slack</span>
          <span class="provider-badge ${c.slack_enabled ? "on" : ""}">${c.slack_enabled ? "Enabled" : "Off"}</span>
        </div>
        <label class="check-inline"><input type="checkbox" name="slack_enabled" ${c.slack_enabled ? "checked" : ""}> Enable Slack</label>
        <label>Slack Incoming Webhook URL <input name="slack_webhook_url" value="${esc(c.slack_webhook_url || "")}" placeholder="https://hooks.slack.com/services/..."></label>
        <span class="muted" style="font-size:12px">Sends Block Kit message mentioning technician's Slack Handle + clickable link.</span>
      </div>
      <div class="provider-card">
        <div class="provider-head">
          <span>Notion</span>
          <span class="provider-badge ${c.notion_enabled ? "on" : ""}">${c.notion_enabled ? "Enabled" : "Off"}</span>
        </div>
        <label class="check-inline"><input type="checkbox" name="notion_enabled" ${c.notion_enabled ? "checked" : ""}> Enable Notion</label>
        <label>Notion Integration Token ${c.has_notion_token ? "(saved)" : ""} <input name="notion_token" type="password" placeholder="${c.has_notion_token ? "Leave blank to keep saved token" : "ntn_... / secret_..."}"></label>
        <label>Notion Database ID <input name="notion_database_id" value="${esc(c.notion_database_id || "")}" placeholder="32-char Notion database ID"></label>
        <span class="muted" style="font-size:12px">Creates a Notion Work Order page with Status, Priority, Asset, Tech, and direct link.</span>
      </div>
    </div>
    <div class="toolbar">
      <button class="btn primary" type="submit">Save Team Messaging Settings</button>
      <button class="btn" id="testMessagingBtn" type="button">Send Test</button>
    </div>
  </form>`;
}

async function saveMessagingSettings(e) {
  e.preventDefault();
  const f = e.target;
  try {
    await api("/api/integrations/messaging", {
      method: "PUT",
      body: JSON.stringify({
        auto_push_wo: f.auto_push_wo.checked,
        app_base_url: f.app_base_url.value,
        teams_enabled: f.teams_enabled.checked,
        teams_webhook_url: f.teams_webhook_url.value,
        slack_enabled: f.slack_enabled.checked,
        slack_webhook_url: f.slack_webhook_url.value,
        notion_enabled: f.notion_enabled.checked,
        notion_token: f.notion_token.value,
        notion_database_id: f.notion_database_id.value,
      }),
    });
    state.error = "";
    state.flash = "Team Messaging settings saved.";
    await refresh();
    render();
  } catch (err) {
    state.error = err.message;
    render();
  }
}

async function testMessaging(provider) {
  try {
    const res = await api("/api/integrations/messaging/test", { method: "POST", body: JSON.stringify({ provider }) });
    const summary = (res.results || []).map((r) => r.provider + ": " + (r.ok ? "OK" : r.error)).join(" · ");
    state.error = "";
    state.flash = "Test notification sent (" + summary + ").";
  } catch (err) {
    state.error = err.message || "Test notification failed.";
  }
  render();
}

async function apiMultipart(path, formData) {
  const res = await fetch(path, { method: "POST", body: formData, credentials: "same-origin" });
  const text = await res.text();
  let data = {};
  try { data = text ? JSON.parse(text) : {}; } catch { data = { error: text }; }
  if (!res.ok) throw new Error(data.error || res.statusText || "request failed");
  return data;
}

function bindImportCenter() {
  const sel = document.getElementById("importEntitySelect");
  if (sel) sel.onchange = () => { state.importEntity = sel.value; };
  const input = document.getElementById("importFileInput");
  const previewBtn = document.getElementById("importBulkPreviewBtn");
  const commitBtn = document.getElementById("importBulkCommitBtn");
  async function runImport(commit) {
    if (!input || !input.files || !input.files.length) {
      state.error = "Choose one or more files first.";
      render();
      return;
    }
    const fd = new FormData();
    Array.from(input.files).forEach((f) => fd.append("files", f));
    fd.append("entity", state.importEntity || "people");
    if (commit) fd.append("commit", "true");
    try {
      const res = await apiMultipart("/api/import/bulk", fd);
      state.error = "";
      const first = (res.files || [])[0];
      state.importPreview = first || res;
      state.flash = commit
        ? ("Import committed for " + (res.count || 0) + " file(s).")
        : ("Dry-run ready for " + (res.count || 0) + " file(s). Review create/update/skip/warn counts.");
      if (commit) await refresh();
      render();
    } catch (err) {
      state.error = err.message || "Import failed";
      render();
    }
  }
  if (previewBtn) previewBtn.onclick = () => runImport(false);
  if (commitBtn) commitBtn.onclick = () => runImport(true);
  if (input) input.onchange = () => { /* wait for dry-run click */ };
}

function bindDirectorySync() {
  const sel = document.getElementById("directorySourceSelect");
  if (sel) sel.onchange = () => { state.directorySource = sel.value; };
  const demoBtn = document.getElementById("directoryDemoBtn");
  if (demoBtn) demoBtn.onclick = async () => {
    try {
      const src = state.directorySource || "ldap";
      const res = await api("/api/directory/demo", { method: "POST", body: JSON.stringify({ source: src }) });
      state.flash = "Pulled " + (res.count || 0) + " demo " + src + " people (offline simulation).";
      state.error = "";
      state.directoryPreview = null;
      render();
    } catch (err) { state.error = err.message; render(); }
  };
  const previewBtn = document.getElementById("directoryPreviewBtn");
  if (previewBtn) previewBtn.onclick = async () => {
    try {
      const src = state.directorySource || "ldap";
      const prev = await api("/api/directory/sync/preview", { method: "POST", body: JSON.stringify({ source: src, demo: true, deactivate_missing: false }) });
      state.directoryPreview = prev;
      state.flash = "Directory dry-run ready.";
      state.error = "";
      render();
    } catch (err) { state.error = err.message; render(); }
  };
  const commitBtn = document.getElementById("directoryCommitBtn");
  if (commitBtn) commitBtn.onclick = async () => {
    try {
      const src = state.directorySource || "ldap";
      const res = await api("/api/directory/sync/commit", { method: "POST", body: JSON.stringify({ source: src, demo: true, deactivate_missing: false }) });
      state.directoryPreview = res.preview || state.directoryPreview;
      state.flash = "Master sync applied: +" + ((res.result && res.result.hired) || 0) + " hires, ~" + ((res.result && res.result.updated) || 0) + " updates, -" + ((res.result && res.result.deactivated) || 0) + " deactivated.";
      state.error = "";
      await refresh();
      render();
    } catch (err) { state.error = err.message; render(); }
  };
  const fileInput = document.getElementById("directoryFileInput");
  if (fileInput) fileInput.onchange = async () => {
    if (!fileInput.files || !fileInput.files[0]) return;
    const fd = new FormData();
    fd.append("file", fileInput.files[0]);
    fd.append("source", state.directorySource || "import");
    fd.append("deactivate_missing", "false");
    try {
      const prev = await apiMultipart("/api/directory/sync/preview", fd);
      state.directoryPreview = prev;
      state.flash = "HR/LDIF dry-run ready.";
      state.error = "";
      render();
    } catch (err) { state.error = err.message; render(); }
  };
}

function bindIndustrialDiscovery() {
  const demoBtn = document.getElementById("industrialDemoBtn");
  if (demoBtn) demoBtn.onclick = async () => {
    try {
      state.industrialScan = await api("/api/industrial/demo-scan", { method: "POST", body: "{}" });
      state.flash = "Demo Plant Scan ready (" + ((state.industrialScan.devices || []).length) + " devices).";
      state.error = "";
      render();
    } catch (err) { state.error = err.message; render(); }
  };
  const importBtn = document.getElementById("industrialImportBtn");
  if (importBtn) importBtn.onclick = async () => {
    try {
      const res = await api("/api/industrial/import", { method: "POST", body: JSON.stringify({ demo: true, devices: (state.industrialScan && state.industrialScan.devices) || [] }) });
      state.flash = "Imported industrial assets: +" + (res.created || 0) + " new, ~" + (res.updated || 0) + " updated, meters " + (res.meters_created || 0);
      state.error = "";
      await refresh();
      render();
    } catch (err) { state.error = err.message; render(); }
  };
  const tagsBtn = document.getElementById("industrialTagsDemoBtn");
  if (tagsBtn) tagsBtn.onclick = async () => {
    try {
      const res = await api("/api/industrial/tags", { method: "POST", body: JSON.stringify({ demo: true }) });
      state.flash = "PLC tags imported: " + (res.tags || 0) + " tags / " + (res.meters_created || 0) + " meters.";
      state.error = "";
      await refresh();
      render();
    } catch (err) { state.error = err.message; render(); }
  };
  const probeForm = document.getElementById("industrialProbeForm");
  if (probeForm) probeForm.onsubmit = async (e) => {
    e.preventDefault();
    const fd = new FormData(probeForm);
    try {
      state.industrialScan = await api("/api/industrial/probe", { method: "POST", body: JSON.stringify({ host: fd.get("host"), protocol: fd.get("protocol") }) });
      state.flash = "Probe complete.";
      state.error = "";
      render();
    } catch (err) { state.error = err.message; render(); }
  };
}

function importCenterView() {
  const entities = ["people","payroll","vendors","assets","parts","locations","work_orders","pm","meters","categories"];
  const prev = state.importPreview;
  const preview = prev && prev.preview ? prev.preview : null;
  return `${panel(t("nav.import", "Import Center"), `<div class="stack import-center" data-testid="import-center">
    <p class="muted">${esc(t("sections.import_blurb", "1-button bulk import for CSV, TSV, JSON, YAML, XML, XLSX, vCard, LDIF, SOPs, manuals, pictures, floorplans, and PLC files. Files auto-sort into Imports/ folders with dry-run preview before commit."))}</p>
    <div class="toolbar">
      <label>${esc(t("filters.entity", "Entity"))}
        <select id="importEntitySelect">${entities.map((e) => `<option value="${e}" ${state.importEntity===e?"selected":""}>${esc(e)}</option>`).join("")}</select>
      </label>
      <label class="btn primary import-drop-label">${esc(t("actions.choose_files", "Choose / Drop Files"))}
        <input id="importFileInput" type="file" multiple accept=".csv,.tsv,.txt,.json,.yaml,.yml,.xml,.xlsx,.vcf,.vcard,.ldif,.pdf,.docx,.doc,.md,.rtf,.png,.jpg,.jpeg,.webp,.gif,.bmp,.svg,.dxf,.dwg,.glb,.gltf,.obj,.stl,.l5x,.eds" hidden>
      </label>
      <button class="btn" type="button" id="importBulkPreviewBtn">${esc(t("actions.dry_run", "Dry-Run Preview"))}</button>
      <button class="btn primary" type="button" id="importBulkCommitBtn">${esc(t("actions.commit_import", "Commit Import"))}</button>
    </div>
    <div class="toolbar wrap">
      ${entities.map((e) => `<a class="btn small" href="/api/import/template?entity=${encodeURIComponent(e)}&format=csv">${esc(e)} CSV</a>`).join("")}
    </div>
    ${preview ? `<div class="import-preview" data-testid="import-preview">
      <div class="toolbar"><strong>${esc(preview.entity || "")}</strong>
        <span class="status-badge ok">+${preview.create_count||0}</span>
        <span class="status-badge warn">~${preview.update_count||0}</span>
        <span class="status-badge">skip ${preview.skip_count||0}</span>
        <span class="status-badge danger">!${preview.warn_count||0}</span>
      </div>
      <table class="data-table"><thead><tr><th>#</th><th>Action</th><th>Key</th><th>Message</th></tr></thead>
      <tbody>${(preview.rows||[]).slice(0,50).map((r)=>`<tr><td>${r.index}</td><td>${esc(r.action)}</td><td>${esc(r.key||"")}</td><td>${esc(r.message||"")}</td></tr>`).join("")}</tbody></table>
    </div>` : `<p class="muted">${esc(t("sections.import_empty", "Drop vendor lists, payroll/HR rosters, directories, assets, parts, or SOPs — then dry-run before committing."))}</p>`}
  </div>`)}
  ${panel(t("sections.directory_sync", "Master Directory / HR Sync"), directorySyncPanel())}`;
}

function directorySyncPanel() {
  const src = state.directorySource || "ldap";
  const prev = state.directoryPreview;
  const sources = [
    ["ldap","Active Directory / LDAP"],
    ["entra","Microsoft Entra ID / Graph"],
    ["slack","Slack Workspace"],
    ["notion","Notion Workspace"],
    ["unifi","UniFi Access Users"],
  ];
  return `<div class="stack" data-testid="directory-sync">
    <p class="muted">${esc(t("sections.directory_blurb", "1-button hire/fire sync from AD/LDAP, Entra, Slack, Notion, UniFi Access, SCIM, or a master HR file. Dry-run first. Terminations deactivate login — never hard-delete. Last Admin is protected."))}</p>
    <div class="toolbar">
      <label>Source <select id="directorySourceSelect">${sources.map(([v,l])=>`<option value="${v}" ${src===v?"selected":""}>${esc(l)}</option>`).join("")}</select></label>
      <button class="btn primary" type="button" id="directoryDemoBtn">${esc(t("actions.demo_directory", "Demo / Offline Pull"))}</button>
      <button class="btn" type="button" id="directoryPreviewBtn">${esc(t("actions.sync_preview", "Dry-Run Diff"))}</button>
      <button class="btn primary" type="button" id="directoryCommitBtn">${esc(t("actions.sync_commit", "Sync as Master"))}</button>
      <label class="btn">${esc(t("actions.upload_hr", "Upload HR/LDIF"))}<input id="directoryFileInput" type="file" accept=".csv,.xlsx,.json,.yaml,.yml,.ldif,.vcf" hidden></label>
    </div>
    ${prev ? `<div class="directory-preview" data-testid="directory-preview">
      <div class="toolbar">
        <span class="status-badge ok">+ New Hires ${prev.hire_count||0}</span>
        <span class="status-badge warn">~ Updated ${prev.update_count||0}</span>
        <span class="status-badge danger">- Deactivated ${prev.deactivate_count||0}</span>
        <span class="status-badge">Protected Admins ${prev.protected_count||0}</span>
      </div>
      <table class="data-table"><thead><tr><th>Action</th><th>Person</th><th>Matched</th><th>Message</th></tr></thead>
      <tbody>${[]
        .concat((prev.hires||[]).map((d)=>({...d,_k:"hire"})))
        .concat((prev.updates||[]).map((d)=>({...d,_k:"update"})))
        .concat((prev.deactivations||[]).map((d)=>({...d,_k:"deactivate"})))
        .concat((prev.protected_admins||[]).map((d)=>({...d,_k:"protect"})))
        .slice(0,40)
        .map((d)=>`<tr><td>${esc(d.action||d._k)}</td><td>${esc((d.person&& (d.person.display_name||d.person.username||d.person.email))||"")}</td><td>${esc(d.matched||"")}</td><td>${esc(d.message||"")}</td></tr>`).join("")}</tbody></table>
    </div>` : `<p class="muted">Run Demo Pull then Dry-Run Diff to preview hires, updates, and safe deactivations.</p>`}
  </div>`;
}

function industrialDiscoveryView() {
  const scan = state.industrialScan;
  return `${panel(t("nav.industrial", "Industrial & Legacy Discovery"), `<div class="stack" data-testid="industrial-discovery">
    <p class="muted">${esc(t("sections.industrial_blurb", "Probe Modbus TCP (502), OPC-UA (4840), SNMP v1/v2c (161), and BACnet/IP (47808). Import PLC L5X/EDS/CSV tags. Demo Plant Scan simulates Allen-Bradley PLC, Modbus VFDs, BACnet AHUs, and SNMP UPS."))}</p>
    <div class="toolbar">
      <button class="btn primary" type="button" id="industrialDemoBtn">${esc(t("actions.demo_plant", "Demo Plant Scan"))}</button>
      ${scan && scan.devices && scan.devices.length ? `<button class="btn primary" type="button" id="industrialImportBtn">${esc(t("actions.import_plant", "Import Discovered Assets"))} (${scan.devices.length})</button>` : ""}
      <button class="btn" type="button" id="industrialTagsDemoBtn">${esc(t("actions.demo_tags", "Import Demo PLC Tags"))}</button>
    </div>
    <form id="industrialProbeForm" class="toolbar">
      <input name="host" placeholder="10.20.1.10" required>
      <select name="protocol">
        <option value="modbus_tcp">Modbus TCP</option>
        <option value="opcua">OPC-UA</option>
        <option value="snmp">SNMP</option>
        <option value="bacnet">BACnet/IP</option>
      </select>
      <button class="btn" type="submit">${esc(t("actions.probe", "Probe"))}</button>
    </form>
    ${scan ? `<table class="data-table"><thead><tr><th>Name</th><th>Protocol</th><th>IP</th><th>Class</th><th>Online</th></tr></thead>
      <tbody>${(scan.devices||[]).map((d)=>`<tr><td>${esc(d.name)}</td><td>${esc(d.protocol)}</td><td>${esc(d.ip||"")}</td><td>${esc(d.equipment_class||d.kind||"")}</td><td>${d.online?"✓":"—"}</td></tr>`).join("")}</tbody></table>` : ""}
  </div>`)}`;
}

function unifiPanel() {
  const info = state.unifiInfo || {};
  const cfg = info.config || {};
  const scan = state.unifiScan;
  const isAdmin = state.user.role === "Admin";
  return `<div class="stack">
    <p class="muted">1-click discovery for local Ubiquiti UniFi OS controllers: imports Network (racks, gateways, switches, APs), Protect (cameras + snapshot links), and Access (keypad + face & narrow face-scan door readers), with automatic deduped offline Work Orders.</p>
    ${isAdmin ? `<form id="unifiConfigForm" class="stack">
      <div class="grid-2">
        <label>UniFi Controller IP / URL <input name="url" value="${esc(cfg.url || "")}" placeholder="https://192.168.1.1"></label>
        <label>UniFi API Key ${cfg.has_api_key ? "(saved)" : ""} <input name="api_key" type="password" placeholder="${cfg.has_api_key ? "Leave blank to keep saved key" : "Paste UniFi X-API-KEY"}"></label>
      </div>
      <div class="toolbar">
        <label class="check-inline"><input type="checkbox" name="insecure_tls" ${cfg.insecure_tls !== false ? "checked" : ""}> Allow self-signed LAN TLS</label>
        <label class="check-inline"><input type="checkbox" name="auto_wo_offline" ${cfg.auto_wo_offline !== false ? "checked" : ""}> Auto-open deduped Work Order when UniFi asset drops offline</label>
        <button class="btn" type="submit">Save UniFi Settings</button>
      </div>
    </form>` : ""}
    <div class="toolbar">
      <button class="btn" id="unifiScanBtn" type="button">🔍 Scan Live Controller</button>
      <button class="btn primary" id="unifiDemoScanBtn" type="button">📡 Try Demo Campus Scan</button>
      ${scan && scan.devices && scan.devices.length ? `<button class="btn primary" id="unifiImportBtn" type="button">⚡ Import Discovered Assets (${scan.devices.length})</button>` : ""}
      <button class="btn" id="unifiHealthBtn" type="button">🩺 Run Health Check</button>
      <button class="btn" id="unifiTestOfflineBtn" type="button">🚨 Test Offline Auto-WO</button>
      <span class="muted" style="font-size:12px">Imported UniFi assets: <strong>${info.imported_count || 0}</strong></span>
    </div>
    ${scan && scan.warnings && scan.warnings.length ? `<div class="error">${esc(scan.warnings.join(" | "))}</div>` : ""}
    ${scan && scan.devices && scan.devices.length ? table(
      ["Suite", "Device", "Type / Model", "Location", "IP / MAC", "Status"],
      scan.devices.map((d) => [
        `<span class="unifi-suite-badge ${esc(d.suite)}">${esc(d.suite)}</span>`,
        esc(d.name) + (d.snapshot_url ? ` <span class="muted" style="font-size:11px">(Snapshot)</span>` : ""),
        esc(d.model || d.kind),
        esc((d.building || "") + (d.room ? " → " + d.room : "")),
        esc([d.ip, d.mac].filter(Boolean).join(" · ")),
        pill(d.online ? "operational" : "down"),
      ])
    ) : ""}
  </div>`;
}

async function saveUniFiSettings(e) {
  e.preventDefault();
  const f = e.target;
  try {
    await api("/api/integrations/unifi", {
      method: "PUT",
      body: JSON.stringify({
        url: f.url.value,
        api_key: f.api_key.value,
        insecure_tls: f.insecure_tls.checked,
        auto_wo_offline: f.auto_wo_offline.checked,
        enabled: true,
      }),
    });
    state.error = "";
    state.flash = "UniFi settings saved.";
    await refresh();
    render();
  } catch (err) {
    state.error = err.message;
    render();
  }
}

async function scanUniFiController() {
  try {
    const res = await api("/api/integrations/unifi/scan", { method: "POST", body: "{}" });
    state.unifiScan = res;
    state.error = "";
    state.flash = "Controller scan returned " + ((res.devices || []).length) + " device(s).";
    render();
  } catch (err) {
    state.error = err.message;
    render();
  }
}

async function demoScanUniFi() {
  try {
    const res = await api("/api/integrations/unifi/demo-scan", { method: "POST", body: "{}" });
    state.unifiScan = res;
    state.error = "";
    state.flash = "Demo Campus Scan found " + ((res.devices || []).length) + " UniFi Network, Protect, and Access devices. Click Import Discovered Assets to populate.";
    render();
  } catch (err) {
    state.error = err.message;
    render();
  }
}

async function importUniFiDevices() {
  try {
    const devices = (state.unifiScan && state.unifiScan.devices) ? state.unifiScan.devices : [];
    const res = await api("/api/integrations/unifi/import", {
      method: "POST",
      body: JSON.stringify({ demo: devices.length === 0, devices }),
    });
    state.error = "";
    state.flash = "Imported " + (res.total || 0) + " UniFi assets (" + (res.created || 0) + " created, " + (res.updated || 0) + " updated, " + (res.locations_created || 0) + " locations added).";
    await refresh();
    render();
  } catch (err) {
    state.error = err.message;
    render();
  }
}

async function runUniFiHealthCheck(simulateOffline) {
  try {
    const res = await api("/api/integrations/unifi/health-check", {
      method: "POST",
      body: JSON.stringify({ simulate_offline_first: !!simulateOffline }),
    });
    state.error = "";
    state.flash = "UniFi Health Check: checked " + (res.checked || 0) + " · offline " + (res.offline || 0) + " · WOs opened " + (res.work_orders_opened || 0) + " · deduped " + (res.work_orders_deduped || 0) + ".";
    await refresh();
    render();
  } catch (err) {
    state.error = err.message;
    render();
  }
}

async function loadLoginHint() {
  try {
    const res = await fetch("/api/auth/login-hint", { credentials: "same-origin" });
    const data = await res.json().catch(() => ({}));
    state.showDefaultLoginHint = !!data.show_default_login_hint;
  } catch {
    state.showDefaultLoginHint = false;
  }
}
