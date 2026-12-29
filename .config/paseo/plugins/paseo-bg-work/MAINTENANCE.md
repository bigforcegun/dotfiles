# Maintenance: paseo-bg-work

## Хаки и зоны проверки при обновлениях

- **Спавн провайдеров (`server/procs.ts`):** завязан на `PASEO_AGENT_ID` (UUID) в env дочерних процессов, прямое shell-родительство (`isProviderRoot`, stdin ≠ PIPE) и парсинг macOS `ps -axwwE` / `lsof`. При апдейте Paseo проверять спавн провайдеров в `packages/server/src/`.
- **Хардкод списков (`server/procs.ts`, `shared/contracts.ts`):** `PROVIDER_BINARY` (неперечисленные провайдеры при `ppid=1` попадут в orphans), `FOREGROUND_STATUSES` (`running`, `initializing`), парсинг `zsh -c ... eval` Claude Code.

## Sunset

- `ps`/`lsof` и парсинг `PASEO_AGENT_ID` — если Paseo добавит нативный API фоновых процессов агента.

## Мимо `typecheck`

- Тестов нет: запустить фоновую команду из агента, дождаться конца хода, проверить pill, панель, live tail и Stop.
