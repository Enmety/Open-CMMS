// Modular BCP 47 i18n engine for Open-CMMS
(function () {
  const STORAGE_KEY = "cmms_lang";
  const CUSTOM_KEY = "cmms_custom_locales";
  const state = {
    code: "en-US",
    locales: [],
    dicts: {},
    ready: false,
    onChange: null,
  };

  function getCustomLocales() {
    try { return JSON.parse(localStorage.getItem(CUSTOM_KEY) || "{}"); }
    catch { return {}; }
  }
  function saveCustomLocales(map) {
    try { localStorage.setItem(CUSTOM_KEY, JSON.stringify(map)); } catch {}
  }

  function initialCode() {
    try {
      const qs = new URLSearchParams(window.location.search).get("lang");
      if (qs && /^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$/.test(qs)) {
        localStorage.setItem(STORAGE_KEY, qs);
        return qs;
      }
    } catch {}
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved) return saved;
    } catch {}
    return "en-US";
  }

  async function fetchDict(code) {
    if (state.dicts[code]) return state.dicts[code];
    const custom = getCustomLocales();
    if (custom[code]) {
      state.dicts[code] = custom[code];
      return custom[code];
    }
    const res = await fetch("/api/locales/" + encodeURIComponent(code) + ".json", { credentials: "same-origin" });
    if (!res.ok) throw new Error("Locale not found: " + code);
    const data = await res.json();
    state.dicts[code] = data;
    return data;
  }

  function applyDocumentLang(code, dict) {
    const dir = (dict && dict._meta && dict._meta.dir === "rtl") || /^ar(?:-|$)/i.test(code) ? "rtl" : "ltr";
    document.documentElement.lang = code;
    document.documentElement.dir = dir;
  }

  async function init(onChange) {
    state.onChange = onChange || null;
    try {
      const res = await fetch("/api/locales", { credentials: "same-origin" });
      if (res.ok) state.locales = await res.json();
    } catch {}
    // Merge custom locales into list
    const custom = getCustomLocales();
    for (const [code, doc] of Object.entries(custom)) {
      if (!state.locales.some((l) => l.code === code)) {
        state.locales.push({
          code,
          name: (doc._meta && doc._meta.name) || code,
          dir: (doc._meta && doc._meta.dir) || "ltr",
        });
      }
    }
    try { await fetchDict("en-US"); } catch {}
    const target = initialCode();
    try {
      const d = await fetchDict(target);
      state.code = target;
      applyDocumentLang(target, d);
    } catch {
      state.code = "en-US";
      applyDocumentLang("en-US", state.dicts["en-US"]);
    }
    state.ready = true;
  }

  async function setLanguage(code) {
    if (!code) return;
    const dict = await fetchDict(code);
    state.code = code;
    try { localStorage.setItem(STORAGE_KEY, code); } catch {}
    applyDocumentLang(code, dict);
    if (typeof state.onChange === "function") state.onChange(code);
  }

  async function importLocalePack(file) {
    const raw = await file.text();
    const doc = JSON.parse(raw);
    const code = (doc._meta && doc._meta.code) || file.name.replace(/\.json$/i, "");
    if (!/^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$/.test(code)) {
      throw new Error("Invalid BCP 47 locale code (e.g. es-MX, fr-FR)");
    }
    const name = (doc._meta && doc._meta.name) || code;
    const dir = (doc._meta && doc._meta.dir === "rtl") ? "rtl" : "ltr";
    doc._meta = { code, name, dir };
    const custom = getCustomLocales();
    custom[code] = doc;
    saveCustomLocales(custom);
    state.dicts[code] = doc;
    if (!state.locales.some((l) => l.code === code)) {
      state.locales.push({ code, name, dir });
    }
    await setLanguage(code);
    return { code, name };
  }

  function lookup(dict, key) {
    if (!dict || !key) return undefined;
    const parts = key.split(".");
    let cur = dict;
    for (const p of parts) {
      if (cur && typeof cur === "object" && p in cur) cur = cur[p];
      else return undefined;
    }
    return typeof cur === "string" ? cur : undefined;
  }

  function t(key, fallback) {
    const val = lookup(state.dicts[state.code], key);
    if (val !== undefined) return val;
    const en = lookup(state.dicts["en-US"], key);
    if (en !== undefined) return en;
    return fallback !== undefined ? fallback : key;
  }

  function optionsHtml() {
    const list = state.locales.length ? state.locales : [{ code: "en-US", name: "English (US)" }];
    return list.map((l) => {
      const sel = l.code === state.code ? " selected" : "";
      const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
      return `<option value="${esc(l.code)}"${sel}>${esc(l.name)} (${esc(l.code)})</option>`;
    }).join("");
  }

  window.CMMSI18n = {
    init,
    setLanguage,
    importLocalePack,
    t,
    optionsHtml,
    get code() { return state.code; },
    get locales() { return state.locales; },
  };
})();
