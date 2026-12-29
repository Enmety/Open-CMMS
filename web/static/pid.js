// Maintenance-only interactive P&ID module for Open-CMMS.
// Recorded states are logged manually by technicians; no live equipment control.
(function () {
  const local = {
    diagrams: [],
    activeDiagramId: null,
    diagramDetail: null,
    selectedCompId: null,
    compDetail: null,
    zoom: 1,
    placeMode: false,
    drawMode: false,
    drawTool: "pipe",
    drawStart: null,
    pendingPlace: null,
    showNewDiagram: false,
    editingComp: false,
    busy: false,
    error: "",
    flash: "",
  };

  function tr(key, fallback) {
    return window.CMMSI18n ? window.CMMSI18n.t(key, fallback) : fallback;
  }

  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function getApp() {
    return window.__CMMS_APP__ || {};
  }

  function canManage() {
    const app = getApp();
    const u = app.state && app.state.user;
    if (!u) return false;
    return u.role === "Admin" || !!(u.permissions && u.permissions.manage_work_orders);
  }

  async function reqJSON(url, opts) {
    const res = await fetch(url, opts || {});
    const text = await res.text();
    let data = null;
    try { data = text ? JSON.parse(text) : null; } catch { data = { error: text }; }
    if (!res.ok) throw new Error((data && data.error) || ("HTTP " + res.status));
    return data;
  }

  function stateLabel(st) {
    switch (st) {
      case "open": return tr("pid.state_open", "Open");
      case "closed": return tr("pid.state_closed", "Closed");
      case "throttled": return tr("pid.state_throttled", "Throttled");
      case "locked_out": return tr("pid.state_locked_out", "Locked Out");
      default: return st || tr("pid.state_open", "Open");
    }
  }

  function statePill(st) {
    const s = st || "open";
    return `<span class="pid-state-pill pid-st-${esc(s)}">${esc(stateLabel(s))}</span>`;
  }

  function parseCanvasShapes(raw) {
    if (!raw) return [];
    try {
      const parsed = JSON.parse(raw);
      return Array.isArray(parsed) ? parsed : [];
    } catch { return []; }
  }

  function renderShapesSVG(shapes) {
    return shapes.map((sh) => {
      if (sh.type === "pipe") {
        return `<line x1="${sh.x1}" y1="${sh.y1}" x2="${sh.x2}" y2="${sh.y2}" stroke="#3b82f6" stroke-width="6" stroke-linecap="round"/>`;
      }
      if (sh.type === "tank") {
        return `<g><rect x="${sh.x}" y="${sh.y}" width="${sh.w || 120}" height="${sh.h || 80}" rx="10" fill="rgba(59,130,246,0.12)" stroke="#2563eb" stroke-width="2.5"/><text x="${sh.x + (sh.w || 120) / 2}" y="${sh.y + (sh.h || 80) / 2 + 5}" text-anchor="middle" fill="currentColor" font-size="14" font-weight="600">${esc(sh.label || "Vessel")}</text></g>`;
      }
      if (sh.type === "label") {
        return `<text x="${sh.x}" y="${sh.y}" fill="currentColor" font-size="15" font-weight="700">${esc(sh.label || "")}</text>`;
      }
      return "";
    }).join("");
  }

  function markerIcon(kind) {
    if (kind === "pump") return "◎";
    if (kind === "tank") return "▭";
    if (kind === "instrument") return "◈";
    if (kind === "switch") return "⚡";
    if (kind === "door") return "▯";
    return "⋈";
  }

  async function loadDiagrams(keepActive) {
    local.diagrams = await reqJSON("/api/pid/diagrams");
    if (!keepActive || !local.diagrams.some((d) => d.id === local.activeDiagramId)) {
      local.activeDiagramId = local.diagrams.length ? local.diagrams[0].id : null;
    }
    if (local.activeDiagramId) {
      await loadDiagramDetail(local.activeDiagramId);
    } else {
      local.diagramDetail = null;
      local.selectedCompId = null;
      local.compDetail = null;
    }
  }

  async function loadDiagramDetail(id) {
    local.activeDiagramId = id;
    local.diagramDetail = await reqJSON("/api/pid/diagrams/" + id);
    if (local.selectedCompId) {
      const stillThere = (local.diagramDetail.components || []).some((c) => c.id === local.selectedCompId);
      if (stillThere) {
        await loadComponentDetail(local.selectedCompId);
      } else {
        local.selectedCompId = null;
        local.compDetail = null;
      }
    }
  }

  async function loadComponentDetail(compId) {
    local.selectedCompId = compId;
    local.compDetail = await reqJSON("/api/pid/components/" + compId);
  }

  function rerender() {
    const host = document.getElementById("pidRoot");
    if (!host) return;
    host.innerHTML = innerHtml();
    bindEvents(host);
    if (window.CMMSLOTO) {
      host.insertAdjacentHTML("beforeend", window.CMMSLOTO.renderSection());
      window.CMMSLOTO.bindSection(host);
    }
  }

  function innerHtml() {
    const app = getApp();
    const state = app.state || { locations: [], assets: [], workOrders: [], user: {} };
    const manage = canManage();
    const detail = local.diagramDetail;
    const d = detail ? detail.diagram : null;
    const comps = detail ? (detail.components || []) : [];
    const shapes = d ? parseCanvasShapes(d.canvas_json) : [];

    const diagramSelect = local.diagrams.length
      ? `<select id="pidDiagramSel" aria-label="${esc(tr("pid.select_diagram", "Select P&ID"))}">
          ${local.diagrams.map((item) => `<option value="${item.id}" ${item.id === local.activeDiagramId ? "selected" : ""}>${esc(item.name)}${item.system_area ? " — " + esc(item.system_area) : ""} (${item.component_count})</option>`).join("")}
        </select>`
      : `<span class="muted">${esc(tr("pid.no_diagrams", "No P&ID diagrams yet"))}</span>`;

    const newDiagramModal = local.showNewDiagram ? `
      <div class="panel pid-subcard">
        <h3>${esc(tr("pid.new_diagram", "Create P&ID Diagram"))}</h3>
        <form id="pidNewDiagramForm" class="pid-form-grid">
          <label>${esc(tr("pid.diagram_name", "Diagram Name"))} <input name="name" required placeholder="e.g. Chilled Water Loop"></label>
          <label>${esc(tr("pid.system_area", "System / Area"))} <input name="system_area" placeholder="e.g. Mechanical Room A"></label>
          <label>${esc(tr("pid.location", "Location"))}
            <select name="location_id">
              <option value="">—</option>
              ${(state.locations || []).map((l) => `<option value="${l.id}">${esc(l.name)}</option>`).join("")}
            </select>
          </label>
          <label>${esc(tr("pid.upload_optional", "Upload Image or SVG (optional)"))} <input type="file" name="image" accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml,.svg"></label>
          <label class="pid-span-2">${esc(tr("pid.description", "Description"))} <input name="description" placeholder="Optional system notes"></label>
          <div class="toolbar pid-span-2">
            <button type="submit" class="btn primary">${esc(tr("actions.save", "Save"))}</button>
            <button type="button" class="btn" id="pidCancelNewDiagram">${esc(tr("actions.cancel", "Cancel"))}</button>
          </div>
        </form>
      </div>
    ` : "";

    const placeForm = (local.pendingPlace && manage && d) ? `
      <div class="panel pid-subcard">
        <h3>${esc(tr("pid.place_component", "Place Valve / Component"))} (${local.pendingPlace.x.toFixed(1)}%, ${local.pendingPlace.y.toFixed(1)}%)</h3>
        <form id="pidNewCompForm" class="pid-form-grid">
          <label>${esc(tr("pid.tag", "Tag"))} <input name="tag" required placeholder="e.g. XV-101"></label>
          <label>${esc(tr("pid.comp_name", "Name"))} <input name="name" required placeholder="e.g. Main Isolation Valve"></label>
          <label>${esc(tr("pid.kind", "Type"))}
            <select name="kind">
              <option value="valve">${esc(tr("pid.kind_valve", "Valve"))}</option>
              <option value="pump">${esc(tr("pid.kind_pump", "Pump"))}</option>
              <option value="tank">${esc(tr("pid.kind_tank", "Tank / Vessel"))}</option>
              <option value="instrument">${esc(tr("pid.kind_instrument", "Instrument"))}</option>
              <option value="switch">${esc(tr("pid.kind_switch", "Switch / Disconnect"))}</option>
              <option value="equipment">${esc(tr("pid.kind_equipment", "Equipment"))}</option>
            </select>
          </label>
          <label>${esc(tr("pid.recorded_state", "Recorded State"))}
            <select name="recorded_state">
              <option value="open">${esc(stateLabel("open"))}</option>
              <option value="closed">${esc(stateLabel("closed"))}</option>
              <option value="throttled">${esc(stateLabel("throttled"))}</option>
              <option value="locked_out">${esc(stateLabel("locked_out"))}</option>
            </select>
          </label>
          <label>${esc(tr("pid.linked_asset", "Linked Asset"))}
            <select name="asset_id">
              <option value="">—</option>
              ${(state.assets || []).map((a) => `<option value="${a.id}">${esc(a.name)}</option>`).join("")}
            </select>
          </label>
          <label>${esc(tr("pid.notes", "Notes"))} <input name="notes" placeholder="Optional valve details"></label>
          <div class="toolbar pid-span-2">
            <button type="submit" class="btn primary">${esc(tr("pid.add_component", "Place Component"))}</button>
            <button type="button" class="btn" id="pidCancelPlace">${esc(tr("actions.cancel", "Cancel"))}</button>
          </div>
        </form>
      </div>
    ` : "";

    let canvasHtml = `<div class="empty-card stack">
      <h3>${esc(tr("pid.empty_title", "No P&ID diagrams yet"))}</h3>
      <p class="muted">${esc(tr("pid.empty_body", "Create a diagram by uploading a PNG/JPG/SVG or sketching pipes and vessels directly, then place clickable valves to log maintenance states and photos."))}</p>
      ${manage ? `<div><button type="button" class="btn primary" id="pidEmptyNewBtn">+ ${esc(tr("pid.new_diagram", "Create P&ID Diagram"))}</button></div>` : ""}
    </div>`;

    if (d) {
      const bgLayer = d.image_url
        ? `<img src="${esc(d.image_url)}?v=${encodeURIComponent(d.updated_at || "")}" alt="${esc(d.name)}" class="pid-bg-img" draggable="false">`
        : `<svg class="pid-bg-svg" viewBox="0 0 1200 720" preserveAspectRatio="xMidYMid meet">
            <defs><pattern id="pidGrid" width="40" height="40" patternUnits="userSpaceOnUse"><path d="M 40 0 L 0 0 0 40" fill="none" stroke="rgba(148,163,184,0.22)" stroke-width="1"/></pattern></defs>
            <rect width="1200" height="720" fill="url(#pidGrid)"/>
            ${renderShapesSVG(shapes)}
          </svg>`;

      const markers = comps.map((c) => {
        const active = c.id === local.selectedCompId ? "selected" : "";
        return `<button type="button" class="pid-marker pid-st-${esc(c.recorded_state)} ${active}" data-pid-comp="${c.id}" style="left:${c.x}%;top:${c.y}%;" title="${esc(c.tag + " — " + c.name + " (" + stateLabel(c.recorded_state) + ")")}">
          <span class="pid-marker-icon">${markerIcon(c.kind)}</span>
          <span class="pid-marker-tag">${esc(c.tag)}</span>
        </button>`;
      }).join("");

      const drawBar = (local.drawMode && manage) ? `
        <div class="pid-draw-bar toolbar">
          <span class="muted">${esc(tr("pid.draw_hint", "Simple Sketcher:"))}</span>
          <button type="button" class="btn small ${local.drawTool === "pipe" ? "primary" : ""}" data-draw-tool="pipe">${esc(tr("pid.tool_pipe", "Pipe (click start & end)"))}</button>
          <button type="button" class="btn small ${local.drawTool === "tank" ? "primary" : ""}" data-draw-tool="tank">${esc(tr("pid.tool_tank", "Tank / Vessel"))}</button>
          <button type="button" class="btn small ${local.drawTool === "label" ? "primary" : ""}" data-draw-tool="label">${esc(tr("pid.tool_label", "Text Label"))}</button>
          <button type="button" class="btn small" id="pidUndoShape">${esc(tr("pid.undo", "Undo"))}</button>
          <button type="button" class="btn small" id="pidClearShapes">${esc(tr("pid.clear_sketch", "Clear Sketch"))}</button>
        </div>
      ` : "";

      canvasHtml = `
        ${drawBar}
        <div class="pid-stage-wrap">
          <div class="pid-stage ${local.placeMode ? "place-cursor" : ""} ${local.drawMode ? "draw-cursor" : ""}" id="pidStage" style="transform:scale(${local.zoom});transform-origin:top left;">
            ${bgLayer}
            ${d.image_url && shapes.length ? `<svg class="pid-overlay-svg" viewBox="0 0 1200 720" preserveAspectRatio="none">${renderShapesSVG(shapes)}</svg>` : ""}
            <div class="pid-markers-layer">${markers}</div>
          </div>
        </div>
        <div class="pid-legend">
          <span>${statePill("open")}</span>
          <span>${statePill("closed")}</span>
          <span>${statePill("throttled")}</span>
          <span>${statePill("locked_out")}</span>
          <span class="muted" style="margin-left:auto">${comps.length} ${esc(tr("pid.components_count", "components"))}</span>
        </div>
      `;
    }

    const panelHtml = renderValvePanel(state, manage);

    return `
      <div class="pid-banner">
        <strong>${esc(tr("pid.maintenance_only_title", "Maintenance Log Only:"))}</strong>
        <span>${esc(tr("pid.maintenance_only_notice", "Recorded states are entered manually by technicians for documentation and maintenance tracking. No live equipment control."))}</span>
      </div>
      ${local.flash ? `<div class="flash">${esc(local.flash)}</div>` : ""}
      ${local.error ? `<div class="error">${esc(local.error)}</div>` : ""}
      <div class="pid-toolbar toolbar">
        ${diagramSelect}
        ${manage ? `<button type="button" class="btn primary small" id="pidNewBtn">+ ${esc(tr("pid.new_diagram_short", "New P&ID"))}</button>` : ""}
        ${manage && d ? `
          <label class="btn small pid-upload-lbl">${esc(tr("pid.upload_bg", "Upload Image/SVG"))}<input type="file" id="pidBgUpload" accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml,.svg" hidden></label>
          <button type="button" class="btn small ${local.drawMode ? "primary" : ""}" id="pidToggleDraw">${esc(tr("pid.draw_mode", "Draw Schematic"))}</button>
          <button type="button" class="btn small ${local.placeMode ? "primary" : ""}" id="pidTogglePlace">${esc(local.placeMode ? tr("pid.placing_active", "Click Diagram to Place…") : tr("pid.place_valve", "+ Place Valve"))}</button>
          <button type="button" class="btn small" id="pidDeleteDiagram">${esc(tr("actions.delete", "Delete"))}</button>
        ` : ""}
        ${window.CMMSLOTO ? window.CMMSLOTO.toolbarHtml(d ? d.id : null, manage) : ""}
        <div class="pid-zoom-group">
          <button type="button" class="btn small" id="pidZoomOut">−</button>
          <span class="muted">${Math.round(local.zoom * 100)}%</span>
          <button type="button" class="btn small" id="pidZoomIn">+</button>
          <button type="button" class="btn small" id="pidZoomReset">100%</button>
        </div>
      </div>
      ${newDiagramModal}
      ${placeForm}
      <div class="pid-layout">
        <div class="panel pid-canvas-panel">${canvasHtml}</div>
        <aside class="panel pid-detail-panel">${panelHtml}</aside>
      </div>
    `;
  }

  function renderValvePanel(state, manage) {
    if (!local.compDetail || !local.compDetail.component) {
      return `<div class="stack">
        <h3>${esc(tr("pid.valve_panel_title", "Valve & Component Panel"))}</h3>
        <p class="muted">${esc(tr("pid.select_valve_hint", "Click any valve or component on the diagram to inspect its linked asset record, manual recorded state, photo history, and work orders."))}</p>
      </div>`;
    }
    const c = local.compDetail.component;
    const asset = local.compDetail.asset;
    const logs = local.compDetail.state_logs || [];
    const wos = local.compDetail.work_orders || [];
    const allWOs = state.workOrders || [];
    const linkedIds = new Set(wos.map((w) => w.id));
    const unlinkableWOs = allWOs.filter((w) => !linkedIds.has(w.id));
    const defaultUser = (state.user && (state.user.display_name || state.user.username)) || "";

    const editCompBlock = (local.editingComp && manage) ? `
      <form id="pidEditCompForm" class="stack pid-subcard">
        <label>${esc(tr("pid.tag", "Tag"))} <input name="tag" required value="${esc(c.tag)}"></label>
        <label>${esc(tr("pid.comp_name", "Name"))} <input name="name" required value="${esc(c.name)}"></label>
        <label>${esc(tr("pid.linked_asset", "Linked Asset"))}
          <select name="asset_id">
            <option value="">—</option>
            ${(state.assets || []).map((a) => `<option value="${a.id}" ${c.asset_id === a.id ? "selected" : ""}>${esc(a.name)}</option>`).join("")}
          </select>
        </label>
        <label>${esc(tr("pid.notes", "Notes"))} <input name="notes" value="${esc(c.notes || "")}"></label>
        <div class="toolbar">
          <button type="submit" class="btn primary small">${esc(tr("actions.save", "Save"))}</button>
          <button type="button" class="btn small" id="pidCancelEditComp">${esc(tr("actions.cancel", "Cancel"))}</button>
        </div>
      </form>
    ` : "";

    return `
      <div class="stack">
        <div class="pid-comp-head">
          <div>
            <div class="mono muted">${esc(c.tag)} · ${esc(c.kind)}</div>
            <h3 style="margin:2px 0">${esc(c.name)}</h3>
          </div>
          <div>
            <div class="muted" style="font-size:11px">${esc(tr("pid.recorded_state", "Recorded State"))}</div>
            ${statePill(c.recorded_state)}
          </div>
        </div>
        ${c.notes ? `<p class="muted" style="margin:0">${esc(c.notes)}</p>` : ""}
        ${manage ? `<div class="toolbar">
          <button type="button" class="btn small" id="pidEditCompBtn">${esc(tr("actions.edit", "Edit"))}</button>
          <button type="button" class="btn small" id="pidDelCompBtn">${esc(tr("actions.delete", "Delete"))}</button>
        </div>` : ""}
        ${editCompBlock}

        <div class="pid-section">
          <h4>${esc(tr("pid.asset_record", "Linked Asset Record"))}</h4>
          ${asset ? `
            <div class="pid-asset-box">
              <div><strong>${esc(asset.name)}</strong> (${esc(asset.status || "active")})</div>
              <div class="muted">Serial: ${esc(asset.serial || "—")} · Kind: ${esc(asset.kind || "—")}</div>
              <button type="button" class="btn small" data-jump-asset="${asset.id}">${esc(tr("pid.open_asset", "Open Asset"))}</button>
            </div>
          ` : `<div class="muted">${esc(tr("pid.no_asset", "No asset linked yet."))}</div>`}
        </div>

        ${manage ? `
        <div class="pid-section">
          <h4>${esc(tr("pid.log_state_title", "Log Recorded State Change"))}</h4>
          <form id="pidStateLogForm" class="stack">
            <label>${esc(tr("pid.new_recorded_state", "New Recorded State"))}
              <select name="recorded_state">
                <option value="open" ${c.recorded_state === "open" ? "selected" : ""}>${esc(stateLabel("open"))}</option>
                <option value="closed" ${c.recorded_state === "closed" ? "selected" : ""}>${esc(stateLabel("closed"))}</option>
                <option value="throttled" ${c.recorded_state === "throttled" ? "selected" : ""}>${esc(stateLabel("throttled"))}</option>
                <option value="locked_out" ${c.recorded_state === "locked_out" ? "selected" : ""}>${esc(stateLabel("locked_out"))}</option>
              </select>
            </label>
            <label>${esc(tr("pid.changed_by", "Logged By"))} <input name="changed_by" value="${esc(defaultUser)}" required></label>
            <label>${esc(tr("pid.log_note", "Note"))} <textarea name="note" rows="2" placeholder="Reason for state change, LOTO tag #, inspection note..."></textarea></label>
            <label>${esc(tr("pid.photos", "Photos (optional, stored locally)"))} <input type="file" name="photos" accept="image/*" multiple></label>
            <button type="submit" class="btn primary">${esc(tr("pid.save_state_log", "Log Recorded State"))}</button>
          </form>
        </div>
        ` : ""}

        <div class="pid-section">
          <h4>${esc(tr("pid.state_history", "Recorded State History"))} (${logs.length})</h4>
          ${logs.length ? `<div class="pid-log-list">${logs.map((l) => `
            <div class="pid-log-item">
              <div class="pid-log-meta">
                <span>${statePill(l.previous_state)} → ${statePill(l.recorded_state)}</span>
                <span class="muted">${esc(l.changed_by || "—")} · ${esc((l.changed_at || "").replace("T", " ").slice(0, 19))}</span>
              </div>
              ${l.note ? `<div class="pid-log-note">${esc(l.note)}</div>` : ""}
              ${(l.photos && l.photos.length) ? `<div class="pid-log-photos">${l.photos.map((p) => `<a href="${esc(p.url)}" target="_blank" rel="noopener"><img src="${esc(p.url)}" alt="${esc(p.original_name || "Photo")}"></a>`).join("")}</div>` : ""}
            </div>
          `).join("")}</div>` : `<div class="muted">${esc(tr("pid.no_logs", "No state changes logged yet."))}</div>`}
        </div>

        <div class="pid-section">
          <h4>${esc(tr("pid.work_orders", "Linked Work Orders"))} (${wos.length})</h4>
          ${wos.length ? `<div class="pid-wo-list">${wos.map((w) => `
            <div class="pid-wo-item">
              <div><strong class="mono">${esc(w.number)}</strong> ${esc(w.title)} <span class="muted">(${esc(w.status)})</span></div>
              ${manage ? `<button type="button" class="btn small" data-unlink-wo="${w.id}">${esc(tr("pid.unlink", "Unlink"))}</button>` : ""}
            </div>
          `).join("")}</div>` : `<div class="muted">${esc(tr("pid.no_wos", "No linked work orders."))}</div>`}
          ${manage ? `
            <form id="pidCreateWOForm" class="stack pid-subcard">
              <strong>${esc(tr("pid.create_wo", "Create Work Order for Valve"))}</strong>
              <input name="title" placeholder="${esc("Inspect " + c.tag + " (" + c.name + ")")}" required>
              <select name="priority">
                <option value="normal">Normal</option>
                <option value="high">High</option>
                <option value="urgent">Urgent</option>
                <option value="low">Low</option>
              </select>
              <input name="description" placeholder="Optional description">
              <button type="submit" class="btn small primary">${esc(tr("pid.create_and_link", "Create & Link Work Order"))}</button>
            </form>
            ${unlinkableWOs.length ? `
            <form id="pidLinkWOForm" class="toolbar">
              <select name="work_order_id" style="flex:1">
                ${unlinkableWOs.map((w) => `<option value="${w.id}">${esc(w.number + " — " + w.title)}</option>`).join("")}
              </select>
              <button type="submit" class="btn small">${esc(tr("pid.link_existing", "Link Existing"))}</button>
            </form>` : ""}
          ` : ""}
        </div>
      </div>
    `;
  }

  function bindEvents(host) {
    if (window.CMMSLOTO) window.CMMSLOTO.bindToolbar(host, {
      imported: async (res, msg) => {
        local.error = "";
        local.flash = msg;
        local.selectedCompId = null;
        local.compDetail = null;
        local.activeDiagramId = res.diagram_id;
        await loadDiagrams(true);
        if (window.CMMSLOTO) await window.CMMSLOTO.load();
        rerender();
      },
      failed: (m) => { local.flash = ""; local.error = m; rerender(); },
    });
    const sel = host.querySelector("#pidDiagramSel");
    if (sel) sel.onchange = async () => {
      local.error = ""; local.flash = "";
      try { await loadDiagramDetail(Number(sel.value)); rerender(); }
      catch (e) { local.error = e.message; rerender(); }
    };

    const newBtn = host.querySelector("#pidNewBtn") || host.querySelector("#pidEmptyNewBtn");
    if (newBtn) newBtn.onclick = () => { local.showNewDiagram = true; local.error = ""; rerender(); };
    const emptyBtn = host.querySelector("#pidEmptyNewBtn");
    if (emptyBtn) emptyBtn.onclick = () => { local.showNewDiagram = true; local.error = ""; rerender(); };

    const cancelNew = host.querySelector("#pidCancelNewDiagram");
    if (cancelNew) cancelNew.onclick = () => { local.showNewDiagram = false; rerender(); };

    const newForm = host.querySelector("#pidNewDiagramForm");
    if (newForm) newForm.onsubmit = async (ev) => {
      ev.preventDefault();
      local.error = ""; local.flash = "";
      try {
        const fd = new FormData(newForm);
        const locVal = fd.get("location_id");
        const created = await reqJSON("/api/pid/diagrams", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            name: fd.get("name"),
            system_area: fd.get("system_area") || "",
            location_id: locVal ? Number(locVal) : null,
            description: fd.get("description") || "",
            source_kind: "canvas",
          }),
        });
        const imgFile = fd.get("image");
        if (imgFile && imgFile.size > 0) {
          const up = new FormData();
          up.append("image", imgFile);
          await reqJSON("/api/pid/diagrams/" + created.id + "/image", { method: "POST", body: up });
        }
        local.showNewDiagram = false;
        local.activeDiagramId = created.id;
        local.flash = tr("pid.created_flash", "P&ID diagram created.");
        await loadDiagrams(true);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    const bgUp = host.querySelector("#pidBgUpload");
    if (bgUp) bgUp.onchange = async () => {
      if (!bgUp.files || !bgUp.files[0] || !local.activeDiagramId) return;
      local.error = ""; local.flash = "";
      try {
        const up = new FormData();
        up.append("image", bgUp.files[0]);
        await reqJSON("/api/pid/diagrams/" + local.activeDiagramId + "/image", { method: "POST", body: up });
        local.flash = tr("pid.image_uploaded", "Diagram image uploaded.");
        await loadDiagrams(true);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    const delDiag = host.querySelector("#pidDeleteDiagram");
    if (delDiag) delDiag.onclick = async () => {
      if (!local.activeDiagramId || !confirm(tr("pid.confirm_delete_diagram", "Delete this P&ID diagram and all placed valves?"))) return;
      try {
        await reqJSON("/api/pid/diagrams/" + local.activeDiagramId, { method: "DELETE" });
        local.selectedCompId = null;
        local.compDetail = null;
        await loadDiagrams(false);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    const togglePlace = host.querySelector("#pidTogglePlace");
    if (togglePlace) togglePlace.onclick = () => {
      local.placeMode = !local.placeMode;
      if (local.placeMode) local.drawMode = false;
      local.pendingPlace = null;
      rerender();
    };

    const toggleDraw = host.querySelector("#pidToggleDraw");
    if (toggleDraw) toggleDraw.onclick = () => {
      local.drawMode = !local.drawMode;
      if (local.drawMode) local.placeMode = false;
      local.drawStart = null;
      rerender();
    };

    host.querySelectorAll("[data-draw-tool]").forEach((btn) => {
      btn.onclick = () => { local.drawTool = btn.getAttribute("data-draw-tool"); local.drawStart = null; rerender(); };
    });

    const saveShapes = async (shapes) => {
      const d = local.diagramDetail.diagram;
      await reqJSON("/api/pid/diagrams/" + d.id, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          name: d.name, system_area: d.system_area, location_id: d.location_id,
          description: d.description, source_kind: d.source_kind || "canvas",
          canvas_json: JSON.stringify(shapes), width: d.width || 1200, height: d.height || 720,
        }),
      });
      await loadDiagramDetail(d.id);
      rerender();
    };

    const undoBtn = host.querySelector("#pidUndoShape");
    if (undoBtn) undoBtn.onclick = async () => {
      const shapes = parseCanvasShapes(local.diagramDetail.diagram.canvas_json);
      shapes.pop();
      try { await saveShapes(shapes); } catch (e) { local.error = e.message; rerender(); }
    };
    const clearBtn = host.querySelector("#pidClearShapes");
    if (clearBtn) clearBtn.onclick = async () => {
      try { await saveShapes([]); } catch (e) { local.error = e.message; rerender(); }
    };

    const zIn = host.querySelector("#pidZoomIn");
    const zOut = host.querySelector("#pidZoomOut");
    const zReset = host.querySelector("#pidZoomReset");
    if (zIn) zIn.onclick = () => { local.zoom = Math.min(2.5, +(local.zoom + 0.15).toFixed(2)); rerender(); };
    if (zOut) zOut.onclick = () => { local.zoom = Math.max(0.5, +(local.zoom - 0.15).toFixed(2)); rerender(); };
    if (zReset) zReset.onclick = () => { local.zoom = 1; rerender(); };

    const stage = host.querySelector("#pidStage");
    if (stage) stage.onclick = async (ev) => {
      if (ev.target.closest("[data-pid-comp]")) return;
      const rect = stage.getBoundingClientRect();
      const xPct = Math.max(0, Math.min(100, ((ev.clientX - rect.left) / rect.width) * 100));
      const yPct = Math.max(0, Math.min(100, ((ev.clientY - rect.top) / rect.height) * 100));
      if (local.placeMode && canManage()) {
        local.pendingPlace = { x: xPct, y: yPct };
        rerender();
        return;
      }
      if (local.drawMode && canManage() && local.diagramDetail) {
        const sx = Math.round((xPct / 100) * 1200);
        const sy = Math.round((yPct / 100) * 720);
        const shapes = parseCanvasShapes(local.diagramDetail.diagram.canvas_json);
        if (local.drawTool === "pipe") {
          if (!local.drawStart) {
            local.drawStart = { x: sx, y: sy };
            local.flash = tr("pid.pipe_second_click", "Click end point for pipe segment.");
            rerender();
          } else {
            shapes.push({ type: "pipe", x1: local.drawStart.x, y1: local.drawStart.y, x2: sx, y2: sy });
            local.drawStart = null;
            local.flash = "";
            try { await saveShapes(shapes); } catch (e) { local.error = e.message; rerender(); }
          }
        } else if (local.drawTool === "tank") {
          const lbl = prompt(tr("pid.tank_label_prompt", "Tank / Vessel label:"), "T-101");
          if (lbl !== null) {
            shapes.push({ type: "tank", x: Math.max(10, sx - 60), y: Math.max(10, sy - 40), w: 120, h: 80, label: lbl });
            try { await saveShapes(shapes); } catch (e) { local.error = e.message; rerender(); }
          }
        } else if (local.drawTool === "label") {
          const lbl = prompt(tr("pid.text_label_prompt", "Label text:"), "Supply Header");
          if (lbl) {
            shapes.push({ type: "label", x: sx, y: sy, label: lbl });
            try { await saveShapes(shapes); } catch (e) { local.error = e.message; rerender(); }
          }
        }
      }
    };

    const cancelPlace = host.querySelector("#pidCancelPlace");
    if (cancelPlace) cancelPlace.onclick = () => { local.pendingPlace = null; rerender(); };

    const newCompForm = host.querySelector("#pidNewCompForm");
    if (newCompForm) newCompForm.onsubmit = async (ev) => {
      ev.preventDefault();
      local.error = ""; local.flash = "";
      try {
        const fd = new FormData(newCompForm);
        const assetVal = fd.get("asset_id");
        const created = await reqJSON("/api/pid/diagrams/" + local.activeDiagramId + "/components", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            tag: fd.get("tag"),
            name: fd.get("name"),
            kind: fd.get("kind"),
            recorded_state: fd.get("recorded_state"),
            asset_id: assetVal ? Number(assetVal) : null,
            x: local.pendingPlace.x,
            y: local.pendingPlace.y,
            notes: fd.get("notes") || "",
          }),
        });
        local.pendingPlace = null;
        local.placeMode = false;
        local.selectedCompId = created.id;
        await loadDiagramDetail(local.activeDiagramId);
        await loadComponentDetail(created.id);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    host.querySelectorAll("[data-pid-comp]").forEach((btn) => {
      btn.onclick = async () => {
        local.error = ""; local.flash = ""; local.editingComp = false;
        try { await loadComponentDetail(Number(btn.getAttribute("data-pid-comp"))); rerender(); }
        catch (e) { local.error = e.message; rerender(); }
      };
    });

    const editBtn = host.querySelector("#pidEditCompBtn");
    if (editBtn) editBtn.onclick = () => { local.editingComp = !local.editingComp; rerender(); };
    const cancelEdit = host.querySelector("#pidCancelEditComp");
    if (cancelEdit) cancelEdit.onclick = () => { local.editingComp = false; rerender(); };

    const editForm = host.querySelector("#pidEditCompForm");
    if (editForm) editForm.onsubmit = async (ev) => {
      ev.preventDefault();
      const c = local.compDetail.component;
      const fd = new FormData(editForm);
      const assetVal = fd.get("asset_id");
      try {
        await reqJSON("/api/pid/components/" + c.id, {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            tag: fd.get("tag"), name: fd.get("name"), kind: c.kind,
            asset_id: assetVal ? Number(assetVal) : null,
            x: c.x, y: c.y, notes: fd.get("notes") || "",
          }),
        });
        local.editingComp = false;
        await loadDiagramDetail(local.activeDiagramId);
        await loadComponentDetail(c.id);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    const delComp = host.querySelector("#pidDelCompBtn");
    if (delComp) delComp.onclick = async () => {
      const c = local.compDetail.component;
      if (!confirm(tr("pid.confirm_delete_comp", "Remove this valve/component from the diagram?"))) return;
      try {
        await reqJSON("/api/pid/components/" + c.id, { method: "DELETE" });
        local.selectedCompId = null;
        local.compDetail = null;
        await loadDiagramDetail(local.activeDiagramId);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    const logForm = host.querySelector("#pidStateLogForm");
    if (logForm) logForm.onsubmit = async (ev) => {
      ev.preventDefault();
      local.error = ""; local.flash = "";
      try {
        const fd = new FormData(logForm);
        await reqJSON("/api/pid/components/" + local.selectedCompId + "/state-logs", { method: "POST", body: fd });
        local.flash = tr("pid.state_logged_flash", "Recorded state logged.");
        await loadDiagramDetail(local.activeDiagramId);
        await loadComponentDetail(local.selectedCompId);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    const createWOForm = host.querySelector("#pidCreateWOForm");
    if (createWOForm) createWOForm.onsubmit = async (ev) => {
      ev.preventDefault();
      local.error = ""; local.flash = "";
      try {
        const fd = new FormData(createWOForm);
        await reqJSON("/api/pid/components/" + local.selectedCompId + "/work-orders", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            title: fd.get("title"),
            priority: fd.get("priority") || "normal",
            description: fd.get("description") || "",
          }),
        });
        local.flash = tr("pid.wo_created_flash", "Work order created and linked.");
        const app = getApp();
        if (app.refresh) await app.refresh();
        await loadDiagramDetail(local.activeDiagramId);
        await loadComponentDetail(local.selectedCompId);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    const linkWOForm = host.querySelector("#pidLinkWOForm");
    if (linkWOForm) linkWOForm.onsubmit = async (ev) => {
      ev.preventDefault();
      local.error = ""; local.flash = "";
      try {
        const fd = new FormData(linkWOForm);
        await reqJSON("/api/pid/components/" + local.selectedCompId + "/work-orders", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ work_order_id: Number(fd.get("work_order_id")) }),
        });
        local.flash = tr("pid.wo_linked_flash", "Work order linked.");
        const app = getApp();
        if (app.refresh) await app.refresh();
        await loadComponentDetail(local.selectedCompId);
        rerender();
      } catch (e) { local.error = e.message; rerender(); }
    };

    host.querySelectorAll("[data-unlink-wo]").forEach((btn) => {
      btn.onclick = async () => {
        try {
          await reqJSON("/api/pid/components/" + local.selectedCompId + "/work-orders/" + btn.getAttribute("data-unlink-wo"), { method: "DELETE" });
          const app = getApp();
          if (app.refresh) await app.refresh();
          await loadComponentDetail(local.selectedCompId);
          rerender();
        } catch (e) { local.error = e.message; rerender(); }
      };
    });

    const jumpAsset = host.querySelector("[data-jump-asset]");
    if (jumpAsset) jumpAsset.onclick = () => {
      const app = getApp();
      if (app.state && app.render) {
        app.state.selectedAsset = Number(jumpAsset.getAttribute("data-jump-asset"));
        app.state.view = "assets";
        app.render();
      }
    };
  }

  window.CMMSPID = {
    rerender: function () { rerender(); },
    activeComponents: function () {
      return local.diagramDetail ? (local.diagramDetail.components || []) : [];
    },
    activeDiagramName: function () {
      return local.diagramDetail && local.diagramDetail.diagram ? local.diagramDetail.diagram.name : "";
    },
    renderView: function () {
      return '<div id="pidRoot" class="stack"><div class="panel"><p class="muted">' + esc(tr("pid.loading", "Loading P&ID diagrams…")) + '</p></div></div>';
    },
    mount: async function () {
      try {
        await loadDiagrams(true);
      } catch (e) {
        local.error = e.message;
      }
      if (window.CMMSLOTO) {
        try { await window.CMMSLOTO.load(); } catch (e) { local.error = e.message; }
      }
      rerender();
    },
    openComponent: async function (diagramId, componentId) {
      local.activeDiagramId = Number(diagramId);
      local.selectedCompId = Number(componentId);
      const app = getApp();
      if (app.state && app.render) {
        app.state.view = "pid";
        app.render();
      }
    },
    woBadgesHtml: function (woId) {
      const app = getApp();
      const map = (app.state && app.state.pidWorkOrderLinks) || {};
      const items = map[woId] || map[String(woId)] || [];
      if (!items.length) return "";
      const valves = !items.length ? "" : '<div class="pid-wo-badges">' + items.map((c) =>
        `<button type="button" class="pid-wo-badge pid-st-${esc(c.recorded_state)}" data-open-pid-diagram="${c.diagram_id}" data-open-pid-comp="${c.component_id}" title="${esc(c.diagram_name + " — " + c.name + " (" + stateLabel(c.recorded_state) + ")")}">⋈ ${esc(c.tag)}</button>`
      ).join("") + "</div>";
      return valves + (window.CMMSLOTO ? window.CMMSLOTO.woBadgesHtml(woId) : "");
    },
  };
})();
