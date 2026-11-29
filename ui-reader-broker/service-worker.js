const uiOrigins = new Set(["http://127.0.0.1:11122", "http://localhost:11122"]);
const startupURLs = new Map();
const startupReady = new Set();
const recoveryAttempted = new Set();

// This extension observes the Chrome-to-helper boundary, including failures before Sidecar receipt.
function reportHelperEvent(event) {
  try {
    console.info("aku_reader_broker", event);
  } catch { /* Console delivery must never change a native click or its reply. */ }
}

function uiSender(sender) {
  try {
    const url = new URL(sender.url);
    return sender.id === chrome.runtime.id && sender.frameId === 0 && Number.isInteger(sender.tab?.id)
      && uiOrigins.has(url.origin) && url.pathname === "/";
  } catch {
    return false;
  }
}

function validStartupURL(value, sender) {
  try {
    const url = new URL(value);
    const senderURL = new URL(sender.url);
    return uiOrigins.has(url.origin) && url.origin === senderURL.origin && url.pathname === "/"
      && /^#aku-startup=[a-f0-9]{64}$/.test(url.hash);
  } catch {
    return false;
  }
}

chrome.tabs.onRemoved.addListener((tabId) => {
  startupURLs.delete(tabId);
  startupReady.delete(tabId);
  recoveryAttempted.delete(tabId);
});

chrome.runtime.onMessage.addListener((message, sender, reply) => {
  // Older content scripts expect the native reply directly. Opt-in clients
  // receive that same reply alongside the worker's own categorical observation.
  let diagnostic = { phase: "broker_admission", outcome: "rejected" };
  const respond = (value) => reply(message?.includeHelperDiagnostic === true
    ? { helperReply: value, diagnostic } : value);
  const recordHelper = (event) => {
    diagnostic = { phase: event.phase, outcome: event.outcome ?? "pending" };
    reportHelperEvent(event);
    if (event.phase === "helper_start" && message.includeHelperDiagnostic === true && sender.documentId) {
      // Defer notification so the native call retains its original activation timing.
      void Promise.resolve().then(() => chrome.tabs.sendMessage(sender.tab.id, {
        type: "AKU_BROWSER_READER_HELPER_STARTED", requestId: event.requestId,
      }, { documentId: sender.documentId })).catch(() => {});
    }
  };
  void (async () => {
    if (!uiSender(sender)) throw new Error("Reader click origin rejected.");
    const tabId = sender.tab.id;
    if (message?.type === "AKU_BROWSER_UI_STARTUP_WATCH") {
      if (!validStartupURL(message.startupUrl, sender)) throw new Error("UI startup recovery origin rejected.");
      if (!startupURLs.has(tabId)) startupURLs.set(tabId, message.startupUrl);
      return { ok: true };
    }
    if (message?.type === "AKU_BROWSER_UI_STARTUP_READY") {
      startupReady.add(tabId);
      startupURLs.delete(tabId);
      return { ok: true };
    }
    if (message?.type === "AKU_BROWSER_UI_STARTUP_RECOVER") {
      if (!validStartupURL(message.startupUrl, sender) || startupURLs.get(tabId) !== message.startupUrl) {
        throw new Error("UI startup recovery capability rejected.");
      }
      if (startupReady.has(tabId) || recoveryAttempted.has(tabId)) return { ok: true, retried: false };
      recoveryAttempted.add(tabId);
      // Same tab, same window, same profile. tabs.update performs the proven
      // Ctrl+R-equivalent navigation without creating or activating a window.
      await chrome.tabs.update(tabId, { url: message.startupUrl });
      return { ok: true, retried: true };
    }
    if (!/^broker_[a-f0-9]{32}$/.test(message?.requestId ?? "")) {
      throw new Error("Reader click origin rejected.");
    }
    const tab = await chrome.tabs.get(tabId);
    const window = await chrome.windows.get(tab.windowId);
    if (!tab.active || !window.focused) throw new Error("AkuBrowser UI must be active.");
    // sendNativeMessage launches a fresh executable for each explicit click.
    // Keep diagnostics free of the native URL and browser capability data.
    const startedAt = performance.now();
    recordHelper({ requestId: message.requestId, phase: "helper_start" });
    try {
      const result = await chrome.runtime.sendNativeMessage("com.akubrowser.reader_activation", {
        requestId: message.requestId, source: message.source, url: message.url,
      });
      recordHelper({
        requestId: message.requestId,
        phase: "helper_result",
        outcome: result?.ok === true ? "accepted" : "rejected",
        failureKind: result?.ok === true ? undefined
          : result?.message === "Reader broker is unavailable or busy" ? "pipe_busy"
          : result?.message === "AkuBrowser UI must remain foreground" ||
            result?.message === "Reader intent expired or UI foreground changed" ? "ui_foreground_changed" : "other",
        focusCategory: ["none", "exact_reader", "ui", "other"].includes(result?.focusCategory)
          ? result.focusCategory : undefined,
        readerVisible: typeof result?.readerVisible === "boolean" ? result.readerVisible : undefined,
        readerMinimized: typeof result?.readerMinimized === "boolean" ? result.readerMinimized : undefined,
        elapsedMs: Math.round(performance.now() - startedAt),
      });
      return result;
    } catch (error) {
      recordHelper({
        requestId: message.requestId,
        phase: "helper_result",
        outcome: "transport_error",
        elapsedMs: Math.round(performance.now() - startedAt),
      });
      throw error;
    }
  })().then(respond, (error) => respond({ ok: false, message: String(error?.message ?? error) }));
  return true;
});
