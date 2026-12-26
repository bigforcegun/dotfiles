# Поиск по дотфайлам: замеры

Контекст: [[2026-12-27-semantic-code-search]]. Замеры 26.12.2026 на Apple M4, на копии репозитория (668 файлов в git, 5,8 МБ).

## Методика

15 вопросов на английском к реальным файлам дотфайлов. Эталонные файлы записаны до запуска поиска. Считается место первого эталонного файла в выдаче. У `rg` ранжирования нет, файлы сортировались по числу совпадений.

Ограничения: вопросы, эталоны и шаблоны `rg` составлял один агент, выборка мала. Разница в один-два вопроса ничего не доказывает. Почти все вопросы про код, а не про заметки.

## Результат

| Инструмент | Файлов в индексе | Топ-1 | Топ-5 | Топ-10 |
|---|---|---|---|---|
| `zg`, модель `potion-code-16m-v2` | 647 | 7 | 11 | **15** |
| **`semble` 0.9.2 + `.sembleignore`, `--content all`** | 623 | 6 | 12 | **14** |
| `semble` 0.9.2 + `.sembleignore`, без флага | 355 | 9 | 12 | 13 |
| `rg --hidden` | 664 | 3 | 8 | 11 |
| `zg`, многоязычная модель | — | 4 | 7 | 11 |
| `semble` 0.9.2 без конфига | 428 | 2 | 5 | 6 |
| `rg` по умолчанию | 132 | 4 | 5 | 5 |

`semble` 0.3.4 с тем же конфигом дал те же 14 из 15, без флага тоже 14.

## Выводы

- **Решает охват файлов, а не алгоритм.** `semble` без конфига промахнулся 9 раз, и каждый раз нужного файла не было в индексе.
- **Обычный `rg` видел 132 файла из 668**: остальные лежат в скрытых путях.
- **Запросы нужны на английском.** На русском 0–2 из 15, находятся русские заметки вместо кода.
- **Markdown в индексе вытесняет код** из первых мест: без него топ-1 вырос с 6 до 9. Но ответ, лежащий в `.md`, без него не найти.
- **`rg` шумит на общих словах**: до 63 тысяч символов на запрос, у `zg` максимум 8 тысяч.
- **Отрицание `semble` не понимает**: на запрос о запрете установки пакетов первым вернул скрипт установки.

## Вопросы и места

`semble` — 0.9.2 с итоговым `.sembleignore` и `--content all`. Прочерк — нет в топ-10.

| # | Вопрос | Эталон | semble | zg |
|---|---|---|---|---|
| 1 | where is shell history protected from being truncated | `.zshrc` | 4 | 7 |
| 2 | detect whether the shell was started by an AI agent or a human | `.zshenv` | 1 | 1 |
| 3 | switch terminal theme when macOS toggles dark mode | `bin/dark_mode_notify_hook`, `bin/alacritty_auto_theme`, `bin/tmux_auto_theme`, `Library/LaunchAgents/ke.bou.dark-mode-notify.plist` | 8 | 7 |
| 4 | block commit when staged changes contain secrets | `.githooks/pre-commit` | 2 | 5 |
| 5 | change tmux background color when connecting to production over ssh | `.zsh/ssh.zsh` | 3 | 1 |
| 6 | which model should Explore subagents use | `.rulesync-global/.rulesync/rules/41-claude-subagent-models.md` | 9 | 8 |
| 7 | kill processes when memory is low and which processes to avoid killing | `etc/default/earlyoom` | — | 7 |
| 8 | fix cpu stuck at low clock speed after suspend | `etc/systemd/system/clock_mod_fix.service`, `bin/zero_clock_mod_msr` | 1 | 1 |
| 9 | trash duplicate files in Downloads | `.maid/rules.rb` | 2 | 2 |
| 10 | create symlinks in Obsidian vault from a checklist note | `bin/bfg-vault` | 1 | 1 |
| 11 | match file paths against rule glob patterns | `agents/rule-loader/internal/engine/match.go` | 3 | 1 |
| 12 | how is model output speed in tokens per second computed | `.config/paseo/plugins/paseo-pulseline/client/output-rate.ts` | 1 | 5 |
| 13 | node repulsion physics in the agent graph | `.config/paseo/plugins/paseo-graph/client/physics.ts` | 1 | 1 |
| 14 | mute the microphone with a notification | `bin/mac_mute_mic` | 1 | 1 |
| 15 | which MCP servers belong to the dev profile | `.mcpproxy/mcp_config.json` | 3 | 2 |

## Цена

| Операция | Время | Пик памяти |
|---|---|---|
| `rg --hidden` | 0,02–0,04 с | 7 МБ |
| `semble` 0.9.2, запрос из CLI | 0,5–0,8 с | 218 МБ |
| `zg`, запрос без демона | 0,30 с | 470 МБ |
| `zg`, запрос после правки файла | 3,7 с | 543 МБ |
| `zg`, полная индексация | 5,1 с | 558 МБ |
| `zg`, прогретый демон | 0,03–0,1 с | 380–490 МБ постоянно |

На диске: `zg` 173 МБ (программа 108, модель 32, индекс 33), `semble` около 208 МБ.

## Источник

Чат Paseo `66059020`, 26.12.2026. Таблицы сверены с сырыми результатами стенда.
