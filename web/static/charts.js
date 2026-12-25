window.StockChart = class StockChart {
  constructor(canvas, series, valueKey, color) {
    this.canvas = canvas;
    this.series = series || [];
    this.valueKey = valueKey || "work_orders";
    this.color = color || "#0b7a4b";
    this.end = this.series.length;
    this.window = Math.min(30, this.series.length || 1);
    this.drag = null;
    this.hover = null;
    this.bind();
    this.draw();
  }

  bind() {
    this.canvas.addEventListener("wheel", (e) => {
      e.preventDefault();
      const next = Math.round(this.window * (e.deltaY > 0 ? 1.15 : 0.87));
      this.window = Math.max(1, Math.min(this.series.length, next));
      this.draw();
    }, { passive: false });
    this.canvas.addEventListener("pointerdown", (e) => {
      this.drag = { x: e.clientX, end: this.end };
      this.canvas.setPointerCapture(e.pointerId);
    });
    this.canvas.addEventListener("pointermove", (e) => {
      const rect = this.canvas.getBoundingClientRect();
      const x = e.clientX - rect.left;
      if (this.drag) {
        const dx = e.clientX - this.drag.x;
        const shift = Math.round(-dx / Math.max(rect.width, 1) * this.window);
        this.end = clamp(this.drag.end + shift, this.window, this.series.length);
      }
      this.hover = this.pointAt(x, rect.width);
      this.draw();
    });
    this.canvas.addEventListener("pointerup", () => { this.drag = null; });
    this.canvas.addEventListener("pointerleave", () => { this.hover = null; this.draw(); });
  }

  setRange(code) {
    const map = { "1D": 1, "1W": 7, "1M": 30, "3M": 90, "1Y": 365, All: this.series.length };
    this.window = Math.max(1, Math.min(this.series.length, map[code] || 30));
    this.end = this.series.length;
    this.draw();
  }

  visible() {
    const start = Math.max(0, this.end - this.window);
    return this.series.slice(start, this.end);
  }

  pointAt(x, width) {
    const pts = this.visible();
    if (!pts.length) return null;
    const i = clamp(Math.round((x / Math.max(width, 1)) * (pts.length - 1)), 0, pts.length - 1);
    return pts[i];
  }

  draw() {
    const ctx = this.canvas.getContext("2d");
    const dpr = window.devicePixelRatio || 1;
    const cssW = this.canvas.clientWidth || 640;
    const cssH = this.canvas.clientHeight || 220;
    this.canvas.width = Math.floor(cssW * dpr);
    this.canvas.height = Math.floor(cssH * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, cssW, cssH);
    const pts = this.visible();
    const pad = 28;
    ctx.strokeStyle = "rgba(16,32,51,0.18)";
    ctx.beginPath();
    ctx.moveTo(pad, 8);
    ctx.lineTo(pad, cssH - pad);
    ctx.lineTo(cssW - 8, cssH - pad);
    ctx.stroke();
    if (!pts.length) {
      ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue("--muted") || "#3b5168";
      ctx.font = "12px Segoe UI, sans-serif";
      ctx.fillText("No history yet", pad, 20);
      return;
    }
    const max = Math.max(...pts.map((p) => Number(p[this.valueKey]) || 0), 1);
    ctx.beginPath();
    pts.forEach((p, i) => {
      const x = pts.length === 1 ? cssW / 2 : pad + (i / Math.max(pts.length - 1, 1)) * (cssW - pad - 10);
      const y = (cssH - pad) - ((Number(p[this.valueKey]) || 0) / max) * (cssH - pad - 16);
      if (i === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
    });
    ctx.strokeStyle = this.color;
    ctx.lineWidth = 2.4;
    ctx.stroke();
    ctx.fillStyle = this.color;
    pts.forEach((p, i) => {
      if (pts.length > 90 && i % 4) return;
      const x = pts.length === 1 ? cssW / 2 : pad + (i / Math.max(pts.length - 1, 1)) * (cssW - pad - 10);
      const y = (cssH - pad) - ((Number(p[this.valueKey]) || 0) / max) * (cssH - pad - 16);
      ctx.beginPath();
      ctx.arc(x, y, pts.length === 1 ? 5 : 2.4, 0, Math.PI * 2);
      ctx.fill();
    });
    ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue("--muted") || "#3b5168";
    ctx.font = "12px Segoe UI, sans-serif";
    const label = (p) => p.hour || p.day || "";
    if (pts.length === 24) {
      [0, 6, 12, 18, 23].forEach((i) => {
        const text = label(pts[i]);
        const x = pad + (i / 23) * (cssW - pad - 10);
        const left = i === 23 ? Math.max(pad, cssW - 8 - ctx.measureText(text).width) : Math.max(pad, x - 14);
        ctx.fillText(text, left, cssH - 8);
      });
    } else {
      ctx.fillText(label(pts[0]), pad, cssH - 8);
      ctx.fillText(label(pts[pts.length - 1]), cssW - 88, cssH - 8);
    }
    if (this.hover) {
      ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue("--ink") || "#102033";
      ctx.fillText(label(this.hover) + " · " + this.valueKey + " " + this.hover[this.valueKey], pad, 16);
    }
  }
};

function clamp(n, a, b) { return Math.max(a, Math.min(b, n)); }
