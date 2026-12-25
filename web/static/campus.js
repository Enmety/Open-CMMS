window.CampusMap = class CampusMap {
  constructor(canvas, campus, onSelect) {
    this.canvas = canvas;
    this.campus = campus || { buildings: [] };
    this.onSelect = onSelect;
    this.yaw = 0.7;
    this.zoom = 1;
    this.rotate = true;
    this.building = null;
    this.floor = "Roof";
    this.selectedPin = null;
    this.drag = null;
    this.bind();
    this.draw();
  }

  bind() {
    this.canvas.addEventListener("wheel", (e) => {
      e.preventDefault();
      this.zoomBy(e.deltaY > 0 ? 0.9 : 1.12);
      this.draw();
    }, { passive: false });
    this.canvas.addEventListener("pointerdown", (e) => {
      this.drag = { x: e.clientX, yaw: this.yaw, moved: false };
      this.canvas.setPointerCapture(e.pointerId);
    });
    this.canvas.addEventListener("pointermove", (e) => {
      if (!this.drag) return;
      const dx = e.clientX - this.drag.x;
      if (Math.abs(dx) > 3) this.drag.moved = true;
      if (this.rotate) this.yaw = this.drag.yaw + dx * 0.01;
      this.draw();
    });
    this.canvas.addEventListener("pointerup", (e) => {
      const moved = this.drag && this.drag.moved;
      this.drag = null;
      if (!moved) this.click(e);
    });
  }

  nextFloor() {
    const b = this.currentBuilding();
    if (!b || !b.floors || !b.floors.length) return "Roof";
    return b.floors[Math.min(1, b.floors.length - 1)].label;
  }

  currentBuilding() {
    return (this.campus.buildings || []).find((b) => b.name === this.building) || (this.campus.buildings || [])[0];
  }

  peeled(b) {
    return this.building === b.name && (this.zoom > 1.35 || this.floor !== "Roof");
  }

  setRotate(on) { this.rotate = on; }
  setFloor(floor) { this.floor = floor; if (floor !== "Roof") this.zoom = Math.max(this.zoom, 1.55); this.draw(); }
  setBuilding(name) { this.building = name; this.zoom = Math.max(this.zoom, 1.6); this.floor = this.nextFloor(); this.draw(); }
  zoomBy(factor) {
    this.zoom = clamp(this.zoom * factor, 0.6, 3.2);
    if (this.zoom > 1.45) {
      if (!this.building && this.currentBuilding()) this.building = this.currentBuilding().name;
      if (this.floor === "Roof") this.floor = this.nextFloor();
    }
    this.draw();
  }

  bounds() {
    const bs = this.campus.buildings || [];
    if (!bs.length) return { minX: 0, minY: 0, maxX: 200, maxY: 200, cx: 100, cy: 100 };
    let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    bs.forEach((b) => {
      minX = Math.min(minX, b.x); minY = Math.min(minY, b.y);
      maxX = Math.max(maxX, b.x + b.w); maxY = Math.max(maxY, b.y + b.d);
    });
    return { minX, minY, maxX, maxY, cx: (minX + maxX) / 2, cy: (minY + maxY) / 2 };
  }

  focusPoint() {
    if (this.building) {
      const b = this.currentBuilding();
      if (b) return { x: b.x + b.w / 2, y: b.y + b.d / 2 };
    }
    const box = this.bounds();
    return { x: box.cx, y: box.cy };
  }

  scale() {
    const w = this.canvas.clientWidth || 800;
    const h = this.canvas.clientHeight || 420;
    if (this.building) {
      const b = this.currentBuilding();
      const span = Math.max((b && b.w) || 160, (b && b.d) || 120, (b && b.h) || 70) * 2.15;
      const fit = Math.min(w * 0.58, h * 0.58) / span;
      return fit * this.zoom;
    }
    const box = this.bounds();
    const span = Math.max(box.maxX - box.minX, box.maxY - box.minY, 180);
    const fit = Math.min(w * 0.72, h * 0.78) / span;
    return fit * this.zoom;
  }

  iso(x, y, z) {
    const c = Math.cos(this.yaw), s = Math.sin(this.yaw);
    const rx = x * c - y * s;
    const ry = x * s + y * c;
    const w = this.canvas.clientWidth || 800;
    const h = this.canvas.clientHeight || 420;
    const scale = this.scale();
    const focus = this.focusPoint();
    const frx = focus.x * c - focus.y * s;
    const fry = focus.x * s + focus.y * c;
    const fx = (frx - fry) * scale;
    const fy = (frx + fry) * scale * 0.5;
    return {
      x: w / 2 + (rx - ry) * scale - fx,
      y: h / 2 + 18 + (rx + ry) * scale * 0.5 - fy - z * scale,
    };
  }

  draw() {
    const ctx = this.canvas.getContext("2d");
    const dpr = window.devicePixelRatio || 1;
    const cssW = this.canvas.clientWidth || 800;
    const cssH = this.canvas.clientHeight || 420;
    this.canvas.width = Math.floor(cssW * dpr);
    this.canvas.height = Math.floor(cssH * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, cssW, cssH);
    ctx.save();
    ctx.beginPath();
    ctx.rect(0, 0, cssW, cssH);
    ctx.clip();
    ctx.fillStyle = "rgba(20, 48, 72, 0.08)";
    ctx.fillRect(0, 0, cssW, cssH);
    this.drawGround(ctx);
    const buildings = [...(this.campus.buildings || [])].sort((a, b) => (a.x + a.y) - (b.x + b.y));
    buildings.forEach((b) => this.drawBuilding(ctx, b));
    this.drawPins(ctx);
    this.drawCompass(ctx, cssW);
    ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue("--ink") || "#102033";
    ctx.font = "700 13px Segoe UI, sans-serif";
    ctx.fillText((this.building && this.currentBuilding() && this.currentBuilding().name) || "Campus", 12, 20);
    ctx.fillText("Floor: " + this.floor + " · Zoom " + this.zoom.toFixed(2), 12, 38);
    ctx.restore();
  }

  drawGround(ctx) {
    const box = this.bounds();
    const pad = 36;
    face(ctx, [
      this.iso(box.minX - pad, box.minY - pad, 0),
      this.iso(box.maxX + pad, box.minY - pad, 0),
      this.iso(box.maxX + pad, box.maxY + pad, 0),
      this.iso(box.minX - pad, box.maxY + pad, 0),
    ], "rgba(92, 140, 92, 0.28)");
  }

  drawCompass(ctx, cssW) {
    const cx = cssW - 36, cy = 36;
    ctx.save();
    ctx.translate(cx, cy);
    ctx.rotate(this.yaw);
    ctx.fillStyle = "#c4332d";
    ctx.beginPath(); ctx.moveTo(0, -16); ctx.lineTo(5, 8); ctx.lineTo(-5, 8); ctx.closePath(); ctx.fill();
    ctx.fillStyle = "#102033";
    ctx.font = "700 11px Segoe UI, sans-serif";
    ctx.fillText("N", -4, -18);
    ctx.restore();
  }

  drawBuilding(ctx, b) {
    const peel = this.peeled(b);
    const wallH = peel ? Math.max(22, b.h * 0.42) : b.h;
    const pts = [
      this.iso(b.x, b.y, 0), this.iso(b.x + b.w, b.y, 0), this.iso(b.x + b.w, b.y + b.d, 0), this.iso(b.x, b.y + b.d, 0),
      this.iso(b.x, b.y, wallH), this.iso(b.x + b.w, b.y, wallH), this.iso(b.x + b.w, b.y + b.d, wallH), this.iso(b.x, b.y + b.d, wallH),
    ];
    face(ctx, [pts[0], pts[1], pts[5], pts[4]], shade(b.color, -18));
    face(ctx, [pts[1], pts[2], pts[6], pts[5]], shade(b.color, -32));
    face(ctx, [pts[4], pts[5], pts[6], pts[7]], peel ? shade(b.color, 36) : shade(b.color, 18));
    if (peel) {
      const roofZ = b.h + 22;
      ctx.save();
      ctx.globalAlpha = 0.38;
      face(ctx, [
        this.iso(b.x - 6, b.y - 6, roofZ),
        this.iso(b.x + b.w + 6, b.y - 6, roofZ),
        this.iso(b.x + b.w + 6, b.y + b.d + 6, roofZ),
        this.iso(b.x - 6, b.y + b.d + 6, roofZ),
      ], shade(b.color, 22));
      ctx.restore();
    }
    ctx.fillStyle = "#102033";
    ctx.font = "700 12px Segoe UI, sans-serif";
    const label = this.iso(b.x + b.w / 2, b.y + b.d / 2, (peel ? b.h + 28 : b.h + 10));
    ctx.fillText(b.name, label.x - 40, label.y);
  }

  drawPins(ctx) {
    const b = this.building ? this.currentBuilding() : null;
    if (!b || this.zoom < 1.2) return;
    const peel = this.peeled(b);
    const floorName = (!peel && this.floor === "Roof") ? "Roof" : this.floor;
    const floor = (b.floors || []).find((f) => f.label === floorName) || (b.floors || [])[0];
    if (!floor) return;
    const z = peel ? Math.max(26, b.h * 0.42) + 6 : b.h + 6;
    (floor.pins || []).forEach((p) => {
      const pt = this.iso(b.x + (p.x || 40), b.y + (p.y || 40), z);
      ctx.beginPath();
      ctx.fillStyle = p.status === "out" ? "#c62828" : p.status === "flickering" ? "#d08900" : "#0d8a4a";
      ctx.arc(pt.x, pt.y, this.selectedPin && this.selectedPin.id === p.id ? 9 : 7, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = "#102033";
      ctx.font = "700 11px Segoe UI, sans-serif";
      ctx.fillText(p.label, pt.x + 10, pt.y + 4);
      p._sx = pt.x; p._sy = pt.y;
    });
  }

  click(e) {
    const rect = this.canvas.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;
    const b = this.building ? this.currentBuilding() : null;
    if (b && this.zoom >= 1.2) {
      const peel = this.peeled(b);
      const floorName = (!peel && this.floor === "Roof") ? "Roof" : this.floor;
      const floor = (b.floors || []).find((f) => f.label === floorName) || (b.floors || [])[0];
      for (const p of (floor && floor.pins) || []) {
        if (p._sx && Math.hypot(p._sx - x, p._sy - y) < 16) {
          this.selectedPin = p;
          this.draw();
          if (this.onSelect) this.onSelect({ type: "pin", building: b, floor, pin: p });
          return;
        }
      }
    }
    let hit = null;
    for (const building of this.campus.buildings || []) {
      const c = this.iso(building.x + building.w / 2, building.y + building.d / 2, building.h / 2);
      const edge = this.iso(building.x, building.y, 0);
      const radius = Math.max(36, Math.hypot(c.x - edge.x, c.y - edge.y) * 0.85);
      if (Math.hypot(c.x - x, c.y - y) < radius) hit = building;
    }
    if (hit) {
      this.building = hit.name;
      this.zoom = Math.max(this.zoom, 1.55);
      this.floor = this.nextFloor();
      this.draw();
      if (this.onSelect) this.onSelect({ type: "building", building: hit });
    }
  }
};

function face(ctx, pts, color) {
  ctx.beginPath();
  ctx.moveTo(pts[0].x, pts[0].y);
  pts.slice(1).forEach((p) => ctx.lineTo(p.x, p.y));
  ctx.closePath();
  ctx.fillStyle = color;
  ctx.fill();
  ctx.strokeStyle = "rgba(16,32,51,0.45)";
  ctx.stroke();
}

function shade(hex, amt) {
  const n = String(hex || "#888888").replace("#", "");
  const num = parseInt(n, 16);
  const r = clamp((num >> 16) + amt, 0, 255);
  const g = clamp(((num >> 8) & 255) + amt, 0, 255);
  const b = clamp((num & 255) + amt, 0, 255);
  return "rgb(" + r + "," + g + "," + b + ")";
}

function clamp(n, a, b) { return Math.max(a, Math.min(b, n)); }
