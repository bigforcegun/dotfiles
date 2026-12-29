# Maintenance: paseo-graph

## Хаки и зоны проверки при обновлениях

- **Приватный SDK (`server/subagents.ts`):** `@getpaseo/client/internal/daemon-client` + второе WS-подключение к `daemon.listen` из `~/.paseo/config.json` (без auth/пароля) ради `listProviderSubagents`. При апдейте `@getpaseo/client` или формата `config.json` проверять первым делом.
- **Deprecated SDK (`client/node-view.tsx`, `client/legend.tsx`):** `@getpaseo/plugin/client/react-native` (удаляется после 2027-04-20 → перенести на `/client/ui`).
- **Вне типов:** локальные касты payload каталога/подписок (`client/data.ts`, `live.ts`, `subagents.ts`), событие `agent.provider_subagents.update`, метка `paseo.parent-agent-id`, web-события через `as unknown as ViewProps` (`client/graph.tsx`, `node-view.tsx`).

## Sunset

- `server/subagents.ts` и `@getpaseo/client/internal/daemon-client` — когда `PaseoApi` добавит публичный список сабагентов провайдера.

## Мимо `typecheck`

- Тестов нет (`npm run check` = `tsc` + `oxlint`): после `reload` проверить глазами на web wheel-zoom, middle-click, тогглы `archive` / `subagents` / `load all` и `paseo plugin logs paseo-graph`.
