# Gruvbox Chat — палитра и синергия с Vividly

Единая цветовая система для Paseo Desktop/Web, построенная поверх **VS Code `tomphilbin.gruvbox-themes`** (`Gruvbox Dark (Medium)` + `Gruvbox Light (Medium)`) и согласованная с темой `obsidian-gruvbox`.

> **Примечание:** `paseo-gruvbox-chat` — личный dotfiles-плагин для Desktop/Web (DOM/CSS-слой без регистраторов `PluginClientContext`, не для публичного реестра Paseo; на iOS/Android безопасно отключается как no-op). Поддерживает как `obsidian-gruvbox` (`.pluginLight`/`.pluginDark`), так и встроенную тему Paseo `Auto` (`prefers-color-scheme`).

---

## 1. Базовые каналы Gruvbox

Каждый семантический канал имеет три ступени яркости:
- **Dark (`Bright`)** — для тёмного фона (`#282828`), используется в `:root`.
- **Light (`Faded`)** — для светлого фона (`#f9f5d7`), используется в `:root:is(.light, .pluginLight)`.
- **Neutral / Mid** — средняя ступень, читаемая на **обоих** фонах (используется для маркеров и в `vividly`, где `customColors` принимает один hex на обе темы).

| Канал | Роль в VS Code | Dark (`Bright`) | Light (`Faded`) | Neutral / Mid (`vividly`) |
| --- | --- | --- | --- | --- |
| **Green** | Strings, Diff Inserted, Filenames | `#b8bb26` | `#79740e` | `#98971A` |
| **Orange** | Modules, IDs, Tag High | `#fe8019` | `#af3a03` | `#D65D0E` |
| **Yellow** | Types, Classes, Diff Changed | `#fabd2f` | `#b57614` | `#C58817` |
| **Red** | Keywords, Errors, Diff Deleted | `#fb4934` | `#9d0006` | `#E04438` *(3.55:1 dark / 3.77:1 light)* |
| **Purple** | Language Constants, Quotes | `#d3869b` | `#8f3f71` | `#B16286` |
| **Blue** | Variables, Tags, List Punctuation | `#83a598` | `#076678` | `#458588` |
| **Aqua** | Functions, Operators, Hyperlinks | `#8ec07c` | `#427b58` | `#689D6A` |
| **Gray** | Comments, Separators, Line numbers | `#928374` | `#7c6f64` | `#928374` |

---

## 2. Подсветка чата (`paseo-gruvbox-chat` → `client/styles.ts`)

### Структура Markdown
| Элемент | Канал / цвет | Примечание |
| --- | --- | --- |
| `h1`, `h2` | **Green** (`#b8bb26` / `#79740e`) | У `h1` тонкая нижняя черта |
| `h3` | **Aqua** (`#8ec07c` / `#427b58`) | Лесенка уровней |
| `h4` | **Blue** (`#83a598` / `#076678`) | Лесенка уровней |
| `h5`, `h6`, `del`, `s` | **Gray** (`#928374` / `#7c6f64`) | Вторичный текст и зачёркнутое |
| `strong`, `b` | **Orange** (`#fe8019` / `#af3a03`) | Ключевые акценты в тексте |
| `em`, `i` | **Purple** (`#d3869b` / `#8f3f71`) | Спокойный курсив (красный оставлен только под ошибки) |
| `` `inline code` `` | *Нативный стиль Paseo* | Намеренно не переопределяется |
| `blockquote` | **Purple** (`#b16286` полоса + tint + текст) | Совпадает с `Markdown Quoted` в VS Code |
| `li::marker` | **Blue** (`#83a598` / `#076678`) | Маркеры списков |
| `table th` / `td` | Шапка `#3c3836` / `#ebdbb2`, текст **Green**, мягкая зебра | Границы `#504945` / `#d5c4a1` |

### Ссылки и файловые бейджи
- **Базовые веб-ссылки:** **Aqua**
- **Доменные SVG-иконки:**
  - `github.com` — **Orange**
  - `jira.` / `atlassian.net/browse` — **Blue**
  - `confluence.` / `atlassian.net/wiki` — **Aqua**
  - `slack.com` — **Purple**
  - `grafana.` — **Orange**
  - `miro.com` — **Yellow**
  - `paseo.sh` — **Green**
- **Локальные файловые ссылки (исключая `http`, `mailto:`, `tel:`, `#`, `paseo://`):** текст **Orange** + цветные мини-бейджи:
  - `TS`, `TSX` — **Blue**
  - `JS`, `JSON` — **Yellow** (`#fabd2f` dark / `#9d630c` light для читаемости на светлом)
  - `MD` — **Green**
  - `SH`, `SQL` — **Aqua**
  - `PY`, `HTML` — **Orange**
  - `YML`, `CSS` — **Purple**

### Блоки чата и IDE-gutter (`>= 760px`)
Вся левая рельса сдвинута на `+8px` вправо, чтобы в узких сплит-панелях между разделителем и иконками оставалось ~`7px` воздуха:
- **`user-message`:** прижат к левому краю (вместе со строкой таймстампа/Rewind, кнопка `MessageSender` исключена), ровная `1px`-рамка (`#d65d0e` @ 42%) с уголком `top-left: 4px`, тёплая подложка (`rgba(214, 93, 14, 0.10)` dark / `0.08` light) и оранжевая плитка `PenLine` `18×18` в левом gutter (`left: -26px` внутри рамки → `-17px` от края колонки).
- **`vividly`:** ограничен плагин-строками чата (`[data-testid="agent-chat-scroll"] [data-plugin-row="true"] [data-pmono="true"]`); сдвиг `-25px` + `padding-left: 0` у `headerButton` → иконки на `-17px`, текст на `+8px`; ховер накладывается через `background-image: linear-gradient(var(--gb-line-hover), var(--gb-line-hover))`.
- **`assistant-message`:** `padding-left: 8px`, иконка вывода `18×18` в **Neutral Aqua** (`#689d6a` на `rgba(104, 157, 106, 0.16)`) на `left: -25px` (`-17px` от края); на ховер подсвечивается конкретный абзац (`p`), заголовок (`h1–h4`), пункт списка (`li`), цитата или строка таблицы (`rgba(235, 219, 178, 0.065)` dark / `rgba(60, 56, 54, 0.06)` light, без `:has()` ради скорости скролла).
- **Футер ответа (`AssistantTurnFooter`):** `client/web.ts` помечает контейнер атрибутами `data-gb-footer="1"` / `data-gb-footer-row="1"` (без `:has()`), поэтому длительность и время окончания хода (`Worked for 29s · 22:43`) всегда видны рядом без прыжка на ховере и выровнены на `+8px` вместе с кнопками Copy/Fork; `client/web.ts` на лету переводит таймстампы из `AM/PM` / `a.m.` / `p.m.` / `h11` в 24ч `HH:MM` (изменяя только `Text`-узлы и переиспользуя один ref-counted observer).
- **Композер (`message-input-root`):** `margin-left: 8px`, та же оранжевая плитка `PenLine` `18×18` на `left: -25px` (`top: 2px`), `opacity: 0.65` в покое и `1` при `:focus-within` (скрыта в полноэкранном режиме).

---

## 3. Палитра `vividly` (`~/.paseo/plugin-settings/vividly/display.json`)

Все 22 ключа `values.customColors`, согласованные с каналами выше:

### Статусы
| Ключ | Hex | Канал | Смысл |
| --- | --- | --- | --- |
| `running` | `#458588` | Blue | Идёт выполнение |
| `runningAnimation` | `#458588` | Blue | Анимация активной строки |
| `waiting` | `#C58817` | Yellow | Ожидание ввода / аппрува |
| `completed` | `#98971A` | Green | Успешно завершено |
| `failed` | `#E04438` | Red | Ошибка |
| `canceled` | `#928374` | Gray | Отменено |

### Категории действий
| Ключ | Hex | Канал | Связь с VS Code Gruvbox |
| --- | --- | --- | --- |
| `read` | `#458588` | Blue | Пассивное чтение / переменные |
| `list` | `#458588` | Blue | Просмотр списков/директорий |
| `search` | `#689D6A` | Aqua | Поиск / навигация |
| `web` | `#689D6A` | Aqua | Веб-запросы (`Hyperlinks`) |
| `browser` | `#689D6A` | Aqua | Действия в браузере |
| `edit` | `#C58817` | Yellow | Правка файла (`Diff Changed`) |
| `skill` | `#C58817` | Yellow | Загрузка скила |
| `write` | `#98971A` | Green | Создание/запись файла (`Diff Inserted`) |
| `plan` | `#98971A` | Green | Планирование (структура, как Headings) |
| `shell` | `#D65D0E` | Orange | Команды терминала (сильный акцент) |
| `ask` | `#D65D0E` | Orange | Вопрос пользователю (`Tag High`) |
| `paseo` | `#D65D0E` | Orange | Нативные инструменты Paseo |
| `think` | `#B16286` | Purple | Мысли (`Markdown Quoted` / мета) |
| `agent` | `#B16286` | Purple | Субагенты / оркестрация |
| `mcp` | `#B16286` | Purple | Внешние MCP-инструменты |
| `other` | `#928374` | Gray | Прочие операции |

### Готовый JSON-блок для `vividly` (`values.customColors`)

```json
{
  "runningAnimation": "#458588",
  "running": "#458588",
  "waiting": "#C58817",
  "completed": "#98971A",
  "failed": "#E04438",
  "canceled": "#928374",
  "think": "#B16286",
  "read": "#458588",
  "list": "#458588",
  "edit": "#C58817",
  "write": "#98971A",
  "shell": "#D65D0E",
  "search": "#689D6A",
  "web": "#689D6A",
  "browser": "#689D6A",
  "agent": "#B16286",
  "plan": "#98971A",
  "ask": "#D65D0E",
  "mcp": "#B16286",
  "paseo": "#D65D0E",
  "skill": "#C58817",
  "other": "#928374"
}
```
