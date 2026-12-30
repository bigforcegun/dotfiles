# Maintenance: paseo-gruvbox-chat

## Инварианты (не сломать при починке)

- **0 `:has()`**, без `filter` и `box-shadow: inset ... 999px` в `client/styles.ts` — иначе на тикающих строках `vividly` CPU рендерера взлетает ~20×.
- Вся DOM-логика строго в `client/web.ts` под `Platform.OS === "web"`; в `tsconfig.json` нет `"DOM"` (на iOS/Android no-op).
- `MutationObserver` в `client/web.ts` меняет только `Text.nodeValue` (никогда `el.textContent` — риск `NotFoundError` в React).
- Сдвиг левой рельсы `+8px` нужен ради воздуха в split-pane; палитра согласована с `obsidian-gruvbox` и `vividly` (`PALETTE.md`).

## Хаки и зоны проверки при обновлениях

Точные селекторы и атрибуты сверять по живому коду `client/styles.ts` и `client/web.ts`.

- **Paseo:** `packages/app/src/components/message.tsx` (`userMessageStylesheet`, `AssistantTurnFooter`), `packages/app/src/components/user-message/index.tsx` (`user-message-preview-control`: непрозрачный фон и `EdgeFade` под «Show more»), `packages/app/src/agent-stream/view.tsx` (горизонтальный отступ колонки), `packages/app/src/utils/time.ts`, markdown-рендерер (`.enrm-*`), классы тем на `:root` и тема `Auto`.
- **`vividly`:** разметка строк (`[data-pmono="true"]`, структура раскрываемой кнопки) и ключи `values.customColors`.
- **`side-work`:** правило скрытия пустой пилюли `Collection · 0` в конце `client/styles.ts`.

## Sunset (когда хак можно удалить)

- CSS-подсветка Markdown/ленты — когда Paseo расширит `addTheme` (Discussion #13465).
- `MutationObserver` 24ч и `data-gb-footer*` — когда в Paseo появятся нативные 24ч и постоянный таймстамп ответа.
- Скрытие `Collection · 0` — когда `side-work` добавит настройку.

## Мимо `typecheck`

`tsc` здесь почти ничего не проверяет (`_client` не используется):
- В `client/styles.ts` ноль рабочих `:has(`; вне `client/web.ts` нет обращений к DOM.
- Глазами: Dark / Light / Paseo Auto, split-pane (иконки не касаются границы), inter-agent `user-message` (кнопка `MessageSender` без рамки), постоянный 24ч таймстамп, скрытие/показ `Collection · 0`.
- После правок CSS/observer — замерить CPU `Paseo Helper (Renderer)` с выдержкой ≥6с после `reload`.
