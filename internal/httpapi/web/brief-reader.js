import { briefRevision } from "./brief-evidence.js";
import { composeBrief } from "./brief-patterns.js";
import { drawBrief } from "./brief-view.js";
import { mountBriefContext } from "./brief-context.js";

// The element's lifetime follows the card, including wholesale page replacement,
// collapsed duplicate reports and the side pane. No global per-post cache.
function registerReader() {
  if (customElements.get("aku-brief")) return;
  const pending = new Set();
  let frame = null;
  // Intersection delivery can follow the first paint. Read geometry together
  // before writing any card, then rely on one observer for ordinary scrolling.
  function firstPaint() {
    frame = null;
    const visible = [];
    for (const reader of pending) {
      const box = reader.getBoundingClientRect();
      if (box.width && box.height && box.bottom > 0 && box.top < innerHeight &&
          box.right > 0 && box.left < innerWidth) visible.push(reader);
    }
    pending.clear();
    for (const reader of visible) reader.show();
  }
  const observer = globalThis.IntersectionObserver && new IntersectionObserver(records => {
    for (const {target, isIntersecting} of records) {
      if (!target.isConnected) continue;
      if (isIntersecting) target.show();
      else target.release();
    }
  });
  customElements.define("aku-brief", class extends HTMLElement {
    connectedCallback() {
      if (this.requested || !observer) this.show();
      else if (!document.hidden) {
        pending.add(this);
        frame ??= requestAnimationFrame(firstPaint);
      }
      observer?.observe(this);
    }

    show() {
      if (this.releaseContext) return;
      const revision = briefRevision(this.entry);
      if (!this.revision || !revision.every((value, i) => this.revision[i] === value)) {
        this.revision = revision;
        this.view = composeBrief(this.entry);
        this.parts = drawBrief(this, this.entry, this.view, this.helpers);
      }
      this.releaseContext = mountBriefContext(this, this.entry, this.view, this.parts, this.helpers);
    }

    release() {
      this.releaseContext?.();
      this.releaseContext = null;
    }

    disconnectedCallback() {
      pending.delete(this);
      observer?.unobserve(this);
      this.release();
    }
  });
}

export function createBriefReader(entry, helpers) {
  const shell = document.createElement("div");
  shell.className = "item-layout-view brief-layout";
  let reader;
  return {
    shell,
    render(visible, requested) {
      shell.classList.toggle("hidden", !visible);
      if (!visible) {
        reader?.remove();
        return;
      }
      if (!reader) {
        registerReader();
        reader = document.createElement("aku-brief");
        reader.entry = entry;
        reader.helpers = helpers;
      }
      reader.requested = requested;
      shell.append(reader);
    }
  };
}
