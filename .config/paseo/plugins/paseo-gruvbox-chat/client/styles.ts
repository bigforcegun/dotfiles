/**
 * Gruvbox chat syntax coloring & layout enhancements for Paseo Desktop/Web.
 *
 * Personal dotfiles plugin (DOM/CSS layer, no-op on native iOS/Android).
 * Palette sourced from VS Code `tomphilbin.gruvbox-themes` (Dark Medium & Light Medium),
 * paired with `obsidian-gruvbox` and `vividly` customColors.
 */

function svgDataUrl(svg: string): string {
  return `url("data:image/svg+xml,${encodeURIComponent(svg)}")`;
}

function svgMaskUrl(body: string): string {
  return svgDataUrl(`<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 16 16'>${body}</svg>`);
}

const DOMAIN_ICONS = {
  github: svgMaskUrl(
    "<path d='M8 0a8 8 0 0 0-2.5 15.6c.4.1.5-.2.5-.4v-1.5c-2 .4-2.5-.5-2.7-.9-.1-.3-.5-1-.8-1.2-.3-.1-.7-.5 0-.5.6 0 1.1.6 1.2.8.7 1.2 1.9.9 2.3.7.1-.5.3-.9.5-1.1-1.8-.2-3.6-.9-3.6-4 0-.9.3-1.6.8-2.1-.1-.2-.4-1 .1-2.1 0 0 .7-.2 2.2.8a7.6 7.6 0 0 1 4 0c1.5-1 2.2-.8 2.2-.8.5 1.1.2 1.9.1 2.1.5.5.8 1.2.8 2.1 0 3.1-1.9 3.8-3.7 4 .3.2.5.7.5 1.5v2.2c0 .2.2.5.6.4A8 8 0 0 0 8 0z'/>",
  ),
  jira: svgMaskUrl(
    "<path d='M14 1H7.5c0 1.8 1.4 3.2 3.2 3.2H12v1.3c0 1.8 1.4 3.2 3.2 3.2V2a1 1 0 0 0-1.2-1zm-3.5 3.5H4c0 1.8 1.4 3.2 3.2 3.2h1.3V9c0 1.8 1.4 3.2 3.2 3.2V5.5a1 1 0 0 0-1.2-1zM7 8H.8c0 1.8 1.4 3.2 3.2 3.2h1.3v1.3c0 1.8 1.4 3.2 3.2 3.2V9A1 1 0 0 0 7 8z'/>",
  ),
  confluence: svgMaskUrl(
    "<path d='M1.5 11.5c-.3.5-.1 1 .4 1.3l2.6 1.5c.5.3 1 .1 1.3-.4 1-1.8 2.2-1.5 4.5-.5l2.6 1.1c.5.2 1 0 1.2-.5l1-2.4c.2-.5 0-1-.5-1.2l-2.6-1.1C8 7.5 4.3 6.7 1.5 11.5zm13-7c.3-.5.1-1-.4-1.3L11.5 1.7c-.5-.3-1-.1-1.3.4-1 1.8-2.2 1.5-4.5.5L3.1 1.5c-.5-.2-1 0-1.2.5l-1 2.4c-.2.5 0 1 .5 1.2L4 6.7c4 1.8 7.7 2.6 10.5-2.2z'/>",
  ),
  slack: svgMaskUrl(
    "<path d='M4 10a1.5 1.5 0 1 1-1.5-1.5H4V10zm.8 0a1.5 1.5 0 1 1 3 0v3.8a1.5 1.5 0 1 1-3 0V10zM6.3 4a1.5 1.5 0 1 1 1.5-1.5V4H6.3zm0 .8a1.5 1.5 0 1 1 0 3H2.5a1.5 1.5 0 1 1 0-3h3.8zM12 6.3a1.5 1.5 0 1 1 1.5 1.5H12V6.3zm-.8 0a1.5 1.5 0 1 1-3 0V2.5a1.5 1.5 0 1 1 3 0v3.8zM9.7 12a1.5 1.5 0 1 1-1.5 1.5V12h1.5zm0-.8a1.5 1.5 0 1 1 0-3h3.8a1.5 1.5 0 1 1 0 3H9.7z'/>",
  ),
  grafana: svgMaskUrl(
    "<path d='M8.5 1c.2 2.2-1.8 3.3-2 5.3-.1 1 .5 1.8 1.3 2.1-.5-1.1 0-2.5 1.2-3.2-.1 1.5 1.2 2.1 1.6 3.5.5 1.7-.4 3.8-2.3 4.3 2.8-.1 5.2-2.2 5.2-5.1 0-2.5-1.7-4.5-3.4-5.7.1 1-.4 1.8-1 2.2.3-1.4-.1-2.5-.6-3.4zM5.2 4.3C3.3 5.8 2.5 7.9 2.5 9.8 2.5 12.7 4.9 15 8 15c-1.8-.5-3-2-3-3.9 0-1.4.6-2.5 1.3-3.4-.9.4-1.4-.2-1.1-3.4z'/>",
  ),
  miro: svgMaskUrl(
    "<path d='M11.6 1H9.7l1.8 3.1L8.1 1H6.2l1.8 3.8L4.6 1H2.7l1.8 4.6L2 15h1.9l2.6-8.2L5.5 15h1.9l2.6-9.1L9 15h1.9l3.1-10.3L11.6 1z'/>",
  ),
  paseo: svgMaskUrl(
    "<path d='M8 1a7 7 0 1 0 0 14A7 7 0 0 0 8 1zm0 2a5 5 0 1 1 0 10A5 5 0 0 1 8 3zm2.6 2.4L6.8 6.8 5.4 10.6l3.8-1.4 1.4-3.8z'/>",
  ),
} as const;

const OUTPUT_ICON = svgDataUrl(
  "<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 16 16' fill='none' stroke='#689d6a' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'><path d='M14 10a1.5 1.5 0 0 1-1.5 1.5H5L2 14.5V3.5A1.5 1.5 0 0 1 3.5 2h9A1.5 1.5 0 0 1 14 3.5z'/><path d='M5 6h6M5 8.5h4'/></svg>",
);

const COMPOSER_ICON = svgDataUrl(
  "<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 16 16' fill='none' stroke='#d65d0e' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'><path d='M8 13.5h6'/><path d='M11.2 2.5a1.5 1.5 0 0 1 2.1 2.1L5.8 12.1l-3 .7.7-3z'/></svg>",
);

const LIGHT_TOKENS = `
  --gb-green: #79740e;
  --gb-orange: #af3a03;
  --gb-yellow: #b57614;
  --gb-pill-yellow: #9d630c;
  --gb-red: #9d0006;
  --gb-purple: #8f3f71;
  --gb-blue: #076678;
  --gb-aqua: #427b58;
  --gb-gray: #7c6f64;
  --gb-border: #d5c4a1;
  --gb-quote-bg: rgba(143, 63, 113, 0.07);
  --gb-quote-bd: #b16286;
  --gb-table-head: #ebdbb2;
  --gb-table-odd: rgba(60, 56, 54, 0.04);
  --gb-user-bd: #d65d0e;
  --gb-user-bg: rgba(214, 93, 14, 0.08);
  --gb-user-solid: color-mix(in srgb, #d65d0e 8%, var(--colors-surface0));
  --gb-pill-fg: #fbf1c7;
  --gb-line-hover: rgba(60, 56, 54, 0.06);
  --gb-quote-hover: rgba(143, 63, 113, 0.12);
  --gb-pop-bg: #f2e5bc;
  --gb-pop-fg: #3c3836;
  --gb-pop-muted: #7c6f64;
  --gb-pop-hover: rgba(60, 56, 54, 0.09);
  --gb-pop-input: #fbf1c7;
  --gb-pop-accent: #d65d0e;
  --gb-pop-accent-hover: #af3a03;
  --gb-pop-accent-fg: #fbf1c7;
  --gb-pop-chip-bg: rgba(66, 123, 88, 0.14);
`;

const FILE_BADGES: ReadonlyArray<{ exts: readonly string[]; label: string; colorVar: string }> = [
  { exts: ["ts"], label: "TS", colorVar: "--gb-blue" },
  { exts: ["tsx"], label: "TSX", colorVar: "--gb-blue" },
  { exts: ["js", "mjs", "cjs", "jsx"], label: "JS", colorVar: "--gb-pill-yellow" },
  { exts: ["json", "jsonc"], label: "JSON", colorVar: "--gb-pill-yellow" },
  { exts: ["md", "mdx"], label: "MD", colorVar: "--gb-green" },
  { exts: ["sh", "zsh", "bash"], label: "SH", colorVar: "--gb-aqua" },
  { exts: ["py"], label: "PY", colorVar: "--gb-orange" },
  { exts: ["yml", "yaml", "toml"], label: "YML", colorVar: "--gb-purple" },
  { exts: ["css", "scss"], label: "CSS", colorVar: "--gb-purple" },
  { exts: ["html"], label: "HTML", colorVar: "--gb-orange" },
  { exts: ["sql"], label: "SQL", colorVar: "--gb-aqua" },
];

const VIVIDLY_ROW = '[data-testid="agent-chat-scroll"] [data-plugin-row="true"] [data-pmono="true"]';
const USER_BUBBLE = '[data-testid="user-message"] > div:first-child > div:not([data-testid]):not([role="button"])';
const LOCAL_FILE_LINK =
  'a[href]:not([href^="http" i]):not([href^="mailto:" i]):not([href^="tel:" i]):not([href^="#"]):not([href^="paseo://" i])';

function buildFileBadgeRules(): string {
  return FILE_BADGES.map(({ exts, label, colorVar }) => {
    const selectors = exts
      .map((ext) => `&[href$=".${ext}" i], &[href*=".${ext}:" i], &[href*=".${ext}#" i]`)
      .join(", ");
    return `    ${selectors} { --gb-ext: "${label}"; --gb-pill: var(${colorVar}); }`;
  }).join("\n");
}

export function buildGruvboxChatCss(): string {
  return `
:root {
  --gb-green: #b8bb26;
  --gb-orange: #fe8019;
  --gb-yellow: #fabd2f;
  --gb-pill-yellow: #fabd2f;
  --gb-red: #fb4934;
  --gb-purple: #d3869b;
  --gb-blue: #83a598;
  --gb-aqua: #8ec07c;
  --gb-gray: #928374;
  --gb-border: #504945;
  --gb-quote-bg: rgba(211, 134, 155, 0.08);
  --gb-quote-bd: #b16286;
  --gb-table-head: #3c3836;
  --gb-table-odd: rgba(235, 219, 178, 0.03);
  --gb-user-bd: #d65d0e;
  --gb-user-bg: rgba(214, 93, 14, 0.10);
  --gb-user-solid: color-mix(in srgb, #d65d0e 10%, var(--colors-surface0));
  --gb-pill-fg: #282828;
  --gb-line-hover: rgba(235, 219, 178, 0.065);
  --gb-quote-hover: rgba(211, 134, 155, 0.14);
  --gb-pop-bg: #32302f;
  --gb-pop-fg: #ebdbb2;
  --gb-pop-muted: #a89984;
  --gb-pop-hover: rgba(235, 219, 178, 0.10);
  --gb-pop-input: #282828;
  --gb-pop-accent: #d65d0e;
  --gb-pop-accent-hover: #fe8019;
  --gb-pop-accent-fg: #fbf1c7;
  --gb-pop-chip-bg: rgba(142, 192, 124, 0.16);
}

:root:is(.light, .pluginLight) {${LIGHT_TOKENS}}

/* Support Paseo's built-in adaptive "Auto" theme, which omits .light/.dark classes and follows prefers-color-scheme */
@media (prefers-color-scheme: light) {
  :root:not(.dark, .darkTeal, .pluginDark, .darkZinc, .darkMidnight, .darkClaude, .darkGhostty, .darkNikus, .darkPureBlack) {${LIGHT_TOKENS}}
}

/* User message bubble: left-aligned on the main rail with uniform 1px warm border (excludes MessageSender button) */
[data-testid="user-message"] {
  justify-content: flex-start !important;
  > div:first-child {
    align-items: flex-start !important;
  }
}
${USER_BUBBLE} {
  border: 1px solid color-mix(in srgb, var(--gb-user-bd) 42%, transparent) !important;
  background: var(--gb-user-bg) !important;
  border-top-right-radius: 16px !important;
  border-top-left-radius: 4px !important;
}
/* "Show more" strip of a collapsed prompt: opaque twin of the translucent bubble fill */
[data-testid="user-message-preview-control"] {
  background: var(--gb-user-solid) !important;
  stop { stop-color: var(--gb-user-solid) !important; }
}
[data-testid="user-message-trailing-row"] {
  align-self: flex-start !important;
}

/* Markdown syntax highlighting (Gruvbox Dark/Light Medium) */
.enrm-text {
  isolation: isolate;

  /* Heading ladder: H1-H2 Green -> H3 Aqua -> H4 Blue -> H5-H6 Gray */
  h1 {
    color: var(--gb-green) !important;
    border-bottom: 1px solid color-mix(in srgb, var(--gb-green) 35%, transparent);
    padding-bottom: 4px;
  }
  h2 { color: var(--gb-green) !important; }
  h3 { color: var(--gb-aqua) !important; }
  h4 { color: var(--gb-blue) !important; }
  :is(h5, h6) { color: var(--gb-gray) !important; }

  /* Emphasis, quotes, lists, tables, rules (inline code intentionally keeps Paseo's native style) */
  :is(strong, b) { color: var(--gb-orange) !important; }
  :is(em, i) { color: var(--gb-purple) !important; }
  :is(del, s) { color: var(--gb-gray) !important; }
  hr { border-color: var(--gb-border) !important; }

  blockquote, .enrm-admonition {
    isolation: isolate;
  }
  blockquote {
    border-inline-start: 3px solid var(--gb-quote-bd) !important;
    background: var(--gb-quote-bg) !important;
    border-radius: 0 6px 6px 0 !important;
    transition: background-color 0.1s;
    &:hover { background-color: var(--gb-quote-hover) !important; }
  }
  blockquote p { color: var(--gb-purple) !important; }

  li::marker { color: var(--gb-blue) !important; font-weight: 600; }

  /* Reading-ruler hover highlight per paragraph / heading / list item / table row (zero :has() for scroll perf) */
  p:not(li p):not(blockquote p):not(.enrm-admonition p),
  :is(h1, h2, h3, h4, h5, h6):not(blockquote *):not(li *) {
    margin-inline: -6px;
    padding-inline: 6px;
    border-radius: 5px;
    transition: background-color 0.1s;
    &:hover { background-color: var(--gb-line-hover); }
  }
  /* Extend hover plate under the outside ::marker so bullets/numbers highlight together with list text */
  li {
    position: relative;
    &::before {
      content: "";
      position: absolute;
      inset-block: -1px;
      inset-inline: -26px -6px;
      border-radius: 5px;
      pointer-events: none;
      z-index: -1;
      transition: background-color 0.1s;
    }
    &[style*="list-style"]::before {
      inset-inline-start: -6px;
    }
    &:hover::before {
      background-color: var(--gb-line-hover);
    }
  }

  table th {
    background: var(--gb-table-head) !important;
    color: var(--gb-green) !important;
    border-color: var(--gb-border) !important;
  }
  table td { border-color: var(--gb-border) !important; }
  table tbody tr:nth-child(odd) td { background: var(--gb-table-odd) !important; }
  table tbody tr:hover td { background-color: var(--gb-line-hover) !important; }

  /* Links base + host-anchored domain vector icons (HTTP/HTTPS only so local paths never collide) */
  a[href] { color: var(--gb-aqua) !important; }

  a[href^="http" i]:is(
    [href^="https://github.com/" i],
    [href^="http://github.com/" i],
    [href*=".atlassian.net/browse/" i],
    [href^="https://jira." i],
    [href^="http://jira." i],
    [href*=".atlassian.net/wiki/" i],
    [href^="https://confluence." i],
    [href^="http://confluence." i],
    [href^="https://slack.com/" i],
    [href*=".slack.com/" i],
    [href^="https://grafana." i],
    [href^="http://grafana." i],
    [href^="https://miro.com/" i],
    [href^="https://www.miro.com/" i],
    [href^="https://paseo.sh/" i]
  )::before {
    content: "";
    display: inline-block;
    width: 13px;
    height: 13px;
    margin-right: 4px;
    vertical-align: -2px;
    background: currentColor;
    -webkit-mask: var(--gb-ico) center / contain no-repeat;
    mask: var(--gb-ico) center / contain no-repeat;
  }

  a:is([href^="https://github.com/" i], [href^="http://github.com/" i]) { color: var(--gb-orange) !important; --gb-ico: ${DOMAIN_ICONS.github}; }
  a:is([href^="https://" i][href*=".atlassian.net/browse/" i], [href^="https://jira." i], [href^="http://jira." i]) { color: var(--gb-blue) !important; --gb-ico: ${DOMAIN_ICONS.jira}; }
  a:is([href^="https://" i][href*=".atlassian.net/wiki/" i], [href^="https://confluence." i], [href^="http://confluence." i]) { color: var(--gb-aqua) !important; --gb-ico: ${DOMAIN_ICONS.confluence}; }
  a:is([href^="https://slack.com/" i], [href^="https://" i][href*=".slack.com/" i]) { color: var(--gb-purple) !important; --gb-ico: ${DOMAIN_ICONS.slack}; }
  a:is([href^="https://grafana." i], [href^="http://grafana." i]) { color: var(--gb-orange) !important; --gb-ico: ${DOMAIN_ICONS.grafana}; }
  a:is([href^="https://miro.com/" i], [href^="https://www.miro.com/" i]) { color: var(--gb-yellow) !important; --gb-ico: ${DOMAIN_ICONS.miro}; }
  a[href^="https://paseo.sh/" i] { color: var(--gb-green) !important; --gb-ico: ${DOMAIN_ICONS.paseo}; }

  /* Local/workspace file links + extension mini-badges (excludes web, mailto, tel, hash, paseo://) */
  ${LOCAL_FILE_LINK} {
    color: var(--gb-orange) !important;
    &::before {
      content: var(--gb-ext);
      display: inline-block;
      width: auto;
      height: auto;
      -webkit-mask: none;
      mask: none;
      font: 700 9px/1 ui-monospace, SFMono-Regular, Menlo, monospace;
      padding: 2px 3.5px;
      margin-right: 4px;
      border-radius: 3px;
      vertical-align: 1px;
      color: var(--gb-pill-fg);
      background: var(--gb-pill);
      letter-spacing: 0.02em;
    }
${buildFileBadgeRules()}
  }
}

/* Always show turn end timestamp alongside duration in AssistantTurnFooter (tagged by client/web.ts, zero :has(), zero hover flicker) */
[data-gb-footer="1"] > * {
  width: auto !important;
  margin-left: 0 !important;
  opacity: 1 !important;
}
[data-gb-footer="1"] > :nth-child(2) {
  margin-left: 6px !important;
  &::before {
    content: "· ";
    opacity: 0.6;
  }
}

/* Hover highlight for Vividly rows scoped strictly to chat timeline plugin rows */
${VIVIDLY_ROW} > [role="button"][aria-expanded]:hover,
${VIVIDLY_ROW} > div > [role="button"][aria-expanded]:hover {
  border-radius: 8px;
  background-image: linear-gradient(var(--gb-line-hover), var(--gb-line-hover));
}

/* IDE left-gutter rail for Vividly activity icons, assistant reply output icon, user bubble & composer */
@media (min-width: 760px) {
  /* +8px rail inset keeps ~7px breathing room from split-pane borders (Paseo's 24px left pad - 17px icon) */
  ${VIVIDLY_ROW} {
    margin-left: -25px !important;
  }
  ${VIVIDLY_ROW} > div > [role="button"][aria-expanded] {
    padding-left: 0 !important;
  }

  [data-testid="assistant-message"] {
    padding-left: 8px !important;
    &:hover > :first-child::before {
      background-color: rgba(104, 157, 106, 0.28);
    }

    > :first-child {
      position: relative !important;
      &::before {
        content: "";
        position: absolute;
        left: -25px;
        top: 3px;
        width: 18px;
        height: 18px;
        border-radius: 5px;
        background: ${OUTPUT_ICON} center / 12px no-repeat, rgba(104, 157, 106, 0.16);
        pointer-events: none;
      }
    }
  }

  [data-gb-footer-row="1"] {
    padding-left: 8px !important;
  }

  [data-testid="user-message"] {
    padding-left: 8px !important;
  }
  ${USER_BUBBLE} {
    position: relative !important;
    &::before {
      content: "";
      position: absolute;
      left: -26px;
      top: 2px;
      width: 18px;
      height: 18px;
      border-radius: 5px;
      background: ${COMPOSER_ICON} center / 12px no-repeat, rgba(214, 93, 14, 0.16);
      pointer-events: none;
    }
  }

  [data-testid="message-input-root"] {
    position: relative !important;
    margin-left: 8px !important;
    &::before {
      content: "";
      position: absolute;
      left: -25px;
      top: 2px;
      width: 18px;
      height: 18px;
      border-radius: 5px;
      background: ${COMPOSER_ICON} center / 12px no-repeat, rgba(214, 93, 14, 0.15);
      opacity: 0.65;
      transition: opacity 0.15s, background-color 0.15s;
      pointer-events: none;
    }
    &:focus-within::before {
      opacity: 1;
      background-color: rgba(214, 93, 14, 0.26);
    }
  }

  [data-testid="composer-fullscreen"] [data-testid="message-input-root"] {
    margin-left: 0 !important;
    &::before {
      display: none;
    }
  }
}

/* Hide side-work's empty "Collection · 0" composer pill (reappears automatically when > 0 items collected) */
[data-testid^="plugin-composer-pill-side-work-side-collection-"][aria-label$="· 0"],
[role="button"][aria-label="Collection · 0"] {
  display: none !important;
}

/* Style side-work's slotted prompt textarea in Gruvbox */
[data-side-work-bar="true"] > textarea {
  background: var(--gb-pop-input) !important;
  color: var(--gb-pop-fg) !important;
  border: 1px solid var(--gb-border) !important;
  border-radius: 7px !important;
}
`.trim();
}

/** Injected into side-work's open Shadow DOM (`[data-side-work-bar="true"]`); inherits `--gb-*` vars from `:root`. */
export function buildSideWorkShadowCss(): string {
  return `
.shell {
  background: var(--gb-pop-bg, #32302f) !important;
  color: var(--gb-pop-fg, #ebdbb2) !important;
  border: 1px solid var(--gb-border, #504945) !important;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.32) !important;
}
button {
  color: var(--gb-pop-fg, #ebdbb2) !important;
}
button:hover {
  background: var(--gb-pop-hover, rgba(235, 219, 178, 0.10)) !important;
}
button.primary {
  background: var(--gb-pop-accent, #d65d0e) !important;
  color: var(--gb-pop-accent-fg, #fbf1c7) !important;
}
button.primary:hover {
  background: var(--gb-pop-accent-hover, #fe8019) !important;
}
.tray {
  border-top-color: var(--gb-border, #504945) !important;
  color: var(--gb-pop-muted, #a89984) !important;
}
.chip {
  background: var(--gb-pop-chip-bg, rgba(142, 192, 124, 0.16)) !important;
  color: var(--gb-aqua, #8ec07c) !important;
}
.tray-clear {
  color: var(--gb-red, #fb4934) !important;
}
.prompt-wrap {
  border-top-color: var(--gb-border, #504945) !important;
}
.hint {
  color: var(--gb-pop-muted, #a89984) !important;
}
.status {
  color: var(--gb-aqua, #8ec07c) !important;
}
`.trim();
}
