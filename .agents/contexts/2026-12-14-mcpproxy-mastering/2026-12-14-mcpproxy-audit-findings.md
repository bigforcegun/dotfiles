# mcpproxy: логи, аудит, атрибуция, токены — находки 2026-12-14

Версия: mcpproxy-go v0.77.0, исходники в `~/go/pkg/mod/github.com/smart-mcp-proxy/mcpproxy-go@v0.77.0`, mcp-go v1.6.0.

## Сделано и проверено

- `logging`: `enable_console: false` (stderr больше не дублирует zap — `/tmp/com.bigforcegun.mcpproxy.err.log` разросся до 463 МБ без ротации, опустошён), `json_format: true`, `log_dir: ~/Library/Logs/mcpproxy` (абсолютный путь), `max_backups: 14`. Без `log_dir` нестандартный data-dir кладёт логи в `<data-dir>/logs` (`cmd/mcpproxy/logdir.go:42`).
- `audit_log`: `enabled`, `path: ~/Library/Logs/mcpproxy/audit.jsonl`, 50 МБ × 10, 90 дней. Пишет `authz` + `tool_call` только для upstream-инструментов; служебные (`upstream_servers`, `retrieve_tools`) не аудируются. В personal-сборке по умолчанию выключен; `enabled` без `path`/`stdout` валит старт. `stdout: true` уйдёт в launchd out-лог без ротации — не использовать.
- `salotech-miro-isa` выключен (был источником ~520k строк OAuth-ретраев).
- `bin/mcpd`: `logs` смотрит `main.log`, новый `audit` (tail + jq), `run` пишет debug в `/tmp/mcpd-run`.
- App-plist `com.bigforcegun.mcpproxy-app`: stderr → `/dev/null`, перезагружен, не закоммичен. NSLog `[SocketURLProtocol]` в unified log не попадает — теряется.

## Почему Caller в Activity Log пустой

Caller = `client_id`, иначе `~client_name` (`native/macos/.../API/Models.swift:1027`).

1. `client_id` пуст by design: агенты ходят на `/mcp/p/<profile>` без заголовков → `auth_type: admin`, клиентской привязки нет.
2. `client_name` (из `clientInfo` при `initialize`) живёт только в in-memory `SessionStore` и теряется:
   - `/mcp/p/*` использует дефолтный менеджер mcp-go `StatelessGeneratingSessionIdManager` (`internal/server/server.go:3639`, `3766`) — `Validate` проверяет только формат id (`mcp-go/server/streamable_http.go:2447`). Незнакомый id не получает 404, клиент не делает повторный `initialize`. Авторы в курсе (`internal/server/mcp_logging.go:222`, GH #1968), закрыли только `logging/setLevel`.
   - На старте `CloseAllActiveSessions()` (`internal/runtime/runtime.go:600`); in-memory store не восстанавливается из storage, хотя `client_name` там сохранён.
   - Без рестарта: закрытие SSE GET → `UnregisterSession` (`streamable_http.go:1292`) → soft-close → через 30 мин удаление (`closedSessionTTL`, `session_store.go:127`). `Reopen` для неизвестного id — no-op.
   - Подтверждено опытом: свежий curl-`initialize` и свежий `claude -p` → `client_name` проставлен; сессия, пережившая `mcpd restart`, — нет.
   - Не объяснено: сессия `d03f1ff1` (14:32, свежий `initialize`, вызовы через 1–2 мин) без имени. 404 в 14:32 предположительно `streamable_http.go:1578` (ответ клиента на server→client запрос без активной сессии) — не воспроизведено.
   - Обход: после `mcpd restart`/долгого простоя переподключать MCP в агенте. Issue в апстрим отложен.

## Механика токенов клиентов (не внедрено)

- `mcpproxy client add <id> [--profile <p|all>] [--lock] [--expires-in]` — секрет выдаётся один раз. Id поддерживаемых клиентов (`claude-code`, `codex`, `opencode`, `gemini`, …) зарезервированы под `connect`, который пишет в глобальные конфиги — у нас их нет, нужны свои id (`agent-claude`, …).
- Передача: `X-API-Key` или `Authorization: Bearer`. `?apikey=` в URL принимается (выключается `mcp_reject_query_apikey`, `internal/server/server.go:725`), но query пишется в `http.log`, а Codex не раскрывает `${VAR}` в url — не использовать.
- Профиль (`internal/server/profile_resolver_v3.go:139`): pin → URL → session → binding. Токен с `--profile all` (switchable, пустая база) пропускает любой URL-профиль → текущие `/mcp/p/personal|salotech` остаются, токен только даёт `client_id`. `--lock` = pin, URL игнорируется → изоляция профилей.
- Без `require_mcp_auth: true` токен — подпись, не забор: запрос без токена проходит как анонимный admin. `client upgrade-admin-key-holders` нам не подходит (в конфигах нет admin-ключа).
- Варианты сегментации: по агенту (4 токена, `--profile all`) — `client_id` и отзыв по агенту; по профилю (2 токена, `--lock`) — изоляция personal/salotech, смысл только с `require_mcp_auth`; агент × профиль (8) — избыточно. Проект и так атрибутируется через MCP roots (`project_name`, Spec 124).

## rulesync (v43.20.1)

- Есть per-target override `<target>.mcpServers` в mcp-конфиге; для codex `${VAR}` целиком в значении заголовка → `env_http_headers`, `Authorization: Bearer ${VAR}` → `bearer_token_env_var`. Это из документации в `dist/cli/index.js`, не проверено генерацией.
- Не проверено: как override сливается с общим блоком; перевод `${VAR}` в заголовках для opencode (`{env:VAR}`); поддержка заголовков у antigravity (сейчас генерируется только `serverUrl`).
- Глобальное deny-правило `Bash(*rulesync*generate*)` в `~/.claude/settings.json` режет любую команду, где эти слова встречаются даже в тексте аргумента. Пробную генерацию запускать руками или с явного разрешения.

## Открытые вопросы

- Видят ли агенты, запущенные из Paseo/GUI, env-переменные с токенами из zsh.
- Где хранить секреты токенов — см. [[2026-06-28-mcpd-envless-start]].
