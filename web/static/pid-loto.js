// Manual lockout/tagout (LOTO) record lists and P&ID JSON export/import.
// Technicians pick isolation points by hand. This is a manual record, not a
// safety system; the site's own lockout/tagout procedure rules. No automatic
// Isolation points are picked by hand. No live equipment control.
(function () {
  const L = {
    lists: [],
    detail: null,
    showNew: false,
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

  function app() {
    return window.__CMMS_APP__ || {};
  }

  function canManage() {
    const a = app();
    const u = a.state && a.state.user;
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

  function lockLabel(st) {
    switch (st) {
      case "locked": return tr("loto.state_locked", "Locked");
      case "verified_zero_energy": return tr("loto.state_verified", "Verified zero-energy");
      default: return tr("loto.state_unlocked", "Unlocked");
    }
  }

  function lockPill(st) {
    const s = st || "unlocked";
    return `<span class="loto-pill loto-${esc(s)}">${esc(lockLabel(s))}</span>`;
  }

  function lockOptions(selected) {
    return ["unlocked", "locked", "verified_zero_energy"].map((s) =>
      `<option value="${s}" ${s === selected ? "selected" : ""}>${esc(lockLabel(s))}</option>`).join("");
  }

  function fmtTime(ts) {
    if (!ts) return "";
    const d = new Date(ts);
    return isNaN(d.getTime()) ? ts : d.toLocaleString();
  }

  async function loadLists() {
    L.lists = (await reqJSON("/api/loto/lists")) || [];
    if (L.detail) {
      const id = L.detail.list.id;
      if (L.lists.some((l) => l.id === id)) {
        L.detail = await reqJSON("/api/loto/lists/" + id);
      } else {
        L.detail = null;
      }
    }
  }

  async function openList(id) {
    L.detail = await reqJSON("/api/loto/lists/" + id);
  }

  function pointName(p) {
    if (p.tag) return p.label && p.label !== p.tag ? `${p.tag} — ${p.label}` : p.tag;
    return p.label || "";
  }

  function renderSection() {
    const a = app();
    const state = a.state || {};
    const manage = canManage();
    const comps = (window.CMMSPID && window.CMMSPID.activeComponents) ? window.CMMSPID.activeComponents() : [];
    const diagramName = (window.CMMSPID && window.CMMSPID.activeDiagramName) ? window.CMMSPID.activeDiagramName() : "";

    const listRows = L.lists.length ? L.lists.map((l) => `
      <button type="button" class="loto-list-row ${L.detail && L.detail.list.id === l.id ? "active" : ""}" data-loto-open="${l.id}">
        <strong>${esc(l.title)}</strong>
        <span class="muted">${esc(l.asset_name)} · ${l.point_count} ${esc(tr("loto.points_count", "points"))} · ${l.locked_count} ${esc(tr("loto.locked_count", "locked"))}</span>
      </button>`).join("") : `<p class="muted">${esc(tr("loto.no_lists", "No manual LOTO lists yet."))}</p>`;

    const newForm = (L.showNew && manage) ? `
      <form id="lotoNewForm" class="pid-form-grid pid-subcard">
        <label>${esc(tr("loto.asset", "Equipment (asset)"))}
          <select name="asset_id" required>
            <option value="">—</option>
            ${(state.assets || []).map((x) => `<option value="${x.id}">${esc(x.name)}</option>`).join("")}
          </select>
        </label>
        <label>${esc(tr("loto.title", "List title"))} <input name="title" placeholder="${esc(tr("loto.title_placeholder", "e.g. Pump P-101 seal replacement"))}"></label>
        <label class="pid-span-2">${esc(tr("loto.notes", "Notes"))} <input name="notes"></label>
        <div class="toolbar pid-span-2">
          <button type="submit" class="btn primary small">${esc(tr("loto.create", "Create LOTO list"))}</button>
          <button type="button" class="btn small" id="lotoCancelNew">${esc(tr("actions.cancel", "Cancel"))}</button>
        </div>
      </form>` : "";

    let detailHtml = `<p class="muted">${esc(tr("loto.select_hint", "Open a LOTO list to see its isolation points, lock records, photos, and linked work orders."))}</p>`;
    if (L.detail) {
      const d = L.detail;
      const pts = d.points || [];
      const logs = d.logs || [];
      const wos = d.work_orders || [];
      const linked = new Set(wos.map((w) => w.id));
      const linkable = (state.workOrders || []).filter((w) => !linked.has(w.id));
      const usedComps = new Set(pts.filter((p) => p.component_id).map((p) => p.component_id));
      const pickable = comps.filter((c) => !usedComps.has(c.id));

      const pointRows = pts.length ? pts.map((p) => `
        <div class="loto-point">
          <div class="loto-point-head">
            <strong>${esc(pointName(p))}</strong>
            ${p.component_id ? `<span class="muted">${esc(p.diagram_name)}</span>` : `<span class="muted">${esc(tr("loto.free_text", "free-text point"))}</span>`}
            ${lockPill(p.lock_state)}
            ${p.lock_number ? `<span class="mono">${esc(tr("loto.lock_number", "Lock/Tag #"))} ${esc(p.lock_number)}</span>` : ""}
          </div>
          <div class="muted loto-point-meta">${esc(p.recorded_by || "")} · ${esc(fmtTime(p.recorded_at))}${p.note ? " · " + esc(p.note) : ""}</div>
          ${manage ? `
          <form class="loto-record-form pid-form-grid" data-loto-point="${p.id}">
            <label>${esc(tr("loto.lock_state", "Lock state"))}<select name="lock_state">${lockOptions(p.lock_state)}</select></label>
            <label>${esc(tr("loto.lock_number", "Lock/Tag #"))}<input name="lock_number" value="${esc(p.lock_number)}"></label>
            <label>${esc(tr("loto.recorded_by", "Recorded by"))}<input name="changed_by" value="${esc((state.user && (state.user.display_name || state.user.username)) || "")}"></label>
            <label>${esc(tr("loto.note", "Note"))}<input name="note"></label>
            <label class="pid-span-2">${esc(tr("loto.photos", "Photos (optional, stored locally)"))}<input type="file" name="photos" accept="image/*" multiple></label>
            <div class="toolbar pid-span-2">
              <button type="submit" class="btn small primary">${esc(tr("loto.save_record", "Record lock state"))}</button>
              <button type="button" class="btn small" data-loto-del-point="${p.id}">${esc(tr("loto.remove_point", "Remove point"))}</button>
            </div>
          </form>` : ""}
        </div>`).join("") : `<p class="muted">${esc(tr("loto.no_points", "No isolation points added yet."))}</p>`;

      const addPoint = manage ? `
        <form id="lotoAddPointForm" class="pid-form-grid pid-subcard">
          <strong class="pid-span-2">${esc(tr("loto.add_point", "Add isolation point (picked by hand)"))}</strong>
          <label>${esc(tr("loto.pick_component", "P&ID component"))}${diagramName ? ` (${esc(diagramName)})` : ""}
            <select name="component_id">
              <option value="">${esc(tr("loto.free_text_option", "— free-text point —"))}</option>
              ${pickable.map((c) => `<option value="${c.id}">${esc(c.tag)} — ${esc(c.name)}</option>`).join("")}
            </select>
          </label>
          <label>${esc(tr("loto.free_text_label", "Free-text point (if no component)"))}<input name="label" placeholder="${esc(tr("loto.free_text_placeholder", "e.g. MCC-2 breaker 4"))}"></label>
          <label>${esc(tr("loto.lock_state", "Lock state"))}<select name="lock_state">${lockOptions("unlocked")}</select></label>
          <label>${esc(tr("loto.lock_number", "Lock/Tag #"))}<input name="lock_number"></label>
          <label class="pid-span-2">${esc(tr("loto.note", "Note"))}<input name="note"></label>
          <label class="pid-span-2">${esc(tr("loto.photos", "Photos (optional, stored locally)"))}<input type="file" name="photos" accept="image/*" multiple></label>
          <div class="toolbar pid-span-2"><button type="submit" class="btn small primary">${esc(tr("loto.add_point_btn", "Add point"))}</button></div>
        </form>` : "";

      const history = logs.length ? logs.map((g) => `
        <div class="pid-log-item">
          <div><strong>${esc(g.point_tag || g.point_label)}</strong> ${g.previous_lock_state ? `${esc(lockLabel(g.previous_lock_state))} → ` : ""}${lockPill(g.lock_state)}
            ${g.lock_number ? `<span class="mono">#${esc(g.lock_number)}</span>` : ""}</div>
          <div class="muted">${esc(g.changed_by || "")} · ${esc(fmtTime(g.changed_at))}</div>
          ${g.note ? `<div class="pid-log-note">${esc(g.note)}</div>` : ""}
          ${(g.photos || []).length ? `<div class="pid-log-photos">${g.photos.map((ph) => `<a href="${esc(ph.url)}" target="_blank" rel="noopener"><img src="${esc(ph.url)}" alt="${esc(ph.original_name)}"></a>`).join("")}</div>` : ""}
        </div>`).join("") : `<p class="muted">${esc(tr("loto.no_history", "No lock records yet."))}</p>`;

      detailHtml = `
        <div class="loto-detail-head">
          <h4>${esc(d.list.title)}</h4>
          <span class="muted">${esc(tr("loto.asset", "Equipment (asset)"))}: ${esc(d.list.asset_name)}</span>
          ${manage ? `<button type="button" class="btn small" id="lotoDeleteList">${esc(tr("actions.delete", "Delete"))}</button>` : ""}
        </div>
        ${d.list.notes ? `<p>${esc(d.list.notes)}</p>` : ""}
        <h5>${esc(tr("loto.points", "Isolation points"))} (${pts.length})</h5>
        <div class="loto-points">${pointRows}</div>
        ${addPoint}
        <h5>${esc(tr("loto.history", "Lock record history"))}</h5>
        <div class="pid-log-list">${history}</div>
        <h5>${esc(tr("loto.work_orders", "Linked work orders"))} (${wos.length})</h5>
        ${wos.length ? wos.map((w) => `<div class="pid-wo-item"><div><strong class="mono">${esc(w.number)}</strong> ${esc(w.title)}</div>${manage ? `<button type="button" class="btn small" data-loto-unlink-wo="${w.id}">${esc(tr("pid.unlink", "Unlink"))}</button>` : ""}</div>`).join("") : `<p class="muted">${esc(tr("pid.no_wos", "No linked work orders."))}</p>`}
        ${manage && linkable.length ? `
        <form id="lotoLinkWOForm" class="toolbar">
          <select name="work_order_id" style="flex:1">${linkable.map((w) => `<option value="${w.id}">${esc(w.number + " — " + w.title)}</option>`).join("")}</select>
          <button type="submit" class="btn small">${esc(tr("pid.link_existing", "Link Existing"))}</button>
        </form>` : ""}
      `;
    }

    return `
      <section class="panel loto-section" id="lotoSection">
        <div class="pid-banner loto-banner">
          <strong>${esc(tr("loto.banner_title", "Manual LOTO record:"))}</strong>
          <span>${esc(tr("loto.banner_notice", "This is a manual record, not a safety system. Your site's own lockout/tagout procedure rules. Isolation points are picked by hand."))}</span>
        </div>
        <div class="loto-head toolbar">
          <h3>${esc(tr("loto.heading", "Manual LOTO Lists"))}</h3>
          ${manage ? `<button type="button" class="btn small primary" id="lotoNewBtn">+ ${esc(tr("loto.new_list", "New LOTO list"))}</button>` : ""}
        </div>
        ${L.flash ? `<div class="flash">${esc(L.flash)}</div>` : ""}
        ${L.error ? `<div class="error">${esc(L.error)}</div>` : ""}
        ${newForm}
        <div class="loto-layout">
          <div class="loto-list">${listRows}</div>
          <div class="loto-detail">${detailHtml}</div>
        </div>
      </section>`;
  }

  function rerenderPID() {
    if (window.CMMSPID && window.CMMSPID.rerender) window.CMMSPID.rerender();
  }

  function bindSection(host) {
    const root = host.querySelector("#lotoSection");
    if (!root) return;
    const fail = (e) => { L.error = e.message; L.flash = ""; rerenderPID(); };

    const newBtn = root.querySelector("#lotoNewBtn");
    if (newBtn) newBtn.onclick = () => { L.showNew = true; L.error = ""; rerenderPID(); };
    const cancel = root.querySelector("#lotoCancelNew");
    if (cancel) cancel.onclick = () => { L.showNew = false; rerenderPID(); };

    const newForm = root.querySelector("#lotoNewForm");
    if (newForm) newForm.onsubmit = async (ev) => {
      ev.preventDefault();
      const fd = new FormData(newForm);
      try {
        const created = await reqJSON("/api/loto/lists", {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ asset_id: Number(fd.get("asset_id")), title: fd.get("title") || "", notes: fd.get("notes") || "" }),
        });
        L.showNew = false;
        L.error = "";
        L.flash = tr("loto.created_flash", "LOTO list created.");
        await openList(created.id);
        await loadLists();
        rerenderPID();
      } catch (e) { fail(e); }
    };

    root.querySelectorAll("[data-loto-open]").forEach((b) => {
      b.onclick = async () => {
        try { L.error = ""; await openList(Number(b.getAttribute("data-loto-open"))); rerenderPID(); } catch (e) { fail(e); }
      };
    });

    const addForm = root.querySelector("#lotoAddPointForm");
    if (addForm) addForm.onsubmit = async (ev) => {
      ev.preventDefault();
      const fd = new FormData(addForm);
      fd.delete("photos");
      (addForm.querySelector('input[name="photos"]').files ? Array.from(addForm.querySelector('input[name="photos"]').files) : []).forEach((f) => fd.append("photos", f));
      try {
        await reqJSON("/api/loto/lists/" + L.detail.list.id + "/points", { method: "POST", body: fd });
        L.error = "";
        L.flash = tr("loto.point_added_flash", "Isolation point added.");
        await loadLists();
        rerenderPID();
      } catch (e) { fail(e); }
    };

    root.querySelectorAll(".loto-record-form").forEach((form) => {
      form.onsubmit = async (ev) => {
        ev.preventDefault();
        const fd = new FormData(form);
        try {
          await reqJSON("/api/loto/points/" + form.getAttribute("data-loto-point") + "/logs", { method: "POST", body: fd });
          L.error = "";
          L.flash = tr("loto.recorded_flash", "Lock state recorded.");
          await loadLists();
          rerenderPID();
        } catch (e) { fail(e); }
      };
    });

    root.querySelectorAll("[data-loto-del-point]").forEach((b) => {
      b.onclick = async () => {
        if (!confirm(tr("loto.confirm_remove_point", "Remove this isolation point and its lock history?"))) return;
        try { await reqJSON("/api/loto/points/" + b.getAttribute("data-loto-del-point"), { method: "DELETE" }); await loadLists(); rerenderPID(); } catch (e) { fail(e); }
      };
    });

    const delList = root.querySelector("#lotoDeleteList");
    if (delList) delList.onclick = async () => {
      if (!confirm(tr("loto.confirm_delete_list", "Delete this LOTO list and its history?"))) return;
      try { await reqJSON("/api/loto/lists/" + L.detail.list.id, { method: "DELETE" }); L.detail = null; await loadLists(); rerenderPID(); } catch (e) { fail(e); }
    };

    const linkForm = root.querySelector("#lotoLinkWOForm");
    if (linkForm) linkForm.onsubmit = async (ev) => {
      ev.preventDefault();
      const fd = new FormData(linkForm);
      try {
        await reqJSON("/api/loto/lists/" + L.detail.list.id + "/work-orders", {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ work_order_id: Number(fd.get("work_order_id")) }),
        });
        L.flash = tr("pid.wo_linked_flash", "Work order linked.");
        await loadLists();
        const a = app();
        if (a.refresh) await a.refresh();
        rerenderPID();
      } catch (e) { fail(e); }
    };

    root.querySelectorAll("[data-loto-unlink-wo]").forEach((b) => {
      b.onclick = async () => {
        try {
          await reqJSON("/api/loto/lists/" + L.detail.list.id + "/work-orders/" + b.getAttribute("data-loto-unlink-wo"), { method: "DELETE" });
          await loadLists();
          const a = app();
          if (a.refresh) await a.refresh();
          rerenderPID();
        } catch (e) { fail(e); }
      };
    });
  }

  function toolbarHtml(diagramId, manage) {
    return (diagramId ? `<a class="btn small" id="pidExportBtn" href="/api/pid/diagrams/${diagramId}/export" download>${esc(tr("pid.export_json", "Export JSON"))}</a>` : "") +
      (manage ? `<label class="btn small pid-upload-lbl">${esc(tr("pid.import_json", "Import JSON"))}<input type="file" id="pidImportFile" accept="application/json,.json" hidden></label>` : "");
  }

  function bindToolbar(host, hooks) {
    const inp = host.querySelector("#pidImportFile");
    if (!inp) return;
    inp.onchange = async () => {
      if (!inp.files || !inp.files[0]) return;
      const fd = new FormData();
      fd.append("file", inp.files[0]);
      try {
        const res = await reqJSON("/api/pid/import", { method: "POST", body: fd });
        let msg = tr("pid.imported_flash", "P&ID imported as a new diagram.") + ` (${res.components} ${tr("pid.components_count", "components")})`;
        if (res.warnings && res.warnings.length) msg += " " + tr("pid.import_warnings", "Warnings:") + " " + res.warnings.join(" ");
        if (hooks && hooks.imported) await hooks.imported(res, msg);
      } catch (e) {
        if (hooks && hooks.failed) hooks.failed(e.message);
      }
    };
  }

  function woBadgesHtml(woId) {
    const a = app();
    const map = (a.state && a.state.lotoWorkOrderLinks) || {};
    const items = map[woId] || map[String(woId)] || [];
    if (!items.length) return "";
    return '<div class="pid-wo-badges">' + items.map((l) =>
      `<button type="button" class="pid-wo-badge loto-wo-badge" data-open-loto-list="${l.list_id}" title="${esc(l.asset_name)}">${esc(tr("loto.badge", "LOTO"))}: ${esc(l.title)}</button>`
    ).join("") + "</div>";
  }

  document.addEventListener("click", async (ev) => {
    const b = ev.target && ev.target.closest ? ev.target.closest("[data-open-loto-list]") : null;
    if (!b) return;
    const a = app();
    try { await openList(Number(b.getAttribute("data-open-loto-list"))); } catch (e) { L.error = e.message; }
    if (a.state && a.render) {
      a.state.view = "pid";
      a.render();
      setTimeout(() => { const el = document.getElementById("lotoSection"); if (el) el.scrollIntoView({ behavior: "smooth" }); }, 300);
    }
  });

  window.CMMSLOTO = {
    load: loadLists,
    renderSection,
    bindSection,
    toolbarHtml,
    bindToolbar,
    woBadgesHtml,
    openList,
  };
})();
