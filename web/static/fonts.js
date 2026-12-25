// Custom Font Import (.woff2, .ttf, .otf) with IndexedDB persistence
(function () {
  const DB_NAME = "cmms_custom_fonts";
  const STORE_NAME = "fonts";
  const META_KEY = "cmms_custom_font_name";
  const STYLE_ID = "cmmsCustomFontStyle";
  let currentFontName = "";

  function openDB() {
    return new Promise((resolve, reject) => {
      if (!window.indexedDB) return reject(new Error("IndexedDB unavailable"));
      const req = indexedDB.open(DB_NAME, 1);
      req.onupgradeneeded = () => {
        const db = req.result;
        if (!db.objectStoreNames.contains(STORE_NAME)) db.createObjectStore(STORE_NAME);
      };
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => reject(req.error);
    });
  }

  async function idbGet(key) {
    try {
      const db = await openDB();
      return await new Promise((resolve, reject) => {
        const tx = db.transaction(STORE_NAME, "readonly");
        const r = tx.objectStore(STORE_NAME).get(key);
        r.onsuccess = () => resolve(r.result || null);
        r.onerror = () => reject(r.error);
      });
    } catch { return null; }
  }

  async function idbPut(key, val) {
    try {
      const db = await openDB();
      await new Promise((resolve, reject) => {
        const tx = db.transaction(STORE_NAME, "readwrite");
        tx.objectStore(STORE_NAME).put(val, key);
        tx.oncomplete = () => resolve();
        tx.onerror = () => reject(tx.error);
      });
      return true;
    } catch { return false; }
  }

  async function idbDel(key) {
    try {
      const db = await openDB();
      await new Promise((resolve, reject) => {
        const tx = db.transaction(STORE_NAME, "readwrite");
        tx.objectStore(STORE_NAME).delete(key);
        tx.oncomplete = () => resolve();
        tx.onerror = () => reject(tx.error);
      });
    } catch {}
  }

  function formatForName(filename) {
    const lower = String(filename || "").toLowerCase();
    if (lower.endsWith(".woff2")) return "woff2";
    if (lower.endsWith(".otf")) return "opentype";
    return "truetype";
  }

  function applyFontDataUrl(dataUrl, name) {
    let style = document.getElementById(STYLE_ID);
    if (!style) {
      style = document.createElement("style");
      style.id = STYLE_ID;
      document.head.appendChild(style);
    }
    const fmt = formatForName(name);
    style.textContent = `@font-face { font-family: 'CMMSCustomFont'; src: url('${dataUrl}') format('${fmt}'); font-display: swap; }
body, button, input, select, textarea { font-family: 'CMMSCustomFont', "Segoe UI", "Trebuchet MS", sans-serif !important; }`;
    currentFontName = name || "Custom Font";
    try { localStorage.setItem(META_KEY, currentFontName); } catch {}
  }

  function readAsDataURL(file) {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => resolve(String(reader.result || ""));
      reader.onerror = () => reject(reader.error || new Error("Read failed"));
      reader.readAsDataURL(file);
    });
  }

  async function importFontFile(file) {
    if (!file) throw new Error("No font file selected");
    if (!/\.(woff2|ttf|otf)$/i.test(file.name)) {
      throw new Error("Font must be .woff2, .ttf, or .otf");
    }
    const dataUrl = await readAsDataURL(file);
    applyFontDataUrl(dataUrl, file.name);
    await idbPut("active", { name: file.name, dataUrl });
    return file.name;
  }

  async function resetFont() {
    const style = document.getElementById(STYLE_ID);
    if (style) style.remove();
    currentFontName = "";
    try { localStorage.removeItem(META_KEY); } catch {}
    await idbDel("active");
  }

  async function init() {
    try {
      currentFontName = localStorage.getItem(META_KEY) || "";
      const saved = await idbGet("active");
      if (saved && saved.dataUrl) {
        applyFontDataUrl(saved.dataUrl, saved.name);
      }
    } catch {}
  }

  window.CMMSFonts = {
    init,
    importFontFile,
    resetFont,
    get currentName() { return currentFontName; },
  };
})();
