// The host document owns this timer even when the extension never starts.
(() => {
  if (window !== window.top || !["http://127.0.0.1:11122", "http://localhost:11122"].includes(location.origin)
      || location.pathname !== "/split-capture-host" || !/^#[a-f0-9]{64}$/.test(location.hash)) return;
  const initialURL = location.href;
  const status = document.getElementById("split-capture-status");
  if (!status) return;
  const lifetime = new AbortController();
  const missing = () => !lifetime.signal.aborted && location.href === initialURL && status.dataset.akuScriptStarted !== "1";
  window.addEventListener("load", () => {
    const check = async () => {
      if (!missing()) return;
      try {
        const response = await fetch("/api/bridge/split-capture/host-recovery", {
          method: "POST", headers: { "X-Aku-Capture-Instance": location.hash.slice(1) },
          signal: AbortSignal.any([lifetime.signal, AbortSignal.timeout(5000)]),
          redirect: "error", cache: "no-store", referrerPolicy: "no-referrer",
        });
        if (!response.ok) throw new Error();
        const { outcome } = await response.json();
        if (!missing()) return;
        if (outcome === "reload_granted") { location.reload(); return; }
        if (outcome === "reload_budget_spent") {
          status.textContent = "AkuBridge still has not started after the capture host recovery attempt. Check the extension in the capture profile.";
          return;
        }
        if (outcome === "bootstrap_observed") {
          status.textContent = "This capture document has no AkuBridge script. Sidecar already recorded a bootstrap for this capture instance.";
          return;
        }
        throw new Error();
      } catch {
        if (missing()) status.textContent = "AkuBridge has not started. The capture host could not confirm a recovery attempt.";
      }
    };
    // The document_start script marks the host by DOMContentLoaded. Give
    // Chrome a short grace period after load, independent of worker CONNECT.
    const timer = setTimeout(check, 2_000);
    window.addEventListener("pagehide", () => { clearTimeout(timer); lifetime.abort(); }, { once: true });
  }, { once: true });
})();
