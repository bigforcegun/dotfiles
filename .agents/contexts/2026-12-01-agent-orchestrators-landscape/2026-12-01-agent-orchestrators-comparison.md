# Agent orchestrators: сравнение функций (2026-12-01)

[[2026-12-01-agent-orchestrators-landscape]]

Источник списка: Obsidian, `Public/🔭 LLM Agents orchestration.md`, раздел «Локалхост» (14 пунктов).

## Метод

- herdr и Paseo разобраны напрямую: README, `docs/`, LICENSE, `gh api`, сайт herdr.dev.
- Остальные 12 инструментов исследовали 4 параллельных субагента (sonnet). Источники: `gh api`, README, `docs/` в shallow-клонах `/tmp/agent-tools-research/*`, сайты документации.
- Ключевые утверждения субагентов перепроверены по файлам клонов (см. «Проверено оркестратором»).
- Ни один инструмент не устанавливался и не запускался. Всё ниже описывает заявленное в документации, а не наблюдаемое поведение.

## Семейства

Классифицировано по основному каналу связи инструмента с агентом.

- **inside-harness** — инструмент сам является агентом или встраивается внутрь харнеса агента: плагин, хуки, MCP, коннектор.
- **outside-terminal** — инструмент владеет терминалом (PTY или tmux) и запускает в нём CLI агента. UI агента остаётся нативным.
- **api-plugins** — инструмент управляет агентом через протокол или SDK (Claude Agent SDK, Codex app-server, ACP, OpenCode server) и рисует собственный UI (ленту сообщений).
- **hybrid** — по умолчанию терминал, плюс структурированный чат для части агентов.

Вторая ось — **источник статуса агента** (working / blocked / done):

- скрейпинг экрана: herdr TUI, claude-squad, Solo;
- хуки, которые инструмент вписывает в конфиг агента: Orca, Paradev, Xirp;
- протокол, о котором агент сообщает сам: OSC 7501 (herdr-core), события SDK/ACP (вся группа api-plugins), presence-шина (Cotal).

## Сводная таблица

| Инструмент | Семейство | Форм-фактор | Как подключает агента | Статус агента | Worktree | Diff/PR | Mobile/remote | Агент→агент | Расписания/трекеры | Лицензия/цена | Телеметрия | ⭐ |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| **Paseo** | api-plugins | desktop (Electron) + web + mobile + CLI, daemon | Claude SDK, Codex, ACP, провайдеры-плагины | события протокола | да (основной сценарий) | да | нативные iOS/Android, E2E-relay, Tailscale | да, кросс-провайдер | schedules/heartbeats (по skill) | Apache-2.0, бесплатно | нет | 26.4k |
| **herdr** (TUI) | outside-terminal | TUI, 1 Rust-бинарник, сервер | владеет PTY | скрейпинг экрана + интеграции | `herdr worktree` | нет (плагины) | SSH-клиент, сторонние web/mobile | да (CLI/socket, wait blocked) | нет | Apache-2.0, бесплатно | не найдено | 53.7k |
| **herdr-core + app** | outside-terminal | GPU desktop + mobile + `hc` | владеет PTY | только OSC 7501 | не найдено | нет | официальный mobile через SSH/Tailscale, без relay | да (parent/child, templates) | нет | Apache-2.0, бесплатно | app: вкл. по умолчанию | 3.7k/1k |
| **Orca** | hybrid | desktop (Electron) + mobile + CLI + Remote Server | PTY + нативный чат (ACP — вывод, не подтверждено) | хуки в конфиге агента | да | да (review + PR + checks) | iOS/Android, Remote Orca Server, Tailscale | да (experimental: Run/Tasks/Dispatch) | Orca Bots: Slack/Linear/GitHub → PR | MIT, Enterprise | анонимная, opt-out | 147k |
| **Superset → Paradev** | hybrid | desktop (macOS; Linux exp.) + iOS/Android + CLI + MCP + SDK, cloud workspaces | терминал с хуками + чат через ACP (Claude, Codex, OpenCode, Pi) | хуки в конфиге агента (`superset-hooks`) | да | да (inline review, PR, checks, merge) | mobile + Paradev Relay (Pro) | да (CLI/MCP/skills, race agents) | Automations (Pro): cron, Slack/Linear/Sentry/webhook | MIT; Free / Pro $20 / Team $60 / Ultra $200 | не найдено | 17k |
| **Solo** (soloterm) | outside-terminal | desktop (Tauri), менеджер процессов | терминал — «source of truth» | эвристика по терминалу | да | не найдено | нет | да (MCP spawn/wait, таймеры) | нет (cron через CLI) | закрытый; Free / Pro $99/год | Aptabase + Sentry | — |
| **Xirp** (Spotify) | outside-terminal | macOS desktop, beta | persistent terminal + хуки | хуки (Working/Waiting/Queued/…) | да | review panel, PR нет | нет | parent-сессии (механизм не описан) | нет | закрытый, бесплатная beta | вкл. по умолчанию | — |
| **T3 Code** | api-plugins | desktop + web + mobile + CLI `t3` | Claude Agent SDK, Codex app-server, ACP | события провайдера | да | да (diff, inline review, PR) | iOS/Android, T3 Connect relay, Tailscale | да (`delegate_task`, workflows) | да (scheduled, webhooks, issue/PR) | MIT, лимиты машин через T3 Chat | вкл., opt-out | 84.9k |
| **OpenChamber** | api-plugins | desktop + web/PWA + VS Code + mobile | OpenCode server (+ Claude Agent SDK) | события OpenCode + классификатор Jev | да | да (+ GitLab/Gitea/Gerrit) | PWA, iOS (TestFlight), E2E relay, SSH | да (control tool, multi-run 5 моделей) | да (cron, Linear/GitHub) | MIT, Patreon | install ID при update-check | 13.4k |
| **bb** (getbb.app) | api-plugins | desktop (Electron) + web + mobile + CLI + HTTP API | Claude Agent SDK, Codex app-server, ACP | события тредов | да | PR-статус (плагин) | web, mobile, `bb connect` / Tailscale | да (manager-треды, workflows) | cron (automations) | MIT, бесплатно | анонимная, opt-out | 6.2k |
| **claude-squad** | outside-terminal | TUI (Go) | tmux | скрейпинг pane (строки промптов) | да | diff-вкладка, commit/push | нет | нет | нет | AGPL-3.0 | не найдено | 8.9k |
| **Cotal** | inside-harness (hybrid) | CLI + TUI + desktop + Cloud | коннекторы внутри агентов (plugin/hooks/app-server) + шина NATS | presence, публикуемый коннектором | нет | нет | web dashboard (read-only), Cloud | да — ядро продукта (pub/sub, Cotal Lang) | Linear | Apache-2.0, Cloud free plan | вкл., opt-out | 0.4k |
| **OpenHands** («Agent Canvas») | api-plugins | web + CLI + Electron + Docker, Cloud | свой агент + ACP-агенты (stdio JSON-RPC) | события ACP/conversation (вывод) | частично (Docker на разговор) | git control bar | web, self-host | child conversations (не проверено) | да (automation: cron, webhooks, Slack/GitHub/Linear) | MIT, Cloud/Enterprise | PostHog | 94.6k |
| **symphony** (OpenAI) | api-plugins | daemon (Elixir), спецификация + прототип | Codex app-server (stdio) | события app-server, stall-таймаут | per-issue workspace через хуки | через скиллы агента | dashboard + JSON API | агент на каждую задачу | опрос трекера: Linear/GitHub/Jira/Asana/GitLab | Apache-2.0, только Codex | нет | 28.2k |
| **ruflo** (ex claude-flow) | inside-harness | плагин Claude Code + MCP + CLI + консоль/TUI | `init` кладёт агентов/хуки/MCP в проект | Mission Control читает сессии | нет | diff в консоли | web-консоль | да — ядро (swarm, 98 ролей) | loop-workers (таймер) | MIT; платные ruPro/ruOS | не найдено | 82.7k |

## Карточки (сверх таблицы)

### Paseo
Daemon плюс клиенты (Electron, Expo, CLI). TypeScript SDK `@getpaseo/client`. Плагины работают на демоне и показываются во всех клиентах, включая телефон. Голосовой режим. Docker с web UI. Смена модели и режима на лету (provider options). Локально установлена версия 0.18.2.

### herdr
С 29 октября 2026 года это три продукта: TUI `herdr` (v0.9.5, со своим сервером), `herdr-core` (`hc`) и `herdr-app` (GPUI + libghostty, моды на JS, интерфейс правит агент). **TUI и app/core не делят сессии.** TUI распознаёт состояние около 23 агентов по манифестам экрана (`src/detect/manifests/`). `hc` принципиально не угадывает: только OSC 7501 (Program Status Protocol). После перезагрузки процессы не выживают; выживают раскладка и resume через OSC 7577. Около 2k плагинов TUI. Сторонние клиенты: Moshi, Heeler, ColliePWA, herdr-web-ui.

### Orca (stablyai/orca)
147k звёзд при дате создания 2026-03 — так отдаёт `gh api` (перепроверено). Встроенный браузер с Design Mode. Cloud VM на worktree по `orca.yaml` (Vercel Sandbox, Fly, Modal; experimental). Computer-use через CLI.

### Superset → Paradev (superset-sh/superset → ParadevAI/Paradev)
Переименован; CLI по-прежнему `superset`. Стабильного релиза нет: только Desktop Canary и CLI latest (pre-release). 22 встроенных агента. Режим «race agents» (один промпт в несколько worktree). Встроенный браузер с Design mode. README предупреждает, что worktree — не sandbox. Модельные вызовы через Paradev не проксируются.

### Solo (soloterm.com)
Закрытый код, Tauri. Free: до 4 проектов и 20 процессов. Pro $99/год, до 3 устройств, онлайн-проверка лицензии. MCP-сервер и локальный HTTP API. Позиционируется как менеджер процессов для агентов и dev-стека, а не редактор.

### Xirp (Spotify)
Закрытый код, только macOS, public beta (по WebSearch — с 2026-08-10; не проверено). Связан со Spotify Portal (Backstage) через MCP. Версия v0.67.0 от 2026-11-13. Внутреннее имя — `CHIRP_TELEMETRY`. Remote и SSH явно не поддерживаются.

### T3 Code (pingdotgg)
Внешние агенты управляют T3 через MCP с OAuth (`/mcp`). Есть Labs-workflows (durable TS-скрипты). Без `t3 service install` закрытие последнего окна гасит сервер.

### OpenChamber
Это UI поверх OpenCode (не от команды OpenCode): «uses OpenCode to run coding agents… solid API». Changes Walkthrough — AI-тур по диффу. Классификатор **Jev** проверяет каждую реплику и подсказывает, что работа завершена (см. [[2026-09-23-jev-decision-model]]).

### bb (get-bb/bb, Terragon Labs)
Около 50 плагинов, многие базовые функции вынесены в плагины. Bridge-протокол провайдеров: JSON-RPC по stdio. Режимы окружения: worktree, checkout, personal workspace, modal-sandbox. API помечен как нестабильный.

### claude-squad
Самый простой из списка: tmux + worktree + TUI. Демон autoyes нажимает Enter на промптах. Детекция промпта работает только для Claude, Aider и Gemini.

### Cotal
Pub/sub-шина между агентами (NATS JetStream), durable inbox, Cotal Lang для workflow. Расширения для tmux, cmux, **orca и herdr**: Cotal умеет запускать агентов внутри них. Это слой над другими оркестраторами, а не их замена.

### OpenHands
Переименован в **Agent Canvas** (`@openhands/agent-canvas`); описание репозитория на GitHub пока старое. Agent Server на Python + Canvas на TS. Встроенный OpenVSCode. Automation вынесен в отдельный репозиторий OpenHands/automation.

### symphony (OpenAI)
По сути спецификация (SPEC.md, 2312 строк) плюс экспериментальный прототип на Elixir: «prototype… for evaluation only». Задача из трекера → workspace → Codex до завершения. Токен трекера убирается из окружения агента; агент получает нативный tool трекера. Последний push 2026-09-15 — проект вероятно заморожен.

### ruflo (ruvnet)
Мета-харнесс внутри Claude Code и Codex. Federation между машинами: mTLS, ed25519, WireGuard. README насыщен маркетинговыми цифрами («98 agents», 120M загрузок); воспринимать как заявления автора. Есть коммерческие ruPro и ruOS (cognitum.one).

## Наблюдения

- **Хуки как источник статуса** разрушают чистое деление «терминал против API»: Orca, Paradev и Xirp владеют терминалом, а статус получают изнутри харнеса.
- **Сходимость функций**: worktree на задачу, diff с комментариями на строках, отправка комментариев агенту и PR стали стандартом у группы api-plugins и у гибридов (Paseo, T3, OpenChamber, Orca, Paradev).
- **Мобильный доступ** разделился на две модели: relay с E2E-шифрованием (Paseo, T3 Connect, OpenChamber, Paradev Pro, bb connect) или только SSH/Tailscale без relay (herdr mobile, Orca).
- **Телеметрия включена по умолчанию** у herdr-app, Orca, Solo, Xirp, T3, bb, Cotal, OpenHands. Явно без телеметрии: Paseo, symphony.
- **Слои над слоями**: Cotal запускает агентов внутри herdr и Orca; OpenChamber встраивает терминал от T3 Code.

## Проверено оркестратором (по файлам клонов)

- OpenHands: README озаглавлен «Agent Canvas»; `docs/ACP_AGENTS.md`.
- symphony: `codex app-server` в SPEC.md; 5 трекеров в `elixir/README.md`.
- ruflo: README:58-60 (`init` встраивается в Claude Code).
- bb: `plugins/provider-claude-code/package.json:50` (claude-agent-sdk); раздел Telemetry в README.
- claude-squad: `session/tmux/tmux.go:246-262` (строковые проверки промптов).
- Cotal: коннекторы `extensions/connector-{claude-code,opencode,codex}`.
- Orca: 147 076 звёзд (`gh api`). Superset → редирект на `ParadevAI/Paradev`.
- T3 Code: `apps/server/package.json:38` (claude-agent-sdk), `docs/user/providers-claude.md:3`.
- OpenChamber: README:171 «uses OpenCode»; Jev в `sessions-in-work.mdx`.

## Не подтверждено

- Протокол нативного чата Orca (есть скрипты `generate:acp-protocol` — косвенный признак).
- Лицензия и репозиторий Solo; diff/PR в Solo.
- Выживает ли host Paradev после закрытия desktop-приложения; телеметрия Paradev.
- Worktree в herdr-core/app (поиск по README и `docs/` ничего не дал).
- Механизм parent-сессий в Xirp; дата начала beta (только сниппеты поиска).
- Child conversations в OpenHands; полный список провайдеров bb (часть — только по лендингу).
- Расписания Paseo — по локальному skill, в документации отдельно не проверял.

## Источники

- https://github.com/getpaseo/paseo · https://paseo.sh/docs
- https://github.com/herdrdev/herdr · https://github.com/herdrdev/herdr-core · https://github.com/herdrdev/herdr-app · https://herdr.dev · https://www.bitdoze.com/best-herdr-clients/
- https://github.com/stablyai/orca · https://orca.dev/docs
- https://soloterm.com · https://gist.github.com/aarondfrancis/a4f35137ca785c2712736524aa0d30cd
- https://backstage.spotify.com/docs/xirp/ · https://portal.spotify.com/blog/introducing-xirp
- https://github.com/pingdotgg/t3code
- https://github.com/openchamber/openchamber · https://openchamber.dev
- https://github.com/get-bb/bb · https://getbb.app
- https://github.com/smtg-ai/claude-squad
- https://github.com/Cotal-AI/Cotal
- https://github.com/OpenHands/OpenHands
- https://github.com/openai/symphony
- https://github.com/ruvnet/ruflo
- https://github.com/superset-sh/superset (→ ParadevAI/Paradev) · https://docs.paradev.com · https://paradev.com/pricing
