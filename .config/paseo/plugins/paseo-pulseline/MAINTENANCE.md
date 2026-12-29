# Maintenance: paseo-pulseline

## Хаки и зоны проверки при обновлениях

- **Провайдерная семантика `AgentUsage` (`client/output-rate.ts`, `cache-hit.ts`, `token-totals.ts`, `store.ts`):** ветвление по строковым именам провайдеров (`claude`/`antigravity` vs `codex`/`opencode`; OpenCode v2 уже расходится) + снятие промежуточного usage диффом `agent.lastUsage`. Проверять адаптеры провайдеров в `packages/server/src/`.
- **Геометрия хоста и RN-web DOM:** `client/pill.tsx` (`418px` под `PluginPopoverSurface` 420px), `client/pulse-view.ts` (`PULSE_LABEL_WIDTH` под ширину composer pill), `client/strip-wheel.ts` (`getScrollableNode()` + non-passive `wheel`), `client/ring-clock.ts` (Web Animations API на ref `Animated.View`).
- **Снапшот иконок и протокольные обходы:** `client/fixtures/host-lucide-icons.txt` (обновлять при смене `lucide-react-native` в Paseo); `agents.list({ subscribe: {} })` и legacy `Label` в `client/registry.ts`; детекция MCP по префиксам `mcp__`/`mcp:` в `client/pulse-view.ts`.

## Sunset

- Пер-провайдерные ветки `AgentUsage` и дифф `lastUsage` — когда Paseo унифицирует usage или отдаст `usage_updated` в публичный таймлайн.
- Префиксы `mcp__`/`mcp:` — когда `ToolCallDetail` получит тип MCP. `Label` в `client/registry.ts` можно удалить сразу.

## Мимо `typecheck`

- Прогнать `npm test` и `npm run smoke` (`DESIGN.md` может отставать, источник правды — код).
- Глазами: брайль в pill не обрезается, 2×6 сетка поповера не едет, горизонтальный скролл колесом не дёргает поповер.
