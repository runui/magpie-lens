// The native page starts before this optional module. A failed import or
// stalled worker leaves the original page in place.
function enhance() {
  try {
    const worker = new Worker("/_usage/appearance-worker.js", { type: "module" });
    const timeout = setTimeout(stop, 3000);
    function stop() {
      clearTimeout(timeout);
      worker.terminate();
    }
    worker.addEventListener("error", stop, { once: true });
    worker.addEventListener("message", ({ data }) => {
      stop();
      if (typeof data !== "string" || data.length > 128 * 1024) return;
      const style = document.createElement("style");
      style.textContent = data;
      document.head.append(style);
    }, { once: true });
  } catch {
    // A browser can decline to start a worker.
  }
}

if (document.readyState === "complete") requestAnimationFrame(enhance);
else window.addEventListener("load", () => requestAnimationFrame(enhance), { once: true });
