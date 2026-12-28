import { conversationRows } from "./context-sections.js";
// Ephemeral drawer state. Remote evidence never enters the Timeline model.
const messages = {
  manual: "Check visible comments in a minimized LinkedIn window using your source session.",
  loading: "Looking for this account’s comments on LinkedIn…",
  busy: "The browser is busy. Try again after collection finishes.",
  verification: "LinkedIn needs sign-in or verification. Check the source before retrying.",
  local: "Local evidence only. Check LinkedIn access and comment settings.",
  unavailable: "Could not verify this post on LinkedIn.",
  not_found: "No visible comment matched this profile. More comments may be hidden.",
  timeout: "LinkedIn took too long to respond.",
  cancelled: "Comment lookup stopped.",
  identity: "No verified profile for this activity. Check the original post.",
};

function commentNotice(status, diagnostics) {
  const { reason, cleanup } = diagnostics || {};
  let text = messages[status] || messages.local;
  if (["window_focused", "window_restored"].includes(reason)) {
    text = "The LinkedIn window came into view. Continue there or retry here.";
  } else if (["tab_moved", "tab_changed", "navigation_changed", "document_changed"].includes(reason)) {
    text = "The tab or post changed. Check the open tab or retry here.";
  } else if (reason === "tab_closed") {
    text = "The LinkedIn tab closed. Retry to check again.";
  } else if (["host_changed", "owner_changed", "host_unreachable"].includes(reason)) {
    text = "Check the AkuBridge connection before retrying.";
  } else if (reason === "reader_left") {
    text = "The previous request ended. Retry to check again.";
  }
  if (cleanup === "preserved") text += " The tab was left open.";
  return text;
}

export function commentMode(state, current) {
  if (current?.source !== "linkedin") return "";
  const rows = current.directContext.filter(v => ["feed_comment", "feed_reply"].includes(v?.kind));
  if (!rows.length || rows.some(v => v.target?.availability !== "reference_only" || v.target?.text)) return "";
  if (!rows.every(v => v.actorUrl && v.actorUrl === rows[0].actorUrl)) return "identity";
  const { settings, bridge } = state.bootstrap || {};
  const mode = settings?.linkedInCommentMode || "manual";
  const access = bridge?.actual?.sourceAccess;
  const session = state.sourceSessionReadiness?.linkedin?.state;
  if (!["manual", "on_open"].includes(mode) || !settings?.activeSources?.includes("linkedin") ||
      !bridge?.compatible || !access?.grantedSources?.includes("linkedin") ||
      !access.sources?.some(v => v.source === "linkedin" && v.ready && v.permissionGranted && v.scriptRegistered) ||
      session === "permission_required") return "local";
  if (["login_required", "challenge_required"].includes(session)) return "verification";
  return mode;
}

export function createCommentLookup({ state, bridgeApi, onChange }) {
  let active;
  function close() {
    const old = active;
    active = null;
    old?.controller?.abort();
  }
  function cancel() {
    if (!active?.controller) return;
    active.controller.abort();
    active.controller = null;
    active.status = "cancelled";
    onChange();
  }
  function open(id, current, { localRefresh = false } = {}) {
    close();
    const mode = commentMode(state, current);
    if (!mode) return;
    active = { id, current, status: localRefresh && mode === "on_open" ? "manual" : mode, openedMode: mode };
    if (mode === "on_open" && !localRefresh) void start("on_open");
  }
  async function start(intent = "manual") {
    const job = active;
    if (!job || job.controller || job.status === "found") return;
    const mode = commentMode(state, job.current);
    if (!["manual", "on_open"].includes(mode) || (intent === "on_open" && mode !== intent)) {
      job.status = mode || "local";
      onChange();
      return;
    }
    const controller = new AbortController();
    job.controller = controller;
    job.diagnostics = null;
    job.status = "loading";
    onChange();
    let result;
    try {
      const payload = await bridgeApi("/api/split-capture/actions", {
        method: "POST", instanceEpoch: state.bootstrap.instanceEpoch, signal: controller.signal,
        body: { type: "linkedin_comment", source: "linkedin", timelineId: job.id, lookupIntent: intent },
      });
      result = payload?.ok && payload.result;
    } catch (error) {
      result = { status: ({ comment_busy: "busy", capture_timeout: "timeout", comment_local: "local",
        capture_unavailable: "busy" })[error.code] || "unavailable" };
    }
    if (active !== job || controller.signal.aborted || !state.timelineContentContextDrawerOpen ||
        state.timelineContentContextActiveID !== job.id) return;
    job.controller = null;
    job.diagnostics = result?.diagnostics;
    const allowed = commentMode(state, job.current);
    if (!["manual", "on_open"].includes(allowed) || (intent === "on_open" && allowed !== intent)) {
      job.status = "local";
    } else if (result?.status === "found" && result.directContext?.length) {
      job.status = "found";
      job.rows = result.directContext;
      job.cached = result.cached;
    } else job.status = Object.hasOwn(messages, result?.status) ? result.status : "unavailable";
    onChange();
  }
  function render(list, current, renderRelation, nativeLink) {
    if (!active || active.current !== current) return;
    const { status, rows, cached } = active;
    const section = document.createElement("section");
    section.className = "linkedin-comment-lookup";
    const message = document.createElement("p");
    message.setAttribute("role", "status");
    message.tabIndex = -1;
    section.append(message);
    if (["failed", "pending"].includes(active.diagnostics?.cleanup)) {
      const warning = document.createElement("p");
      warning.setAttribute("role", "status");
      warning.textContent = "Check your windows. The temporary LinkedIn tab may still be open.";
      section.append(warning);
    }
    const mode = commentMode(state, current);
    if (status === "found" && mode === active.openedMode && ["manual", "on_open"].includes(mode)) {
      message.textContent = (cached ? "Recently checked" : "Found on LinkedIn") + " · " + rows.length +
        (rows.length === 1 ? " profile match" : " profile matches");
      const combined = conversationRows([...rows, ...current.directContext.filter(v => v.target?.kind !== "comment")]);
      list.replaceChildren(section, ...combined.map(v => renderRelation(v, "linkedin", v.target.kind === "comment")));
      return;
    }
    message.textContent = commentNotice(status, active.diagnostics);
    if (!["local", "identity", "verification", "found"].includes(status)) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "secondary";
      button.textContent = status === "loading" ? "Cancel" : status === "manual" ? "Find comment on LinkedIn" : "Retry on LinkedIn";
      button.addEventListener("click", status === "loading" ? cancel : () => void start());
      section.append(button);
    }
    if (!["manual", "loading"].includes(status) && nativeLink) section.append(nativeLink);
    list.append(section);
  }
  return { open, close, render, start, cancel };
}
