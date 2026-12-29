# Maintenance: paseo-obsidian-gruvbox

## Инварианты и связи

- Палитра синхронизирована с `paseo-gruvbox-chat` и `vividly` (`../paseo-gruvbox-chat/PALETTE.md`); `paseo-gruvbox-chat` также опирается на `.pluginLight`/`.pluginDark`.
- В светлой теме `ring` держится тёмным (фокус + читаемость `terminal.brightBlack`), `foregroundExtraMuted` — ≥4:1 на `sidebarSelected`.

## Хаки и зоны проверки при обновлениях

- **`registerAuto` (`index.client.tsx`):** при смене темы ОС синхронно делает `removeAuto()` → `addTheme({ id: "auto", ... })`. Предполагает, что Paseo не сбрасывает выбранную тему в момент удаления активной.
- **Paseo:** проверять `PluginThemeColors` и деривацию токенов в `packages/app/src/theme/derive-colors.ts` (в т.ч. `ring` → `terminal.brightBlack`).

## Sunset

- `registerAuto` и `watchScheme` — когда `client.addTheme` поддержит адаптивные (light + dark) темы.

## Мимо `typecheck`

- Выбрать `Obsidian Gruvbox Auto`, переключить light/dark на macOS — убедиться, что тема не слетает на встроенную и палитра обновляется мгновенно.
