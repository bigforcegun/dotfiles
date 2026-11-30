# Роутинг внутри харнессов: восемь семейств и проверка контрпримеров

Срез проверки: **2026-11-24**. Прочитаны оба брифа. Направление: Claude Code, Codex CLI, Gemini CLI, GitHub Copilot CLI, Amp, Cursor, Factory Droid, Kiro.

Обозначения: **[док]** — открытая первичная документация; **[код]** — прочитанный исходник; **[вывод]** — сопоставление источников; **[не подтверждено]** — недостаточно доказательств. Runtime, установки и генераторы не запускались. Примеры ниже сокращены или составлены из документированных полей, а не объявлены проверенными исполняемыми конфигами. Все модели в примерах требуют доступности в конкретной подписке/провайдере.

## Основные результаты

1. **[вывод] Единую декларацию агентов компилировать можно; единую семантику исполнения — лишь с проверками возможностей.** Общие name/description/instructions/model скрывают разные приоритеты модели и разные границы permissions. Особенно опасен перенос `readonly`. Доказательства — таблица и раздел совместимости ниже.
2. **[док] Несколько привычных рецептов устарели:** Codex 0.134+ использует отдельные profile-файлы; Amp изменил настройку сабагентов; Kiro CLI V3 сменил permission schema. См. [Codex profiles][cx-profile], [Amp][amp-model], [Kiro schema][kiro].
3. **[вывод] Категоричное «готовой системы нет» не выдерживает проверки.** Найден опубликованный `harness-dispatch`, где есть выбор реального CLI, модели, policy-фильтры и fallback. Полное покрытие произвольных constraints и оптимальность выбора не доказаны. Подробная попытка опровержения — отдельный последний раздел.

## Главная таблица

В колонке «наружу» **адаптер** означает разработанный отдельно MCP/shell/plugin wrapper, а не нативное поле `harness:` внутри определения сабагента. Наличие транспорта само по себе не доказывает сохранение разрешений дочернего процесса.

| Харнесс | Файл/ключи конфига | Единица роутинга (agent/category/mode/profile) | Кто решает | Модель per unit | Fallback/эскалация | Делегирование в другой харнесс | Покрытие rulesync/Ruler | Ссылка |
|---|---|---|---|---|---|---|---|---|
| Claude Code | `.claude/agents/*.md`, `~/.claude/agents/*.md`: `description`, `model`, `effort`, `tools`, `disallowedTools`, `permissionMode`; settings: `model`, `fallbackModel`, `env` | Agent; `opusplan` — переключение модели по фазе | LLM по description, явное указание; opusplan — граница plan/execute | Да, alias/ID/inherit | `fallbackModel` — упорядоченная цепь; отдельная category-based смена модели | MCP/shell-адаптер; поле другой системы не подтверждено | rulesync `claudecode`: agent/model; Ruler `claude`: agent/model, оговорки ниже | [док: agents][cc-agent], [док: models][cc-model], [код: RS][rs-cc] |
| Codex CLI | `~/.codex/<name>.config.toml`; `.codex/agents/*.toml`, `~/.codex/agents/*.toml`; `[agents]` в config | Profile запуска; custom agent | Profile выбирает вызывающий; local Codex делегирует по запросу/применимой инструкции | `model`, `model_reasoning_effort` | Универсальная декларативная цепь моделей не подтверждена | Внешний MCP/shell; custom agent наследует provider родителя | rulesync `codexcli`: TOML/model/effort; Ruler `codex`: TOML, алиасы могут отбрасываться | [док: agents][cx-agent], [profiles][cx-profile], [код: RS][rs-cx] |
| Gemini CLI | `.gemini/settings.json`, `~/.gemini/settings.json`: `model.name`, `modelConfigs.*` | Model alias; classifier tier; availability chain | Выбор модели человеком либо classifier; health/failure policy | По alias/override; не выбор другого CLI | `modelConfigs.modelChains`, `ModelAvailabilityService`; fallback может требовать согласия | MCP/command adapter, не classifier target | Генерация именно model router в rulesync/Ruler не подтверждена; Ruler имеет rules/MCP/skills | [док: routing][gm-route], [код: classifier][gm-class], [config][gm-config] |
| GitHub Copilot CLI | `.github/agents/*.agent.md`, `~/.copilot/agents/`; `~/.copilot/settings.json`: `subagents.agents` | Custom agent; session mode | LLM/task, `--agent`, `/agent`; session `Auto` выбирает модель отдельно | `model`, `models`, `modelPolicy`, `reasoningEffort`; override settings | Первая доступная модель списка; при required отказ вместо подмены | MCP/shell-адаптер; `target: github-copilot` не внешний харнесс | rulesync **`copilotcli`**, не путать с `copilot`; Ruler общий Copilot target | [CLI reference][cp-cli], [settings][cp-settings], [код: RS][rs-cp] |
| Amp | UI model selector; provider routing в account/workspace settings; TS plugins `createAgent` | Main model/effort; Task/Read Thread; custom plugin agent | Пользователь выбирает main model; LLM делегирует задачи | Built-ins наследуют модель/effort thread; plugin может задать собственные | Provider routing отдельно; общей task-quality цепочки в inspected agent schema не найдено | Plugin/MCP/shell-адаптер | rulesync Amp rules/MCP/skills и др., **без subagent generator**; Ruler без subagents | [Models][amp-model], [routing][amp-routing], [Oracle source][amp-oracle], [матрица][rs-matrix] |
| Cursor | `.cursor/agents/*.md`, `~/.cursor/agents/*.md`: `description`, `model`, `readonly`, `is_background` | Subagent | LLM по description или явный вызов | `inherit`/ID; параметры в квадратных скобках ID | Native fallback-list в этой schema не подтверждён | MCP/shell-адаптер | rulesync `cursor`, Ruler `cursor`: модель и readonly | [док][cursor], [код: RS][rs-cursor] |
| Factory Droid | `.factory/droids/*.md`, `~/.factory/droids/*.md`: `model`, `reasoningEffort`, `tools`, `mcpServers` | Custom droid | Task/основной Droid, явное поручение | ID/inherit/custom ID | Task-aware модель задаётся droid; fallback chain не подтверждена | MCP tools/Execute wrapper | rulesync `factorydroid`: да; Ruler Factory subagents отсутствуют | [док][factory], [код: RS][rs-factory], [Ruler][ruler] |
| Kiro | `.kiro/agents/*.{json,md}`; `model`, `tools`, `excludedTools`, `permissions`, `mcpServers`; V3 | Custom agent; отдельно версия engine | LLM по description либо явно; engine выбирается flags/defaults | `model` | Универсальная per-agent chain не подтверждена; V2/V3 launch fallback — иной механизм | MCP/shell wrapper; V2/V3 — собственные Kiro engines | rulesync `kiro-cli` JSON, `kiro-ide` MD; старый `kiro` deprecated; Ruler без subagents | [schema][kiro], [subagents][kiro-sub], [engine][kiro-engine], [RS][rs-kiro] |

## Минимальные конфиги и смысл переключения

### Claude Code

**[док]** `.claude/agents/reviewer.md`, адаптация [frontmatter reference][cc-agent]:

```yaml
---
name: reviewer
description: Review code changes for correctness.
model: sonnet
effort: high
tools: Read, Grep, Glob
permissionMode: plan
---
Return concrete findings with file references.
```

**[док]** Для custom agent обычный порядок: model в вызове → definition → `CLAUDE_CODE_SUBAGENT_MODEL` → родитель. Env сам по себе не заменяет модель built-in Explore/Plan; `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` меняет поведение, с исключениями для fork/inherit. [Источник][cc-agent].

**[док]** `.claude/settings.json`; `opusplan` переключает Opus для планирования и Sonnet для исполнения. Это правило по фазе, не универсальный классификатор сложности. Fallback availability применяется также к сабагентам; rate-limit/auth ошибки не равны поддерживаемому триггеру failover. [Источник][cc-model].

```json
{
  "model": "opusplan",
  "fallbackModel": ["sonnet", "haiku"],
  "env": { "CLAUDE_CODE_SUBAGENT_MODEL": "sonnet" }
}
```

### Codex CLI

**[док]** С 0.134.0 `--profile review` читает `~/.codex/review.config.toml` поверх base config; старые `[profiles.review]`/`profile = ...` больше не являются актуальным способом. Profile — выбор слоя конфигурации вызывающей стороной. [Источник][cx-profile].

```toml
# ~/.codex/review.config.toml
model = "gpt-6.1-sol"
model_reasoning_effort = "medium"
sandbox_mode = "read-only"
approval_policy = "on-request"
```

**[док]** Custom agent `.codex/agents/reviewer.toml`, адаптация [примера][cx-agent]:

```toml
name = "reviewer"
description = "Review correctness and regression risks."
model = "gpt-6.2-sol"
model_reasoning_effort = "medium"
developer_instructions = "Return findings; do not edit files."
```

**[док]** Agent-file model/effort имеют приоритет над предварительно разрешёнными spawn/default/parent значениями. Разрешения, provider и MCP наследуются; `sandbox_mode` внутри custom agent не создаёт отдельный read-only sandbox. Отключаемые `features.*` не являются универсальным tools allowlist. Description не даёт разрешения на самовольную делегацию: актуальная local CLI требует запроса или применимой инструкции. [Источник][cx-agent].

**[код]** В актуальном исходнике ещё встречается `config_file` в `AgentRoleConfig`; это не основание игнорировать новую standalone schema. Для компилятора нужны version/capability gates. [agent_role_config.rs][cx-code].

### Gemini CLI

**[код]** `.gemini/settings.json`, сокращение schema aliases из [configuration.md][gm-config]:

```json
{
  "model": { "name": "auto" },
  "modelConfigs": {
    "customAliases": {
      "review": {
        "extends": "chat-base",
        "modelConfig": { "model": "gemini-3-pro-preview" }
      }
    }
  }
}
```

**[код]** Разделять три механизма: aliases/overrides задают параметры, `classifierIdResolutions` связывает flash/pro tiers с ID, `modelChains` задаёт availability policies. В classifier есть модельный вызов, недавняя история и проверка доступности выбранной модели. Это реальный классификатор внутри одного CLI, а не просто красивое название для retry. [Configuration][gm-config], [classifierStrategy.ts][gm-class].

**[док]** Приоритет model selection: `--model` → `GEMINI_MODEL` → `model.name`; документация отдельно описывает experimental local Gemma router и default auto. Silent fallback внутренних utility calls не равен молчаливой смене основной модели. Tools/permissions относятся к конфигурации самого Gemini, не к flash/pro tier. [Routing][gm-route].

### GitHub Copilot CLI

**[док]** `.github/agents/reviewer.agent.md`, составлено по CLI-specific schema, не по VS Code schema. [Источник][cp-cli].

```yaml
---
name: reviewer
description: Review changes for correctness.
models: [claude-sonnet-4.5]
modelPolicy: required
reasoningEffort: high
tools: [read, search]
---
Return findings without modifying files.
```

**[док]** `models` превосходит `model`; `required` запрещает замену на неавторизованную модель. При preferred недоступный выбор может вернуться к parent. Session Auto имеет отдельное правило наследования resolved session model. Поддержку конкретной пары model/effort следует проверять. В документации есть расхождение написаний `model-policy` в описании CLI flag и `modelPolicy` в frontmatter table; пример использует таблицу. [CLI reference][cp-cli].

**[док]** В `~/.copilot/settings.json` пользовательские overrides находятся в `subagents.agents.<name>`: `model`, `modelPolicy`, **`effortLevel`**, `contextTier`. Это другое написание effort, чем frontmatter `reasoningEffort`. [Settings reference][cp-settings]. Общая reference объявляет `infer` retired, CLI reference ещё описывает его: не переносить сроки deprecation между поверхностями автоматически. [Shared reference][cp-shared].

### Amp

**[док]** Текущие Task/Read Thread наследуют main model/effort. Oracle, Librarian, Finder доступны как custom plugins с прежними prompts; старую таблицу «у каждого built-in свой фиксированный model» нельзя выдавать за текущую. [Models & Subagents][amp-model]. Запись о Mode Dial прямо помечает удаление отдельных Oracle/Subagents rows 2026-10-23. [Change note][amp-change].

**[код]** Сокращённая адаптация официального Oracle plugin, внутри `export default function (amp: PluginAPI)`. Это TS API-фрагмент, **не выдуманный JSON config и не полный plugin**. [Источник][amp-oracle].

```typescript
const oracle = amp.createAgent({
  name: 'Oracle',
  model: 'openai/gpt-6-astra',
  reasoningEffort: 'xhigh',
  instructions: 'Review correctness and report evidence.',
  tools: {
    include: ['shell_command', 'web_search', 'read_web_page'],
    exclude: ['tool_search', 'code_exec'],
  },
})
```

**[вывод]** Включённый shell сам по себе не гарантирует read-only; обещание в prompt надо отделять от enforcement. **[док]** Страница Model Routing описывает выбор *провайдера обслуживания модели*, API keys/subscriptions/gateways через personal/workspace settings и `amp config model-providers`, а не автоматический выбор Claude Code против Codex. [Источник][amp-routing].

### Cursor

**[док]** `.cursor/agents/reviewer.md`, адаптация [документации][cursor]:

```yaml
---
name: reviewer
description: Review diffs for correctness and security.
model: inherit
readonly: true
is_background: false
---
Return findings with locations.
```

**[док]** Model IDs допускают параметры, например `claude-opus-5[effort=high,context=300k]`. Description виден в Task hints; readonly ограничивает записи и state-changing shell commands. Subagents документированы для editor, CLI, Cloud Agents. В этой таблице полей нет общего `tools`/fallback-chain; не добавлять их по аналогии с Claude. [Источник][cursor].

### Factory Droid

**[док]** `.factory/droids/reviewer.md`, сокращение официального примера. [Источник][factory].

```yaml
---
name: reviewer
description: Focused correctness review.
model: claude-opus-5-5
reasoningEffort: high
tools: [Read, Grep, Glob]
---
Review the supplied diff and return concrete findings.
```

**[док]** `reasoningEffort` игнорируется с `model: inherit`; `tools` принимает category либо список. `tools: all` отвергается, отсутствие поля означает все tools; TodoWrite/Skill включаются всегда. `mcpServers` ограничивает подключённые серверы. Следовательно, точный allowlist и поле effort нельзя считать эквивалентными аналогам других систем. [Источник][factory].

### Kiro

**[док]** `.kiro/agents/reviewer.md` для V3, сокращённая адаптация [schema][kiro]:

```yaml
---
name: reviewer
description: Inspect code and return correctness findings.
model: claude-sonnet-4.6
tools: [read]
permissions:
  rules:
    - capability: fs_write
      effect: deny
---
Review the code without changing it.
```

**[док]** V3 поддерживает JSON и Markdown; `permissions` заменяет прежние `toolsSettings`, `allowedTools` относится к migration. Tool selectors и capability names различаются. [Schema][kiro]. По description выбирает основной агент, явный вызов также поддерживается. [Subagents][kiro-sub].

**[док]** `--v3`, `--v2`, `--agent-engine`, `chat.agentEngine` выбирают собственный engine Kiro. Headless defaults отличаются от interactive: это важно для внешнего runner. Данное переключение не является semantic routing на сторонние coding CLIs. [Engine selection][kiro-engine]. Effort в показанной custom-agent schema не подтверждён — отдельное поле не изобретается.

## Что реально переносит rulesync / Ruler

### Rulesync

**[код]** Базовая `.rulesync/subagents/*.md` хранит общие name/description/body и target-specific секции. `model` нужно задавать в секции целевого инструмента: общего преобразования «sonnet → эквивалентная модель Codex» нет. Claude adapter собирает frontmatter из identity + `claudecode`; Codex — TOML из identity/body + `codexcli`. [Claude L95–175][rs-cc], [Codex L98–154][rs-cx], [общая schema][rs-base].

```yaml
---
name: reviewer
description: Review correctness risks.
targets: [claudecode, codexcli]
claudecode:
  model: sonnet
  tools: [Read, Grep, Glob]
codexcli:
  model: gpt-6.2-sol
  model_reasoning_effort: medium
---
Return findings and evidence; do not edit files.
```

**[код]** Аналогично прочитаны adapters для [Copilot CLI][rs-cp], [Cursor][rs-cursor], [Factory][rs-factory], [Kiro][rs-kiro]. Model переносится, но проверка строкового типа не проверяет доступность модели или исполнение permissions. Amp subagents отсутствуют в [матрице][rs-matrix]. Генерация Gemini `modelConfigs` не подтверждена; присутствие конфигурационного target нельзя считать покрытием router schema.

**[вывод]** Kiro особенно требует version-aware проверки: rulesync разделяет `kiro-cli` JSON и `kiro-ide` Markdown, но текущий Kiro V3 читает оба формата. Это не ошибка JSON-генерации; это повод не использовать старое объяснение разделения как ограничение текущего продукта. [Rulesync README][rs-readme], [Kiro schema][kiro].

### Ruler: генерация есть, эквивалентность сомнительна

**[док]** `.ruler/agents/*.md`, `--subagents`/`[agents] enabled=true`: experimental, default disabled. Из рассматриваемых систем поддерживаются Claude, Codex, Cursor, Copilot; Amp/Gemini/Factory/Kiro в таблице без subagents. [Ruler README][ruler].

**[код]** Прочитанный `SubagentsProcessor.ts` выявляет ограничения:

| Преобразование | Наблюдение и следствие |
|---|---|
| `model` → Codex | Claude aliases sonnet/opus/haiku/inherit отбрасываются; остальные значения переносятся. Это не подбор модели. [L453–479][ruler-code] |
| `readonly` → Codex | Генерируется `sandbox_mode='read-only'`. Актуальные Codex custom agents не переопределяют sandbox родителя. **Генерация не доказывает изоляцию.** [L481–483][ruler-code], [Codex][cx-agent] |
| `readonly` → Copilot | Генерируется `disable-model-invocation=true`, которое управляет вызовом агента, не правом записи. **Семантическое несовпадение.** [L525–526][ruler-code], [GitHub reference][cp-shared] |
| `readonly` → Claude | Поле переносится как неизвестное frontmatter; комментарий исходника прямо признаёт игнорирование Claude. [L420–425][ruler-code] |

**[вывод]** Ни rulesync, ни Ruler нельзя ставить в роль security compiler без отдельной проверки результирующей политики. Синтаксис безупречно переносится вместе с ложным чувством защиты.

## Общий знаменатель для переносимой декларации

**[предложение на основании таблицы]** Разделить **описание работника**, **политику выбора** и **проверенный контракт запуска**:

| Слой | Поля-кандидаты | Степень переносимости |
|---|---|---|
| Identity/instructions | id, description, instructions | Наиболее общий слой; description не означает одинаковый автоматический trigger |
| Model preference | model intent, native model ID, inherit, effort | Почти везде есть модель; effort и приоритеты требуют target mapping |
| Invocation | manual/LLM/rule/classifier, foreground/background | Разные механизмы; не сводить к одному boolean auto |
| Capabilities | filesystem read/write, shell, network, MCP tools | Нормализованное требование, проверяемое adapter; native tool names не переносимы |
| Execution | harness/version, profile/mode, workspace isolation | Компилировать отдельно от agent prompt; profiles не равны subagents |
| Policy | privacy, budget, latency, availability, allowed fallbacks | Собственность внешнего runtime; native fields покрывают только части |
| Evidence | resolved harness/model/effort, effective permissions, reason, result/verifier | Сохранять фактически разрешённые значения, не только желаемые |

**[предложение]** Непереносимое поле должно давать `unsupported`/явную потерю семантики; для жёстких constraints — исключение кандидата. Capability snapshot привязывать к версии CLI. Fallback сначала повторно проходит eligibility, затем ranking. Description использовать для мягкого подбора, а ограничения — для детерминированного допуска. Это проектное предложение, не уже существующая универсальная schema.

**Не переносится автоматически:** Claude opusplan и model-force; Codex parent sandbox/provider; Gemini classifier/availability policies; Copilot Auto/required/effort overrides; Amp provider routing и TS plugins; Cursor bracket parameters; Factory mandatory tools/inherit-effort; Kiro V2/V3 lifecycle. Основание — соответствующие первоисточники выше.

## Источники и границы воспроизводимости

Открывались первичные страницы и raw-файлы; поиск использовался для discovery. GitHub `main` — движущийся источник. API при проверке вернул следующие HEAD (это фиксация наблюдения, не утверждение о выполненном тестировании):

| Репозиторий | HEAD | Commit date |
|---|---|---|
| [rulesync API](https://api.github.com/repos/dyoshikawa/rulesync/commits/main) | `22b4c645d166b02912a1177447f4cae80270a6ae` | 2026-11-23T01:45:22Z |
| [Codex API](https://api.github.com/repos/openai/codex/commits/main) | `1589e80b28536af91aef8c8c1671d4c3c428e571` | 2026-11-23T16:53:58Z |
| [Gemini API](https://api.github.com/repos/google-gemini/gemini-cli/commits/main) | `eecccfcd5aff25de5e78135ca20f7abe3f566955` | 2026-11-20T19:19:05Z |
| [harness-dispatch API](https://api.github.com/repos/fstubner/harness-dispatch/commits/main) | `cf907e77d974db4ac82f8da7c80daf66ce914b1f` | 2026-10-08T01:59:34Z |

Не проверялись: установленная версия каждого CLI, доступность указанных моделей, реальные permissions при subprocess/MCP, корректность round-trip генераторов. Личные credentials и session logs не читались. HTTP-чтение и локальное чтение брифов не равны запуску исследованных продуктов.

[cc-agent]: https://code.claude.com/docs/en/sub-agents
[cc-model]: https://code.claude.com/docs/en/model-config
[cx-agent]: https://learn.chatgpt.com/docs/agent-configuration/subagents
[cx-profile]: https://learn.chatgpt.com/docs/config-file/config-advanced
[cx-code]: https://github.com/openai/codex/blob/1589e80b28536af91aef8c8c1671d4c3c428e571/codex-rs/agent-roles/src/agent_role_config.rs
[gm-route]: https://github.com/google-gemini/gemini-cli/blob/eecccfcd5aff25de5e78135ca20f7abe3f566955/docs/cli/model-routing.md
[gm-class]: https://github.com/google-gemini/gemini-cli/blob/eecccfcd5aff25de5e78135ca20f7abe3f566955/packages/core/src/routing/strategies/classifierStrategy.ts
[gm-config]: https://github.com/google-gemini/gemini-cli/blob/eecccfcd5aff25de5e78135ca20f7abe3f566955/docs/reference/configuration.md
[cp-cli]: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference
[cp-settings]: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference
[cp-shared]: https://docs.github.com/en/copilot/reference/custom-agents-configuration
[amp-model]: https://ampcode.com/docs/models-and-subagents
[amp-change]: https://ampcode.com/news/build-your-own-dial
[amp-routing]: https://ampcode.com/docs/customize/model-routing
[amp-oracle]: https://ampcode.com/@amp/plugins/oracle.ts
[cursor]: https://cursor.com/docs/subagents
[factory]: https://docs.factory.com/harness/subagents
[kiro]: https://kiro.dev/docs/custom-agents/configuration-reference/
[kiro-sub]: https://kiro.dev/docs/custom-agents/subagents/
[kiro-engine]: https://kiro.dev/docs/cli/agent-harness/
[rs-matrix]: https://rulesync.dyoshikawa.com/reference/supported-tools
[rs-readme]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/README.md
[rs-base]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/src/features/subagents/rulesync-subagent.ts
[rs-cc]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/src/features/subagents/claudecode-subagent.ts
[rs-cx]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/src/features/subagents/codexcli-subagent.ts
[rs-cp]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/src/features/subagents/copilotcli-subagent.ts
[rs-cursor]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/src/features/subagents/cursor-subagent.ts
[rs-factory]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/src/features/subagents/factorydroid-subagent.ts
[rs-kiro]: https://github.com/dyoshikawa/rulesync/blob/22b4c645d166b02912a1177447f4cae80270a6ae/src/features/subagents/kiro-subagent.ts
[ruler]: https://github.com/intellectronica/ruler/blob/main/README.md
[ruler-code]: https://github.com/intellectronica/ruler/blob/main/src/core/SubagentsProcessor.ts

## Отдельная проверка: попытка опровергнуть «готовой системы нет»

### Критерий опровержения

Искал систему, которая (1) запускает разные существующие coding harnesses; (2) сама выбирает маршрут после получения задачи/hints; (3) разрешает модель и режим/профиль; (4) учитывает хотя бы явно заданные constraints. Это минимальный контрпример к абсолютному отрицанию. Более сильное требование — автоматически извлечь произвольные ограничения из текста, гарантированно исполнить их и доказанно оптимизировать качество/стоимость — оценивается отдельно.

### Журнал выполненных запросов

Поиск выполнен 2026-11-24. Ниже точные строки discovery-запросов; site-поиск через web не выдаётся за авторизованный GitHub code search. Дополнительно использованы публичные GitHub Search API и npm registry API. Звёзды и release dates из выдачи не использованы как метрики зрелости.

| Канал | Запрос | Что дал |
|---|---|---|
| Web/GitHub | `site:github.com coding agent harness router automatic constraints model mode` | Кандидаты harness/model routing; дальнейшее уточнение |
| Web/HN | `site:news.ycombinator.com "router" "Claude" "Codex" 2026` | Обсуждения model routers |
| Web/Reddit | `site:reddit.com "routing" "harness" "2026"` | Практики ручного выбора и автоматизации |
| Web/npm | `site:npmjs.com "router" "codex" "claude"` | Пакеты/proxy routing; не доказательство harness dispatch |
| Web/PyPI | `site:pypi.org "agent" "routing" "codex"` | `radlab-llm-router` |
| Web/date | `"coding agent" "router" "November 2026"` | Не найден подтверждённый универсальный turnkey-контрпример по одной дате |
| Web/general | `"harness" "routing" "constraints" agent automatic` | Standard Harness, harnessgrid, harness-engineering, Sabi |
| Web/HN | `site:news.ycombinator.com "agent" "router" "codex" "claude"` | Открыт Show HN о smart model routing |
| Web/npm | `site:npmjs.com "harness" "routing"` | MetaHarness-related packages |
| Web/GitHub | `site:github.com "harness router" automatic` | **harness-dispatch**, HarnessRouter, harness-router |
| GitHub REST | `harness router claude codex`, `per_page=8` | loushang, dsh-auth, claude-code-orchestrator-skill, OpenMined/alex, QuantClaw-plugin, runtune, Autocontest-Harness, hermes-fusion |
| npm REST | `harness router codex`, `size=8` | `@metaharness/router`, `agentic-flow`, `@metaharness/harness`, adapters и нерелевантные web routers |

API discovery: [GitHub search](https://api.github.com/search/repositories?q=harness+router+claude+codex&per_page=8), [npm search](https://registry.npmjs.org/-/v1/search?text=harness%20router%20codex&size=8). Новые названия из этих выдач **не считаются проверенными реализациями** без чтения кода.

### Сильнейший контрпример: harness-dispatch

**[док]** Это локальный MCP server/CLI, запускающий настоящие Claude Code, Codex, Cursor Agent, opt-in Antigravity либо endpoint. Есть job status/cancel/retry, route fallback и safety profiles. Registry при чтении вернул **`harness-dispatch` 0.12.0, MIT**; npm-публикация подтверждена, но npm tarball не сравнивался с GitHub HEAD. [README](https://github.com/fstubner/harness-dispatch/blob/main/README.md), [registry metadata](https://registry.npmjs.org/harness-dispatch/latest).

**[код]** Прочитаны `src/router.ts`, `src/route-policy.ts`, `docs/configuration.md`:

| Проверяемая часть | Что действительно обнаружено |
|---|---|
| Harness selection | Кандидаты из services; меньший tier приоритетнее; внутри tier score использует cli capability × task capability × quota × weight, с поправками. [router.ts L614–736](https://github.com/fstubner/harness-dispatch/blob/cf907e77d974db4ac82f8da7c80daf66ce914b1f/src/router.ts#L614) |
| Model selection | `model_tiers` cheap/standard/strong; `escalate_model` + `escalate_on`; fallback route получает собственный ID модели. [router.ts L188–209](https://github.com/fstubner/harness-dispatch/blob/cf907e77d974db4ac82f8da7c80daf66ce914b1f/src/router.ts#L188) |
| Mode/profile | `safety_profile`, `effective_safety`, `workspace_policy`; generic protocol способен преобразовать safety в flags, например `--mode plan`. [Configuration](https://github.com/fstubner/harness-dispatch/blob/main/docs/configuration.md) |
| Constraint filtering | Paid-usage gate, запрет execute для чистого OpenAI-compatible endpoint, safety compatibility, `routePolicy: local_only`. [route-policy.ts L170–275](https://github.com/fstubner/harness-dispatch/blob/cf907e77d974db4ac82f8da7c80daf66ce914b1f/src/route-policy.ts#L170) |
| Automatic classification | В router `taskType = hints.taskType ?? ""`; встроенный универсальный semantic classifier не доказан. Контекст классифицирует вызывающий агент/клиент. [router.ts L614–618](https://github.com/fstubner/harness-dispatch/blob/cf907e77d974db4ac82f8da7c80daf66ce914b1f/src/router.ts#L614) |

**[вывод]** Минимальный контрпример найден: декларативные task hints + ограничения → автоматический выбор реального CLI и модели, применение профиля запуска. Требование «сам всё понимает из сырого текста и выбирает оптимальный произвольный mode» не подтверждено. Это уже готовый dispatcher с policy, а не только LLM gateway.

**Ограничения [док/код]:** scoring опирается на настроенные веса, не доказанную benchmark-модель качества; `local_only` основан на декларациях route, не сетевой аттестации; taskType local — предпочтение, не эквивалент local_only. Safety profile не означает поддержку любого режима каждого CLI. Верхнеуровневые `policy/default_safety_profile/workspace_policy` отмечены документацией как не реализованные — рабочие поля расположены на route/request уровне. Provider-side overage нельзя гарантированно ограничить этим dispatcher. [Router](https://github.com/fstubner/harness-dispatch/blob/main/src/router.ts), [Configuration](https://github.com/fstubner/harness-dispatch/blob/main/docs/configuration.md), [billing limitation](https://github.com/fstubner/harness-dispatch/blob/main/README.md#billing-and-what-it-cant-promise).

### Остальные кандидаты и отрицательные результаты

| Кандидат/канал | Проверено | Вердикт относительно исходного тезиса |
|---|---|---|
| HarnessRouter Community Edition | Открыт [репозиторий](https://github.com/HarnessRouter/harnessrouter): единый API для Codex/Claude/Hermes/PI/DSH, sessions/streaming/cancel/UHP | [док] Реальный multi-harness execution layer. **[не подтверждено]** Автоматическая совместная оптимизация harness/model/mode под constraints; подробный router code не исследован |
| Intense-Visions/harness-engineering | Открыты [README](https://github.com/Intense-Visions/harness-engineering/blob/main/README.md), дерево и routing index; заявлены task routing, per-skill/cognitive-mode axes, fallback | Сильный кандидат на следующий аудит. **[не подтверждено]** Что эти axes выбирают полный набор сторонних CLI, а не внутренние model/provider workers. Не отклонён только из-за имени |
| Standard Harness | Открыта [research note, 2026-09-27](https://standardharness.com/research/routing-coding-agents) | [док] Методология измерения whole execution path и budget. Страница не предоставляет готовую проверенную универсальную систему |
| harnessgrid | Поиск нашёл GOAL.md с очень близкой формулировкой; открытие [репозитория](https://github.com/harnessgrid/harnessgrid) вернуло 404 | **[не подтверждено]** Содержимое и runnable implementation; snippet не принимается за факт |
| radlab-llm-router | Открыта [PyPI 1.1.10](https://pypi.org/project/radlab-llm-router/1.1.10/) | [док] Gateway между приложениями и LLM providers. Codex-related routing plugin не доказывает запуск/выбор различных CLIs |
| Show HN smart routing | Открыт [тред](https://news.ycombinator.com/item?id=48688700); автор описывает выбор LLM по agent traces | Авторское свидетельство о model routing внутри клиентов; доказательства полного harness routing нет |
| Reddit multi-harness practice | Открыт [тред](https://www.reddit.com/r/AI_Agents/comments/1wwv51z/do_you_run_multiple_harnesses_how_do_you_decide/); ручное распределение, handoff cost, рекомендации eval | Discovery/пользовательский опыт, не техническая спецификация. Упоминания Somora/omnigent не проверены; не доказательство отсутствия конкурентов |
| npm MetaHarness / agentic-flow | Registry search дал package descriptions | **[не подтверждено]** Их runtime/schema не проверены; marketing «meta-harness» не достаточен ни для признания, ни для опровержения |

**Ограничения поиска:** запросы охватывали GitHub, HN, Reddit, npm, PyPI и ноябрь 2026, но это не полный census. Reddit JSON endpoint вернул 403, HTML удалось прочитать через web. Даты crawl/relative age расходились, поэтому по ним не утверждается дата релиза. Поиск по словам может пропустить продукт с другой терминологией. Новые discovery-кандидаты не превращены в «отсутствуют» только потому, что не прошли глубокую проверку.

### Исправленный вывод первого раунда

**[вывод]** Формулировку «нет готовой системы, автоматически выбирающей харнесс + модель + режим под задачу и constraints» следует заменить:

> Найдены готовые multi-harness dispatchers с автоматическим выбором маршрута/модели по task hints и частичным policy enforcement. Наиболее конкретный проверенный здесь контрпример — harness-dispatch. Не доказана готовая универсальная система, которая сама извлекает произвольные constraints, семантически сохраняет их между всеми харнессами, автоматически выбирает все native режимы и показывает измеренное преимущество на пользовательском workload.

**[предложение]** Для Paseo сначала сравнить собственный scheduler с `harness-dispatch` по четырём проверяемым сценариям: privacy-preserving fallback, read-only across CLI, model/effort resolution, проверка результата задачи. rulesync использовать как доставку agent definitions; effective permissions и выбор маршрута оставить проверяемому runtime. Эти испытания в рамках данного read-only ресёрча **не проводились**.
