// Print sheet helper (same-origin so CSP script-src 'self' allows it).
document.addEventListener("DOMContentLoaded", () => {
  const btn = document.getElementById("print-btn");
  if (btn) btn.addEventListener("click", () => window.print());
  const params = new URLSearchParams(location.search);
  if (params.get("print") === "1") {
    window.addEventListener("load", () => window.print());
  }
});
