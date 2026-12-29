import { Platform } from "react-native";

const STYLE_ELEMENT_ID = "paseo-gruvbox-chat";
const SIDE_WORK_STYLE_ID = "paseo-gruvbox-side-work";
const SIDE_WORK_BAR_SELECTOR = '[data-side-work-bar="true"]';
const SHARED_STATE_KEY = Symbol.for("paseo-gruvbox-chat.web-state");
const TIMING_LABEL_SELECTOR = '[data-testid="turn-footer-timing-label"]';
const TIMESTAMP_SELECTOR =
  '[data-testid="user-message-timestamp"], [data-testid="turn-footer-timing-label"], [data-testid="turn-footer-timing-label"] + *';
const AM_PM_RE = /\b(1[0-2]|0?[0-9]):([0-5]\d)\s*(a\.?m\.?|p\.?m\.?)(?!\w)/gi;
const AM_PM_HINT_RE = /[ap]\.?m\.?(?!\w)/i;

interface StyleNode {
  id: string;
  textContent: string;
  remove(): void;
}

interface NodeLike {
  readonly nodeType: number;
  nodeValue: string | null;
  readonly parentElement?: ElementLike | null;
  readonly childNodes?: Iterable<NodeLike>;
}

interface ShadowRootLike {
  getElementById?(id: string): StyleNode | null;
  querySelector?(selector: string): StyleNode | null;
  appendChild(node: StyleNode): unknown;
}

interface ElementLike extends NodeLike {
  readonly shadowRoot?: ShadowRootLike | null;
  matches?(selector: string): boolean;
  querySelectorAll?(selector: string): Iterable<ElementLike>;
  getAttribute?(name: string): string | null;
  setAttribute?(name: string, value: string): void;
}

interface MutationRecordLike {
  readonly type: string;
  readonly addedNodes: Iterable<NodeLike>;
  readonly target: NodeLike;
}

interface MutationObserverLike {
  observe(
    target: unknown,
    options: { childList?: boolean; subtree?: boolean; characterData?: boolean },
  ): void;
  disconnect(): void;
}

interface SharedWebState {
  refs: number;
  stopObserver: (() => void) | null;
  sideWorkCss: string;
}

declare const document:
  | {
      readonly body: ElementLike | null;
      readonly head: { appendChild(node: StyleNode): unknown } | null;
      createElement(tag: "style"): StyleNode;
      getElementById(id: string): StyleNode | null;
      querySelectorAll(selector: string): Iterable<ElementLike>;
    }
  | undefined;

declare const MutationObserver:
  | (new (callback: (records: readonly MutationRecordLike[]) => void) => MutationObserverLike)
  | undefined;

declare const requestAnimationFrame: ((cb: () => void) => number) | undefined;
declare const cancelAnimationFrame: ((id: number) => void) | undefined;

function getSharedState(): SharedWebState {
  const g = globalThis as Record<PropertyKey, unknown>;
  let state = g[SHARED_STATE_KEY] as SharedWebState | undefined;
  if (!state) {
    state = { refs: 0, stopObserver: null, sideWorkCss: "" };
    g[SHARED_STATE_KEY] = state;
  }
  return state;
}

function to24HourText(text: string): string {
  return text.replace(AM_PM_RE, (_match, rawHour: string, minute: string, rawPeriod: string) => {
    const parsed = Number(rawHour);
    let hour = parsed % 12;
    if (rawPeriod[0]?.toLowerCase() === "p") hour += 12;
    return `${String(hour).padStart(2, "0")}:${minute}`;
  });
}

/** Mutates only Text nodes (nodeType === 3) so React element trees stay intact. */
function rewriteTextNodes(node: NodeLike): void {
  if (node.nodeType === 3) {
    if (node.nodeValue && AM_PM_HINT_RE.test(node.nodeValue)) {
      const next = to24HourText(node.nodeValue);
      if (next !== node.nodeValue) node.nodeValue = next;
    }
    return;
  }
  if (!node.childNodes) return;
  for (const child of node.childNodes) {
    rewriteTextNodes(child);
  }
}

/** Marks AssistantTurnFooter containers once so CSS can keep duration + timestamp side-by-side without :has(). */
function tagFooterElement(el: ElementLike): void {
  const labelButton = el.parentElement;
  if (labelButton?.setAttribute && labelButton.getAttribute?.("data-gb-footer") !== "1") {
    labelButton.setAttribute("data-gb-footer", "1");
  }
  const footerRow = labelButton?.parentElement;
  if (footerRow?.setAttribute && footerRow.getAttribute?.("data-gb-footer-row") !== "1") {
    footerRow.setAttribute("data-gb-footer-row", "1");
  }
}

function processTimestampElement(el: ElementLike): void {
  if (el.matches?.(TIMING_LABEL_SELECTOR)) {
    tagFooterElement(el);
  }
  rewriteTextNodes(el);
}

function styleSideWorkHost(el: ElementLike, css: string): void {
  if (!css || !document) return;
  const shadow = el.shadowRoot;
  if (!shadow) return;
  let style = shadow.getElementById?.(SIDE_WORK_STYLE_ID) ?? shadow.querySelector?.(`#${SIDE_WORK_STYLE_ID}`) ?? null;
  if (!style) {
    style = document.createElement("style");
    style.id = SIDE_WORK_STYLE_ID;
    shadow.appendChild(style);
  }
  if (style.textContent !== css) {
    style.textContent = css;
  }
}

function removeSideWorkStyles(): void {
  if (!document) return;
  for (const el of document.querySelectorAll(SIDE_WORK_BAR_SELECTOR)) {
    const shadow = el.shadowRoot;
    const style = shadow?.getElementById?.(SIDE_WORK_STYLE_ID) ?? shadow?.querySelector?.(`#${SIDE_WORK_STYLE_ID}`);
    style?.remove();
  }
}

function scanSubtree(root: ElementLike): void {
  const sideWorkCss = getSharedState().sideWorkCss;
  if (sideWorkCss && root.matches?.(SIDE_WORK_BAR_SELECTOR)) {
    styleSideWorkHost(root, sideWorkCss);
  }
  if (root.matches?.(TIMESTAMP_SELECTOR)) {
    processTimestampElement(root);
  }
  if (root.querySelectorAll) {
    for (const el of root.querySelectorAll(TIMESTAMP_SELECTOR)) {
      processTimestampElement(el);
    }
    if (sideWorkCss) {
      for (const el of root.querySelectorAll(SIDE_WORK_BAR_SELECTOR)) {
        styleSideWorkHost(el, sideWorkCss);
      }
    }
  }
}

function installTimestampObserver(): () => void {
  if (!document?.body) return () => {};
  scanSubtree(document.body);

  if (typeof MutationObserver !== "function") return () => {};

  const pendingRoots = new Set<ElementLike>();
  let rafId: number | null = null;

  const flush = () => {
    rafId = null;
    for (const root of pendingRoots) {
      scanSubtree(root);
    }
    pendingRoots.clear();
  };

  const scheduleRoot = (el: ElementLike | null | undefined) => {
    if (!el) return;
    pendingRoots.add(el);
    if (rafId !== null) return;
    if (typeof requestAnimationFrame === "function") {
      rafId = requestAnimationFrame(flush);
    } else {
      flush();
    }
  };

  const observer = new MutationObserver((records) => {
    for (const record of records) {
      if (record.type === "childList") {
        for (const added of record.addedNodes) {
          if (added.nodeType === 1) {
            scheduleRoot(added as ElementLike);
          } else if (
            added.nodeType === 3 &&
            added.nodeValue &&
            AM_PM_HINT_RE.test(added.nodeValue)
          ) {
            scheduleRoot(added.parentElement);
          }
        }
      } else if (
        record.type === "characterData" &&
        typeof record.target.nodeValue === "string" &&
        AM_PM_HINT_RE.test(record.target.nodeValue)
      ) {
        scheduleRoot(record.target.parentElement);
      }
    }
  });

  observer.observe(document.body, { childList: true, subtree: true, characterData: true });

  return () => {
    observer.disconnect();
    pendingRoots.clear();
    if (rafId !== null && typeof cancelAnimationFrame === "function") {
      cancelAnimationFrame(rafId);
      rafId = null;
    }
  };
}

/**
 * Injects the Gruvbox chat stylesheet and 24h timestamp formatter on web/desktop clients.
 * Ref-counted across multi-host / overlapping reloads. No-op on iOS/Android.
 */
export function installGruvboxChatStyles(
  buildCss: () => string,
  buildSideWorkCss?: () => string,
): () => void {
  if (Platform.OS !== "web" || typeof document === "undefined" || !document.head) {
    return () => {};
  }

  const state = getSharedState();
  state.refs += 1;
  state.sideWorkCss = buildSideWorkCss ? buildSideWorkCss() : "";

  let node = document.getElementById(STYLE_ELEMENT_ID);
  if (!node) {
    node = document.createElement("style");
    node.id = STYLE_ELEMENT_ID;
    document.head.appendChild(node);
  }
  node.textContent = buildCss();

  if (state.sideWorkCss) {
    for (const el of document.querySelectorAll(SIDE_WORK_BAR_SELECTOR)) {
      styleSideWorkHost(el, state.sideWorkCss);
    }
  }

  if (!state.stopObserver) {
    state.stopObserver = installTimestampObserver();
  }

  let released = false;
  return () => {
    if (released) return;
    released = true;
    state.refs = Math.max(0, state.refs - 1);
    if (state.refs === 0) {
      state.stopObserver?.();
      state.stopObserver = null;
      state.sideWorkCss = "";
      removeSideWorkStyles();
      document?.getElementById(STYLE_ELEMENT_ID)?.remove();
    }
  };
}
