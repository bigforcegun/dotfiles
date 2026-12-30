# MCP Events: ресёрч поддержки в харнессах

Срез на 2026-12-30. Вживую ничего не запускалось: только спека, документация и исходники.
Расширение в бете, таблица быстро устареет.

## Вывод

- Подписку держит харнесс, и он же решает, кого будить. Сервер присылает только данные.
- Из локально используемых харнессов события умеют OpenCode 2 и Claude Code. Codex принимает их только от hosted apps.
- Через mcpproxy события не проходят, в Claude под Paseo не работают.
- Решение: архитектуру на MCP Events пока не строить, в OpenCode 2 держать `"automations": false`.

## Протокол

- Идентификатор `io.modelcontextprotocol/events`, SEP-3415: статус Final, само расширение Beta.
- Требует ревизии MCP `2026-07-28` и явной поддержки с обеих сторон.
- `events/list` отдаёт типы событий: имя, `inputSchema` (фильтры), `payloadSchema`, режимы доставки.
- Событие: `{eventId, name, timestamp, data, cursor}`. Курсор даёт продолжение после обрыва, но история у сервера необязательна. `truncated: true` означает пропуск.
- Список подписок хранит клиент.

| Режим | Метод | Кому подходит |
|---|---|---|
| poll | `events/poll` | серверы без состояния; опрашивает харнесс, без модели |
| push | `events/stream` | локальные агенты с постоянным соединением |
| webhook | `events/subscribe` | облако и шлюзы с публичным HTTPS |

Ни один режим не обязателен. Если у сервера и клиента нет общего режима, событие не дойдёт.

## Поддержка в харнессах

| Харнесс | Режимы | Кто просыпается, ограничения | Основание |
|---|---|---|---|
| OpenCode 2.7.0 | push, poll | подписавшаяся сессия, другая сессия проекта или новый сабагент; работает через Automations | исходники `v2.7.0`; в матрице указан только push |
| Claude Code 2.1.345+ | poll, push | текущая сессия; условия ниже | документация |
| Codex 0.180.0 | частично | app-server отклоняет все серверы, кроме hosted apps; будит ли событие модель, не проверено | исходники `rust-v0.180.0` |
| ChatGPT | webhook | чат с подпиской, задача в облаке | документация |
| OpenClaw | webhook | запуск автоматизации; нужен публичный HTTPS | документация |
| Hermes Agent | webhook | запуск агента; нужен публичный HTTPS; по черновику спеки | документация |
| Qwen Code | не выяснено | текущая сессия; `experimental.mcpEvents`; каждую подписку одобряет человек, в YOLO запрещено | документация |
| Docker Agent | push | очередь агента; `settings.experimental.mcp_events` | документация |
| Cherry Studio | poll, push | сессия или новый запуск | заметка в их репозитории; в матрице не отмечен |

В официальной матрице не отмечены: Cursor, VS Code Copilot, Goose, Kiro, Claude Desktop, Claude web.
Пустая клетка не доказывает отсутствие: Cherry Studio тоже пуст. Gemini CLI: поиск `events/stream` и `events/subscribe` по коду пуст.

### Условия Claude Code

- `CLAUDE_CODE_EXPERIMENTAL_MCP_EVENTS=1`, Code Mode выключен.
- Вход через claude.ai (Pro, Max, Ultra), без LLM gateway; модель с поддержкой auto mode.
- Локальная интерактивная терминальная сессия.
- Сервер HTTP или stdio, добавленный в Claude Code; коннекторы claude.ai не подходят.
- Не работает в `bypassPermissions` и `dontAsk`.
- После 20 реакций без сообщения пользователя останавливается; выход и `/clear` завершают подписку.

Channels в Claude Code: отдельный собственный механизм (`notifications/claude/channel`), research preview, не MCP Events.

## Локальный стек

- **mcpproxy 0.79.1:** в исходниках тега нет ни `events/*`, ни идентификатора расширения. Сервер с событиями нужно подключать к харнессу напрямую.
- **Claude через Paseo 0.22.4:** адаптер использует Agent SDK, а Claude Code требует интерактивный терминал. Вывод из кода и документации.
- **OpenCode через Paseo:** должно работать, подписку держит сервер OpenCode. Paseo не учитывает автоматизации перед его остановкой. Вывод из кода.

## Риски

- Текст события приходит извне и может нести prompt injection, пока человека нет рядом. Пометка «untrusted» гарантии не даёт.
- В OpenCode 2 при `"*": "allow"` агент сам оформит подписку без вопроса. Отдельное право: `opencode_watch_mcp_event`, выдаётся по имени сервера.

## Как проверить вживую

OpenCode 2 в `/tmp` с подменённым `HOME` и тестовый сервер `everything` из `modelcontextprotocol/servers`: события в нём реализованы.

## Источники

- [Обзор расширения](https://modelcontextprotocol.io/extensions/events/overview), [SEP-3415](https://modelcontextprotocol.io/seps/3415-events-extension), [ext-events](https://github.com/modelcontextprotocol/ext-events)
- [Матрица клиентов](https://modelcontextprotocol.io/extensions/client-matrix), правка от 2026-12-28
- [Claude Code: MCP events](https://code.claude.com/docs/en/mcp#mcp-events), [Channels](https://code.claude.com/docs/en/channels)
- OpenCode: [push, PR 65271](https://github.com/anomalyco/opencode/pull/65271), [poll, PR 75813](https://github.com/anomalyco/opencode/pull/75813); `packages/core/src/mcp/client.ts`, `packages/core/src/automation/event.ts`
- Codex: `codex-rs/app-server/src/request_processors/mcp_event_stream.rs`
- [ChatGPT](https://developers.openai.com/plugins/build/mcp-events), [OpenClaw](https://docs.openclaw.ai/automation/mcp-events), [Hermes](https://hermes-agent.nousresearch.com/docs/user-guide/features/mcp)
- [Qwen Code](https://github.com/QwenLM/qwen-code/blob/main/docs/users/features/mcp.md), [Docker Agent](https://github.com/docker/docker-agent/blob/main/docs/configuration/tools/index.md#experimental-mcp-events), [Cherry Studio](https://github.com/CherryHQ/cherry-studio/blob/main/.agents/notes/implemented/feature/2026-12-16-mcp-events-agent-native.md)
