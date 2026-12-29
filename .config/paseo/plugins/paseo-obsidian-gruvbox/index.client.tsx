import type { PluginClientContext } from "@getpaseo/plugin/client";
import type { PluginCleanup, PluginThemeColors } from "@getpaseo/plugin";
import { Appearance } from "react-native";

/**
 * Gruvbox for Paseo, mapped from the Obsidian "Obsidian gruvbox" theme (insanum, v0.2.1):
 * `.theme-dark` / `.theme-light` background, text, and accent variables.
 *
 * Paseo has no "follow system" mode for contributed themes: each theme is fixed to one
 * `appearance`. The Auto theme works around that by re-registering itself under the same id
 * with the other palette when the OS color scheme changes. Paseo stores only the theme id, so
 * the selection survives the swap and the app re-applies it with the new appearance.
 */

// Obsidian .theme-dark:
//   background-primary dark0 #282828 · sidebar dark0-hard #1d2021 · dark1 #3c3836
//   text-normal light0 #fbf1c7 · text-muted light2 #d5c4a1 · text-faint gray #928374
//   text-accent neutral-orange #d65d0e
const dark: PluginThemeColors = {
  background: "#282828", // dark0
  // Paseo dark: raised = workspace surface + popovers, control = inputs/controls.
  raised: "#32302f", // dark0-soft
  control: "#3c3836", // dark1
  border: "#504945", // dark2: stays distinct against control (#3c3836) & raised (#32302f)
  foreground: "#fbf1c7", // light0
  mutedForeground: "#d5c4a1", // light2
  foregroundExtraMuted: "#928374", // gray: sidebar timestamps, tertiary metadata
  ring: "#bdae93", // light3: focus outline, terminal bright black
  accent: "#d65d0e", // neutral-orange
  sidebar: "#1d2021", // dark0-hard: recessed sidebar clearly separated from chat canvas
  sidebarHover: "#282828", // dark0
  sidebarSelected: "#3c3836", // dark1
  surface3: "#46413e", // neutral chips, secondary buttons, bubbles
  surface4: "#504945", // dark2: tracks & stronger states
};

// Obsidian .theme-light:
//   background-primary light0-hard #f9f5d7 · sidebar light1 #ebdbb2
//   text-normal dark0 #282828 · text-muted dark2 #504945 · text-faint dark4 #7c6f64
//   text-accent neutral-orange #d65d0e
const light: PluginThemeColors = {
  background: "#f9f5d7", // light0-hard
  raised: "#f2e5bc", // light0-soft
  control: "#ebdbb2", // light1
  border: "#d5c4a1", // light2 (background-modifier-border)
  foreground: "#282828", // dark0
  mutedForeground: "#504945", // dark2
  foregroundExtraMuted: "#665c54", // dark3: >=4:1 on sidebarSelected (#d5c4a1)
  ring: "#7c6f64", // dark4: >=4.4:1 focus outline & legible terminal brightBlack
  accent: "#d65d0e", // neutral-orange
  sidebar: "#ebdbb2", // light1: warm parchment sidebar separated from #f9f5d7 canvas
  sidebarHover: "#dfcca0",
  sidebarSelected: "#d5c4a1", // light2
  surface3: "#e2d0a3", // neutral chips, secondary buttons, bubbles
  surface4: "#d5c4a1", // light2: tracks & stronger states
};

type Scheme = "light" | "dark";

interface MediaQueryLike {
  readonly matches: boolean;
  addEventListener(type: "change", listener: (event: { matches: boolean }) => void): void;
  removeEventListener(type: "change", listener: (event: { matches: boolean }) => void): void;
}

/** Subscribes to the OS color scheme. Prefers matchMedia on web/desktop, else RN Appearance. */
function watchScheme(onChange: (scheme: Scheme) => void): { initial: Scheme; stop: () => void } {
  // tsconfig has no DOM lib; matchMedia exists only in the web/desktop client.
  const { matchMedia } = globalThis as { matchMedia?: (query: string) => MediaQueryLike };
  const media = typeof matchMedia === "function" ? matchMedia("(prefers-color-scheme: dark)") : null;
  if (media) {
    const listener = (event: { matches: boolean }) => onChange(event.matches ? "dark" : "light");
    media.addEventListener("change", listener);
    return {
      initial: media.matches ? "dark" : "light",
      stop: () => media.removeEventListener("change", listener),
    };
  }
  const subscription = Appearance.addChangeListener(({ colorScheme }) =>
    onChange(colorScheme === "light" ? "light" : "dark"),
  );
  return {
    initial: Appearance.getColorScheme() === "light" ? "light" : "dark",
    stop: () => subscription.remove(),
  };
}

export default function contribute(client: PluginClientContext): PluginCleanup {
  const removeDark = client.addTheme({
    id: "dark",
    name: "Obsidian Gruvbox Dark",
    appearance: "dark",
    colors: dark,
  });
  const removeLight = client.addTheme({
    id: "light",
    name: "Obsidian Gruvbox Light",
    appearance: "light",
    colors: light,
  });

  let stopped = false;
  let current: Scheme | null = null;
  let removeAuto: PluginCleanup = () => {};
  const registerAuto = (scheme: Scheme) => {
    if (stopped || scheme === current) return;
    removeAuto();
    current = scheme;
    removeAuto = client.addTheme({
      id: "auto",
      name: "Obsidian Gruvbox Auto",
      appearance: scheme,
      colors: scheme === "dark" ? dark : light,
    });
  };

  const watcher = watchScheme(registerAuto);
  registerAuto(watcher.initial);

  return () => {
    stopped = true;
    watcher.stop();
    removeAuto();
    removeLight();
    removeDark();
  };
}
