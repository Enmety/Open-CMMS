// WoW-Style 4-Tier Hover Tooltip Engine for Open-CMMS
(function () {
  let tipEl = null;
  let activeTarget = null;
  let getStateFn = () => ({ assets: [], workOrders: [], pms: [], locations: [], fields: [] });

  function t(key, fallback) {
    return window.CMMSI18n ? window.CMMSI18n.t(key, fallback) : (fallback || key);
  }
  function esc(v) {
    return String(v == null ? "" : v).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  }
  function ensureEl() {
    if (!tipEl) {
      tipEl = document.createElement("div");
      tipEl.id = "wowTooltip";
      tipEl.className = "wow-tooltip";
      tipEl.setAttribute("role", "tooltip");
      tipEl.hidden = true;
      document.body.appendChild(tipEl);
    }
    return tipEl;
  }

  function positionAt(clientX, clientY) {
    const el = ensureEl();
    const pad = 14;
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    el.style.left = "0px";
    el.style.top = "0px";
    const rect = el.getBoundingClientRect();
    let x = clientX + pad;
    let y = clientY + pad;
    if (x + rect.width > vw - 8) x = Math.max(8, clientX - rect.width - pad);
    if (y + rect.height > vh - 8) y = Math.max(8, clientY - rect.height - pad);
    el.style.left = Math.round(x) + "px";
    el.style.top = Math.round(y) + "px";
  }

  function showHtml(html, clientX, clientY) {
    const el = ensureEl();
    el.innerHTML = html;
    el.hidden = false;
    positionAt(clientX, clientY);
  }

  function hide() {
    activeTarget = null;
    if (tipEl) tipEl.hidden = true;
  }

  function statusClass(status) {
    const s = String(status || "").toLowerCase();
    if (s === "operational" || s === "done" || s === "approved") return "wow-ok";
    if (s === "down" || s === "critical" || s === "high") return "wow-danger";
    return "wow-warn";
  }

  function assetGearCardHtml(asset) {
    const st = getStateFn();
    const loc = (st.locations || []).find((l) => l.id === asset.location_id);
    const openWOs = (st.workOrders || []).filter((w) => w.asset_id === asset.id && w.status !== "done");
    const pms = (st.pms || []).filter((p) => p.asset_id === asset.id);
    const nextDue = pms.map((p) => p.next_due).filter(Boolean).sort()[0] || "";
    const cf = asset.custom_fields || {};
    const statPairs = [];
    if (asset.serial) statPairs.push([t("tips.gear_serial", "Serial"), asset.serial]);
    const preferredKeys = ["manufacturer", "model", "install_date", "voltage", "fuel", "capacity", "btu", "hp", "horsepower", "os"];
    const seen = new Set();
    for (const k of preferredKeys) {
      if (cf[k] !== undefined && cf[k] !== null && String(cf[k]).trim() !== "") {
        statPairs.push([k.replace(/_/g, " "), String(cf[k])]);
        seen.add(k);
      }
      if (statPairs.length >= 5) break;
    }
    if (statPairs.length < 5) {
      for (const [k, v] of Object.entries(cf)) {
        if (seen.has(k) || v === undefined || v === null || String(v).trim() === "") continue;
        statPairs.push([k.replace(/_/g, " "), String(v)]);
        if (statPairs.length >= 5) break;
      }
    }
    const statusLabel = t("status." + String(asset.status || "operational").toLowerCase(), asset.status || "Operational");
    const woBadge = openWOs.length
      ? `<span class="wow-badge wow-badge-wo">🔧 ${openWOs.length} ${esc(t("tips.gear_open_wo", "Open WOs"))}</span>`
      : `<span class="wow-badge wow-badge-muted">✓ ${esc(t("tips.gear_no_wo", "No open WOs"))}</span>`;
    const pmBadge = pms.length
      ? `<span class="wow-badge wow-badge-pm">📅 ${pms.length} ${esc(t("tips.gear_pm_sched", "Scheduled PMs"))}${nextDue ? " · " + esc(nextDue) : ""}</span>`
      : `<span class="wow-badge wow-badge-muted">📅 ${esc(t("tips.gear_no_pm", "No PMs"))}</span>`;

    return `<div class="wow-card wow-gear">
      <div class="wow-title ${statusClass(asset.status)}">${esc(asset.name)}</div>
      <div class="wow-sub">${esc(asset.kind || "Equipment")} · ${esc(statusLabel)}</div>
      <div class="wow-loc">${esc(t("tips.gear_location", "Location"))}: <strong>${esc(loc ? loc.name : "—")}</strong></div>
      ${statPairs.length ? `<div class="wow-stats">${statPairs.map(([k, v]) => `<div class="wow-stat"><span>${esc(k)}</span><strong>${esc(v)}</strong></div>`).join("")}</div>` : ""}
      <div class="wow-badges">${woBadge}${pmBadge}</div>
    </div>`;
  }

  function woPreviewCardHtml(wo) {
    const st = getStateFn();
    const asset = (st.assets || []).find((a) => a.id === wo.asset_id);
    const loc = asset ? (st.locations || []).find((l) => l.id === asset.location_id) : null;
    const cf = (asset && asset.custom_fields) || {};
    const topStat = [cf.manufacturer, cf.model, asset && asset.serial].filter(Boolean).slice(0, 2).join(" · ");
    const openOnAsset = asset ? (st.workOrders || []).filter((w) => w.asset_id === asset.id && w.status !== "done").length : 0;
    const pmOnAsset = asset ? (st.pms || []).filter((p) => p.asset_id === asset.id).length : 0;
    const prioLabel = t("status." + String(wo.priority || "normal").toLowerCase(), wo.priority || "Normal");
    const stLabel = t("status." + String(wo.status || "open").toLowerCase(), wo.status || "Open");
    return `<div class="wow-card wow-preview">
      <div class="wow-kicker">${esc(t("tips.gear_wo_preview", "Work Order · Asset Preview"))} · ${esc(wo.number || "")}</div>
      <div class="wow-title ${statusClass(wo.priority)}">${esc(wo.title)}</div>
      <div class="wow-sub">${esc(t("tips.gear_priority", "Priority"))}: ${esc(prioLabel)} · ${esc(stLabel)} · ${esc(wo.is_pm ? t("status.pm", "PM") : t("status.reactive", "Reactive"))}</div>
      ${asset ? `<div class="wow-linked">
        <div class="wow-linked-head ${statusClass(asset.status)}">⚙ ${esc(asset.name)}</div>
        <div class="wow-loc">${esc(asset.kind || "Asset")} · ${esc(loc ? loc.name : "—")}</div>
        ${topStat ? `<div class="wow-stat-line">${esc(topStat)}</div>` : ""}
        <div class="wow-badges">
          <span class="wow-badge wow-badge-wo">🔧 ${openOnAsset}</span>
          <span class="wow-badge wow-badge-pm">📅 ${pmOnAsset}</span>
        </div>
      </div>` : `<div class="wow-sub">${esc(t("tips.gear_linked_asset", "Linked Asset"))}: —</div>`}
    </div>`;
  }

  function inferInputHint(el) {
    const explicit = el.getAttribute("data-tip-input");
    if (explicit) return t(explicit, explicit);
    const name = (el.getAttribute("name") || el.id || "").toLowerCase();
    const type = (el.getAttribute("type") || "").toLowerCase();
    if (el.classList && el.classList.contains("dropzone")) return t("tips.inp_dropzone", "Drop an image file (.jpg, .png, .webp) or click to browse.");
    if (type === "date" || name.includes("date") || name.includes("due")) return t("tips.inp_date", "Format: YYYY-MM-DD (e.g. 2026-12-31).");
    if (name.includes("interval")) return t("tips.inp_interval", "Whole number of days between checkups (e.g. 30, 90, 365).");
    if (name.includes("serial")) return t("tips.inp_serial", "Manufacturer serial or tag number (letters & numbers).");
    if (name.includes("part")) return t("tips.inp_parts", "Comma-separated parts already on hand.");
    if (name.includes("facility") || name.includes("org")) return t("tips.inp_facility", "Display name for your home, shop, or facility.");
    if (name.includes("pass")) return t("tips.inp_passphrase", "Strong passphrase used to encrypt or decrypt backup files.");
    if (name === "name" && el.closest("#assetForm")) return t("tips.inp_asset_name", "Short clear machine name (e.g. 'Main Air Compressor').");
    if (name === "title" || name === "name") return t("tips.inp_title", "Short, clear summary (e.g. 'Replace furnace filter').");
    if (el.tagName === "TEXTAREA" || name.includes("note") || name.includes("desc") || name.includes("checklist")) return t("tips.inp_notes", "Plain-English instructions or observations.");
    if (el.placeholder) return el.placeholder;
    return t("tips.inp_generic", "Enter the requested value in plain text.");
  }

  function resolveTarget(node) {
    if (!node || node.nodeType !== 1) return null;
    // Tier 3: Asset gear card
    const assetEl = node.closest("[data-asset-tip]");
    if (assetEl) return { kind: "asset", el: assetEl, id: Number(assetEl.getAttribute("data-asset-tip")) };
    // Tier 4: Work order preview
    const woEl = node.closest("[data-wo-tip]");
    if (woEl) return { kind: "wo", el: woEl, id: Number(woEl.getAttribute("data-wo-tip")) };
    // Tier 1: System button / control
    const tipBtn = node.closest("[data-tip]");
    if (tipBtn) return { kind: "btn", el: tipBtn, key: tipBtn.getAttribute("data-tip") };
    // Tier 2: Input / open entry area
    const inputEl = node.closest("input:not([type=checkbox]):not([type=radio]):not([type=hidden]):not([type=range]):not([type=color]), textarea, .dropzone, [data-tip-input]");
    if (inputEl) return { kind: "input", el: inputEl };
    return null;
  }

  function renderResolved(res, x, y) {
    const st = getStateFn();
    if (res.kind === "asset") {
      const asset = (st.assets || []).find((a) => a.id === res.id);
      if (!asset) return hide();
      showHtml(assetGearCardHtml(asset), x, y);
      return;
    }
    if (res.kind === "wo") {
      const wo = (st.workOrders || []).find((w) => w.id === res.id);
      if (!wo) return hide();
      showHtml(woPreviewCardHtml(wo), x, y);
      return;
    }
    if (res.kind === "btn") {
      const text = t(res.key, res.key);
      const label = (res.el.getAttribute("data-tip-title") || res.el.textContent || "").trim().slice(0, 48);
      showHtml(`<div class="wow-card wow-sys">${label ? `<div class="wow-title wow-gold">${esc(label)}</div>` : ""}<div class="wow-body">${esc(text)}</div></div>`, x, y);
      return;
    }
    if (res.kind === "input") {
      const hint = inferInputHint(res.el);
      showHtml(`<div class="wow-card wow-input"><div class="wow-kicker">ⓘ Input Format</div><div class="wow-body">${esc(hint)}</div></div>`, x, y);
      return;
    }
  }

  function init(stateGetter) {
    if (typeof stateGetter === "function") getStateFn = stateGetter;
    document.addEventListener("mouseover", (e) => {
      const res = resolveTarget(e.target);
      if (!res) { hide(); return; }
      activeTarget = res.el;
      renderResolved(res, e.clientX, e.clientY);
    });
    document.addEventListener("mousemove", (e) => {
      if (tipEl && !tipEl.hidden && activeTarget) {
        positionAt(e.clientX, e.clientY);
      }
    });
    document.addEventListener("mouseout", (e) => {
      if (!activeTarget) return;
      if (!e.relatedTarget || !activeTarget.contains(e.relatedTarget)) {
        const next = resolveTarget(e.relatedTarget);
        if (!next) hide();
      }
    });
    document.addEventListener("scroll", hide, true);
    document.addEventListener("mousedown", hide, true);
  }

  function showAssetCard(asset, clientX, clientY) {
    if (!asset) return hide();
    activeTarget = document.body;
    showHtml(assetGearCardHtml(asset), clientX, clientY);
  }

  window.CMMSTooltips = { init, hide, showAssetCard, assetGearCardHtml, woPreviewCardHtml };
})();
