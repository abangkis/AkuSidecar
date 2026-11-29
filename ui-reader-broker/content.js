// This isolated-world capture listener is the only native-host trigger.
// No window message or synthetic click can manufacture user activation.
if (window === window.top && location.pathname === "/" && !window.__akuReaderBrokerContentInstalledV1) {
  // Content-script reinjection must not add another helper to the same click.
  window.__akuReaderBrokerContentInstalledV1 = true;
  // The native startup capability is acknowledgement-only. Capture the exact
  // launch URL before the page watchdog removes its fragment, so this same tab
  // can perform one quiet navigation retry without creating or foregrounding
  // another window. The service worker never exposes or logs this value.
  const startupURL = /^#aku-startup=[a-f0-9]{64}$/.test(location.hash) ? location.href : "";
  // Call immediately inside the trusted event; convert synchronous runtime
  // exceptions to rejections without deferring user activation to another task.
  const sendMessage = (message) => {
    try { return Promise.resolve(chrome.runtime.sendMessage(message)); }
    catch (error) { return Promise.reject(error); }
  };
  let latestHelper = null;
  const publishHelper = () => {
    try {
      if (latestHelper) window.postMessage({ type: "AKU_BROWSER_READER_HELPER_STATUS", ...latestHelper }, location.origin);
    } catch { /* Diagnostics must not affect a click or its reply. */ }
  };
  chrome.runtime.onMessage?.addListener((message, sender) => {
    if (sender.id !== chrome.runtime.id || message?.type !== "AKU_BROWSER_READER_HELPER_STARTED"
        || !latestHelper || latestHelper.requestId !== message.requestId || latestHelper.outcome !== "pending") return;
    latestHelper = { requestId: message.requestId, phase: "helper_start", outcome: "pending" };
    publishHelper();
  });
  const finishHelper = (requestId, diagnostic) => {
    if (latestHelper?.requestId !== requestId) return;
    let phase = latestHelper.phase, outcome = "result_unknown";
    if (diagnostic?.phase === "helper_result" && ["accepted", "rejected", "transport_error"].includes(diagnostic.outcome)) {
      phase = "helper_result";
      outcome = diagnostic.outcome;
    } else if (diagnostic?.phase === "broker_admission" && diagnostic.outcome === "rejected") {
      phase = "broker_admission";
      outcome = "rejected";
    } else if (phase === "broker_dispatch" && diagnostic?.phase === "broker_dispatch" && diagnostic.outcome === "transport_error") {
      outcome = "transport_error";
    }
    latestHelper = { requestId, phase, outcome };
    publishHelper();
  };
  const reportStage = (phase) => window.postMessage({
    type: "AKU_BROWSER_READER_BROKER_DIAGNOSTIC", phase,
    brokerRevision: "listener-first-v1",
  }, location.origin);
  // Availability only, never authorization: no message can launch the host.
  const announceReady = () => {
    reportStage("broker_listener_ready");
    window.postMessage({ type: "AKU_BROWSER_READER_BROKER_READY" }, location.origin);
  };
  window.addEventListener("message", (event) => {
    if (event.source !== window || event.origin !== location.origin) return;
    if (event.data?.type === "AKU_BROWSER_READER_BROKER_PROBE") announceReady();
    if (event.data?.type === "AKU_BROWSER_GET_READER_HELPER_STATUS") publishHelper();
  });
  document.addEventListener("click", (event) => {
    if (!event.isTrusted || event.defaultPrevented || event.button !== 0 || document.visibilityState !== "visible") return;
    const link = event.target?.closest?.("a[data-aku-native-post]");
    if (!link) return;
    // A disabled collection/pending link must not start another native helper.
    if (link.dataset.akuNativeWait) return;
    const source = link.dataset.akuNativePost;
    const requestId = "broker_" + crypto.randomUUID().replaceAll("-", "");
    // The existing bubble handler reads/clears this before enqueueing exactly
    // the same source/URL/request ID. Starting the helper now preserves the
    // direct-child-of-foreground-UI eligibility window.
    link.dataset.akuReaderRequest = requestId;
    const request = { requestId, source, url: link.href };
    const response = sendMessage({ ...request, includeHelperDiagnostic: true });
    latestHelper = { requestId, phase: "broker_dispatch", outcome: "pending" };
    publishHelper();
    void response.then((value) => {
      const wrapped = value != null && Object.hasOwn(value, "helperReply");
      const reply = wrapped ? value.helperReply : value;
      finishHelper(requestId, wrapped ? value.diagnostic : null);
      if (!reply?.ok) throw new Error(reply?.message || "Native reader broker failed.");
    }, (error) => {
      finishHelper(requestId, { phase: "broker_dispatch", outcome: "transport_error" });
      throw error;
    }).catch((error) => {
      window.postMessage({ type: "AKU_BROWSER_NATIVE_POST_OPEN_FAILED", requestId, source, message: String(error?.message ?? error) }, location.origin);
    });
    // The app's bubble handler consumes this exact ID only after it admits the
    // click. Its own preventDefault is not a rejection signal. If another
    // handler blocked the event or the app declined it, retire only this helper.
    setTimeout(() => {
      const consumed = (link.dataset.akuReaderRequestsConsumed ?? "").split(",");
      if (consumed.includes(requestId)) {
        const remaining = consumed.filter((id) => id !== requestId);
        if (remaining.length) link.dataset.akuReaderRequestsConsumed = remaining.join(",");
        else delete link.dataset.akuReaderRequestsConsumed;
        return;
      }
      if (link.dataset.akuReaderRequest === requestId) delete link.dataset.akuReaderRequest;
      window.postMessage({
        type: "AKU_BROWSER_CANCEL_NATIVE_POST_BROKER",
        requestId, source, url: request.url,
      }, location.origin);
    }, 0);
  }, true);
  announceReady();
  if (startupURL) {
    let applicationReady = false;
    void sendMessage({ type: "AKU_BROWSER_UI_STARTUP_WATCH", startupUrl: startupURL }).catch(() => reportStage("broker_startup_error"));
    window.addEventListener("aku-startup-stage", (event) => {
      if (event.detail !== "ready" || applicationReady) return;
      applicationReady = true;
      void sendMessage({ type: "AKU_BROWSER_UI_STARTUP_READY" }).catch(() => reportStage("broker_startup_error"));
    });
    setTimeout(() => {
      if (applicationReady) return;
      void sendMessage({ type: "AKU_BROWSER_UI_STARTUP_RECOVER", startupUrl: startupURL }).catch(() => reportStage("broker_startup_error"));
    }, 8_000);
  }

}
