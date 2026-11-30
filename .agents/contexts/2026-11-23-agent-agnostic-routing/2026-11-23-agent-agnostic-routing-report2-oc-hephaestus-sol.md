# Внутренние роутеры задают границы общего слоя

Срез: **2026-11-24**. Главный вывод: OMO, OMP, OpenCode и пример subagent extension для Pi дают достаточно общих деталей, чтобы вынести над Paseo единый слой выбора `харнесс + профиль + модель`, но не дают общей семантики исполнения. **Переносимы идентичность агента, описание, инструкции, предпочтение модели, scope и намерение по инструментам. Не переносимы без адаптера fallback, effort, наследование модели, permissions, доверие к проектным определениям и само правило выбора.** Поэтому внешний роутер должен выбирать харнесс и профиль, rulesync или Ruler могут доставлять определения туда, где есть адаптер, а нативный runtime должен создавать дочернюю сессию. Иначе получится безупречная компиляция одной строки `tools: []` в два противоположных режима доступа, что весьма эффективно автоматизирует ошибку.

Отчёт различает три слоя: **route definition** описывает доступные единицы, **selection policy** решает, какую единицу вызвать, **execution and failure policy** запускает её и обрабатывает недоступность или сбой. Утверждения о OMO привязаны к локально закреплённой версии `5.1.13`; OMP и Pi привязаны к указанным commit SHA; документация OpenCode, rulesync и Ruler относится к движущимся текущим страницам или ветке `main`, если явно не сказано обратное.

## Шесть поверхностей сходятся только на описании работника

| Харнесс | Файл/ключи конфига | Единица роутинга (agent/category/mode/profile) | Кто решает | Модель per unit | Fallback/эскалация | Делегирование в другой харнесс | Покрытие rulesync/Ruler | Ссылка |
|---|---|---|---|---|---|---|---|---|
| **OMO 5.1.13 поверх OpenCode** | Общий конфиг OMO с блоком `[opencode]`; локально `.omo/omo.jsonc`, ключи `agents`, `categories`, `models`, `reasoning`, `tools`, permissions агента; OpenCode launch defaults живут отдельно | Именованный agent или category | LLM оркестратора выбирает по description и инструкции; lookup категории и выбор модели из списка выполняются кодом | Да, упорядоченный `models[]`; первый элемент основной, остальные кандидаты fallback | Список моделей задаёт fallback chain, но включение и триггеры runtime fallback зависят от `model_fallback` и `runtime_fallback`; `deep-low` в `deep-high` является политикой оркестратора, не автоматическим error fallback | **Нет нативного selector харнесса.** `delegate_task` принимает `category` или `subagent_type` и создаёт дочернюю OpenCode session | rulesync генерирует OpenCode agents, но не OMO categories и runtime fallback; Ruler генерирует OpenCode subagents, не OMO schema | [categories.ts][omo-categories], [agent-overrides.ts][omo-agent-overrides], [delegate tools][omo-delegate-tools], [config schema][omo-config-schema] |
| **OMP, Oh My Pi** | `~/.omp/agent/config.yml`, проектный `.omp/config.yml`: `modelRoles`, `retry.fallbackChains`, `retry.modelFallback`, `task.*`; agents в `~/.omp/agent/agents/*.md` и ближайшем `.omp/agents/*.md` | Model role, agent, task call; отдельно prewalk phase | LLM выбирает agent по description или пользователь указывает явно; приоритеты модели и role resolution детерминированы | Да: `task.agentModelOverrides[name]` выше frontmatter `model`, затем active parent; model может быть ID, CSV, list или `@role` | CSV роли означает первую **доступную** модель, не retry. Runtime fallback задаётся отдельно через `retry`; prewalk может сменить модель после первой записи, но это фазовый handoff | Нативного поля внешнего харнесса не подтверждено; agents из `.claude`, `.codex`, `.gemini` намеренно не импортируются | rulesync имеет OMP adapter и target-specific поля; Ruler dedicated OMP routing не подтверждён | [model roles][omp-models], [settings][omp-settings], [agent discovery][omp-discovery], [task tool][omp-task] |
| **OpenCode V1** | `opencode.json(c)` inline `agent`; Markdown agents; поля `prompt`, `permission`, `tools`, `variant`, `mode` | Agent с mode `primary`, `subagent` или `all` | Пользователь выбирает primary; LLM вызывает subagent по description и ID | Да, `provider/model`, variant отдельно | Документированная generic per-agent fallback chain в исследованной V1 schema не подтверждена | `task` принимает `subagent_type`, но не внешний backend | rulesync target `opencodev1` генерирует V1; Ruler ориентирован на нативный OpenCode target | [agents docs][oc-agents], [migration][oc-migration] |
| **OpenCode V2** | `opencode.json(c)` inline `agents`; `.opencode/agents/<id>.md`, global `~/.config/opencode/agents`; поля `system`, ordered `permissions[]`, `model`, `mode`, `disabled`, `request` | Agent с mode `primary`, `subagent` или `all` | Primary выбирает пользователь или `default_agent`; LLM видит description и выбирает subagent ID | Да, `provider/model#variant`; без model наследует parent | `default_agent` fallback к `build`, затем первому eligible agent относится к выбору агента, не к model failure; generic model chain в изученной agent schema не найдена | Permission action `subagent` ограничивает child ID, но не выбирает иной харнесс; внешний MCP/custom tool возможен отдельно | rulesync `opencode` генерирует V2; Ruler экспериментально генерирует OpenCode agents | [agents docs][oc-agents], [permissions][oc-permissions], [variants][oc-models], [migration][oc-migration] |
| **Pi example subagent extension** | Extension подключает пример из `packages/coding-agent/examples/extensions/subagent`; agents в `~/.pi/agent/agents/*.md` и `.pi/agents/*.md`; поля `name`, `description`, `tools`, `model`, body | Agent; вызов single, `parallel tasks[]` или `chain[]` | Parent LLM вызывает extension tool и указывает agent; lookup детерминирован | `agent.model` или parent model; parent thinking наследуется только без собственной модели агента | Собственной model fallback policy нет; chain прекращается на первой ошибке, это не failover chain | Extension запускает отдельный процесс текущего `pi` с фиксированными аргументами; поля произвольной команды или внешнего харнесса нет | В rulesync нет Pi subagent adapter; в таблице Ruler Pi не имеет subagents | [README][pi-readme], [agents.ts][pi-agents], [index.ts][pi-index] |
| **rulesync / Ruler как компиляторы** | rulesync: `.rulesync/subagents/*.md`, общие `name`, `description`, `targets`, body и target sections; Ruler: `.ruler/agents/<name>.md`, common `model`, `targets.opencode.*` | Статическое определение агента, не runtime route | Генератор выбирает adapter по target; runtime selection остаётся харнессу | rulesync хранит model в target section; Ruler имеет common model и target override | Не компилируют общую runtime fallback policy между харнессами | Не запускают другой харнесс сами по себе | rulesync: OpenCode V1/V2 и OMP, без Pi и OMO categories; Ruler: OpenCode experimental, без подтверждённых OMP/OMO/Pi routing adapters | [rulesync formats][rs-formats], [rulesync tools][rs-tools], [Ruler README][ruler] |

В строке OMO важно не смешивать локальный launch default OpenCode и конфиг сабагентов. Локальный `opencode.json` задаёт `model: openai/gpt-6-astra-fast`, `small_model: openai/gpt-5.6-luna-fast` и `default_agent: hephaestus` (`.config/opencode/opencode.json:6`). Это не доказывает модель текущей сессии и не заменяет OMO `agents` или `categories`. Тот же файл закрепляет plugin `oh-my-openagent@5.1.13` (`.config/opencode/opencode.json:132`). Версия локального бинарника OpenCode не запускалась и не проверялась, поэтому форма основного конфига сама по себе не классифицируется как установленный V1 или V2.

## Минимальные конфиги показывают разные контракты

Фрагменты ниже проверены по названным схемам и примерам, но не исполнялись. Модели в них являются примерами ссылок и требуют отдельной проверки авторизации и доступности.

### OMO 5.1.13: category с упорядоченными моделями

```jsonc
{
  "[opencode]": {
    "categories": {
      "ultrabrain": {
        "models": [
          { "model": "openai/gpt-6-astra", "reasoning": "max" },
          { "model": "openai/gpt-5.6-sol", "reasoning": "max" }
        ]
      }
    }
  }
}
```

Это сокращение локального `.omo/omo.jsonc:110`. В schema версии `5.1.13` порядок моделей значим: первая является основной, остальные образуют fallback candidates ([categories.ts][omo-categories]). Из одного списка нельзя заключить, что любой runtime error автоматически переключит модель. Конфиг отдельно различает `model_fallback` и `runtime_fallback` ([oh-my-opencode-config.ts][omo-config-schema]); синхронный task fallback обрабатывает retry-worthy prompt или polling errors, а не оценку качества ответа ([sync fallback][omo-sync-fallback]).

Локальный OMO определяет 11 agents и 9 categories (`.omo/omo.jsonc:11`, `.omo/omo.jsonc:101`). `librarian` и `explore` используют `openai/gpt-6-luna-fast` с `reasoning: low` (`.omo/omo.jsonc:36`, `.omo/omo.jsonc:44`), `quick` задаёт ту же пару (`.omo/omo.jsonc:146`), `deep-low` и `deep-high` используют разные модели (`.omo/omo.jsonc:122`, `.omo/omo.jsonc:130`). Восемь из девяти категорий содержат одного кандидата; только `ultrabrain` содержит двух. Следовательно, локально большинство явных цепочек не дают второй модели. `team_mode.max_parallel_members` и `max_members` относятся к team mode, который локально выключен, а не к общему лимиту background tasks (`.omo/omo.jsonc:4`).

**Background agents в OMO** используют тот же выбор agent/category, но иной lifecycle: `run_in_background: true` возвращает управление с task ID, завершение доставляется уведомлением, результат читается через `background_output`; `false` означает ожидание результата. Это не новый класс модели и не quality escalation. Контракт параметров описан в [orchestration guide][omo-orchestration] и [task params][omo-task-params]; эти ссылки относятся к текущему `dev`, тогда как OpenCode dispatch версии `5.1.13` отдельно подтверждён [tagged tool source][omo-delegate-tools]. Effective concurrency нужно проверять отдельно от локальных team-mode лимитов.

### OMP: роли доступности отдельно от retry fallback

```yaml
modelRoles:
  default: anthropic/claude-sonnet-4-5
  slow: anthropic/claude-opus-4-5:high
  plan: anthropic/claude-opus-4-5
  advisor: anthropic/claude-sonnet-4-5:medium
retry:
  fallbackChains:
    memory:
      - openai/gpt-4.1-mini
    tiny: []
```

`modelRoles` и `retry` документированы раздельно ([settings, model roles and retry][omp-settings]). Здесь `retry.fallbackChains.memory` задаёт цепочку для роли, а `tiny: []` явно отключает её для этой роли; применение зависит от общей retry policy. Для роли также допустим comma list, выбирающий первую доступную модель при resolution, но это не означает переключение после runtime failure. Суффикс `:high` задаёт effort для конкретной ссылки. Файл `models.yml` служит каталогом provider/model, а не картой role routing ([models docs][omp-models]).

### OMP: агент может ссылаться на role

```yaml
---
name: reviewer
description: Review correctness and regression risks.
model: "@review"
tools: [read, grep]
thinking-level: high
blocking: true
---
Return findings with file references.
```

Это минимальная адаптация официальной agent schema ([task agent discovery][omp-discovery]). `name` и `description` обязательны, body становится system prompt. Ссылка `@review` требует отдельного `modelRoles.review`, например `openai/gpt-5.4:high`, как в официальном примере. `blocking: true` принуждает inline execution даже при включённом `async.enabled`. Модель разрешается по приоритету `task.agentModelOverrides[name]`, затем frontmatter, затем active parent с fallback. `tools` ограничивает built-ins, но MCP, extensions и custom tools считаются добавочными, поэтому это не полный security sandbox. Поле `spawns` ограничивает типы дочерних агентов; отдельно действуют `task.disabledAgents`, recursion-depth guard и plan-mode ограничения.

**OMP умеет фазовый model routing без смены харнесса.** Frontmatter `prewalk: true` или `prewalk: "@smol"` запускает агента на исходной модели и переключает на target при первом edit/write; `task.agentPrewalk` переопределяет frontmatter. Для `task.agentPrewalkAuto` документирован judge по assignment при запуске. Это сочетание явной декларации, события и опционального классификатора, а не fallback после ошибки. `task.enableEffort` открывает coarse-поле `lo/med/hi`, отображаемое в поддерживаемые уровни выбранной модели с учётом `task.maxEffort`; оно не является общим числовым thinking budget ([discovery: parsing, prewalk and precedence][omp-discovery]).

OMP также поддерживает `task.perCallModel`, но по умолчанию он выключен. В режимах `eval` или `on` оператор разрешает модель и allowlist, причём project config может только сузить разрешение. Одобренная per-call модель конфликтует с fixed agent override и отключает retry fallback, context promotion и prewalk. Недоступная модель завершается ошибкой, а не молча заменяется parent ([task agent discovery][omp-discovery]). Это полезная жёсткая семантика для внешнего роутера: явный model choice не должен незаметно превращаться в иной маршрут.

### OpenCode V1: tools и permission являются отдельными полями

```json
{
  "agent": {
    "reviewer": {
      "prompt": "Review correctness and report findings.",
      "model": "openai/gpt-5.6-sol",
      "variant": "high",
      "mode": "subagent",
      "tools": { "bash": false, "write": false }
    }
  }
}
```

V1 использует `agent`, `prompt`, permission map и tool booleans. Отдельное поле `variant` не следует механически переносить в V2 request body ([migration guide][oc-migration]).

### OpenCode V2: model variant входит в model ref

```json
{
  "agents": {
    "reviewer": {
      "description": "Review correctness and regression risks.",
      "system": "Return findings with evidence; do not edit.",
      "model": "openai/gpt-5.6-sol#high",
      "mode": "subagent",
      "permissions": [
        { "action": "edit", "resource": "*", "effect": "deny" }
      ]
    }
  }
}
```

V2 переименовывает `prompt` в `system`, `agent` в `agents`, `permission` в ordered `permissions[]`; actions `shell`, `subagent`, `edit` заменяют V1 names `bash`, `task`, `write/patch` ([migration guide][oc-migration]). Правила permissions применяются по порядку и ресурсу ([permissions docs][oc-permissions]). Parent может запретить вызов конкретного child ID через action `subagent`, но child permissions не документированы как автоматическое пересечение с parent. Поэтому внешний роутер обязан проверять effective policy, а не считать наследование безопасным по умолчанию.

Смешивать поколения опасно. Если definition содержит любой V2 discriminator, включая `permissions`, `request`, `system` или `disabled`, весь объект трактуется как V2, а V1 `tools`, `permission`, `name` и `temperature` игнорируются с warning ([migration guide][oc-migration]). Rulesync adapter для OpenCode V2 преобразует V1-shaped options и может писать `temperature`, `top_p` и `options` в `request.body`, но migration docs указывают, что request body options пока не отправляются. Такой output синтаксически переносим, но поведенчески неэффективен.

### Pi: подключаемый example, а не core subagent schema

```yaml
---
name: reviewer
description: Review correctness and regression risks.
model: openai/gpt-5.6-sol
tools: read,grep
---
Return findings with file references.
```

Официальный пример extension читает agents из user и project directories; при scope `both` project definition перекрывает user definition с тем же именем ([README][pi-readme], [agents.ts][pi-agents]). Поля агента ограничены `name`, `description`, optional `tools`, optional `model` и body. Dedicated thinking field парсер не читает. При запуске `agent.model ?? parent model`; parent `--thinking` передаётся только если agent model не закреплена ([index.ts][pi-index]).

Вызов поддерживает single `{agent, task}`, parallel `tasks[]` и sequential `chain[]` с `{previous}`. Пример жёстко ограничивает batch восемью задачами и concurrency четырьмя; chain завершается на первой ошибке. Это orchestration control, не цепочка моделей. Процесс запускается через текущий executable `pi` с `--mode json -p --no-session`; произвольного поля command или harness нет ([index.ts][pi-index]). Отдельный процесс даёт отдельный context, но не доказывает filesystem или network isolation.

### rulesync: общий identity, целевые модели

```yaml
---
name: reviewer
description: Review correctness and regression risks.
targets: [opencode, omp]
opencode:
  model: openai/gpt-5.6-sol
  variant: high
omp:
  model: "@review"
  thinkingLevel: high
---
Return findings with evidence.
```

Этот пример показывает подтверждённую форму общей identity и target-specific sections, а не обещание эквивалентности моделей. В текущем rulesync common schema содержит `name`, `description`, `targets` и target blocks, но общего portable `model` не подтверждает ([base schema][rs-base]). OpenCode adapter генерирует V2, `opencodev1` генерирует V1; оба пишут в одинаковые native paths, поэтому их нельзя генерировать одновременно ([OpenCode adapter][rs-opencode]). OMP adapter сохраняет собственные fields verbatim, но passthrough не делает семантику общей ([OMP adapter][rs-omp]). Pi adapter в subagent processor отсутствует ([processor][rs-processor]).

### Ruler: отдельный движущийся эксперимент

```yaml
---
name: reviewer
description: Review correctness and regression risks.
model: inherit
targets:
  opencode:
    model: openai/gpt-5.6-sol
---
Return findings with evidence.
```

Ruler объявляет subagents experimental и включает их только через `--subagents` или `[agents]` ([Ruler README][ruler]). Общий `model` может быть `inherit`, OpenCode target имеет model и permission override. Пример намеренно показывает только проверенную модельную настройку: полноценное соответствие генерируемых Ruler permissions текущему OpenCode V2 в этом исследовании не установлено. Таблица не заявляет Pi subagents; dedicated generators для OMP routing и OMO categories не подтверждены. В отличие от закреплённых OMO, OMP и Pi источников, ссылка ведёт на движущуюся ветку `main`.

## Одинаковые слова скрывают разные правила исполнения

### Availability selection, runtime fallback и quality escalation

**Availability selection** происходит до запуска. В OMP comma list внутри `modelRoles` выбирает первую доступную модель. Это полезно для разных подписок, но не говорит, что делать после timeout или invalid response ([settings][omp-settings]).

**Runtime fallback** реагирует на ошибку запуска или исполнения. В OMO упорядоченный `models[]` задаёт кандидатов, но конкретное применение зависит от fallback settings и retry-worthy conditions ([config schema][omo-config-schema], [sync fallback][omo-sync-fallback]). В OMP runtime retry живёт в отдельном `retry.fallbackChains`. У Pi example такой политики нет, а ошибка в chain останавливает цепь.

**Quality escalation** требует оценки результата. Локальная пара OMO `deep-low` и `deep-high` подходит для политики вроде «сначала дешёвый проход, затем сильный reviewer», но автоматический переход между ними не следует из config. Его должен инициировать orchestrator или внешний judge. Название категории не является триггером качества.

Для Paseo эти случаи нужно хранить раздельно. Один массив `fallbacks` слишком неоднозначен: он смешает недоступность до запуска, retry после transport error и эскалацию после неудовлетворительной проверки. При каждом переходе заново проверяются model availability, privacy, tools, permissions, workspace и budget.

### `tools: []` является прямым контрпримером переносимости

В OMP `tools: []` означает отсутствие built-in tools, хотя MCP, extension и custom tools остаются добавочными ([task agent discovery][omp-discovery]). В Pi parser пустой список превращает в `undefined`; launcher тогда не передаёт `--tools`, и child получает defaults ([agents.ts][pi-agents], [index.ts][pi-index]). Один и тот же YAML intent, перенесённый буквально, меняет «никаких built-ins» на «инструменты по умолчанию».

Следствие для router manifest: хранить надо не native tokens, а намерение, например `capabilities.filesystem: read` и `capabilities.write: deny`. Adapter обязан либо доказать соответствующий native contract, либо вернуть `unsupported`. Пустой массив нельзя считать универсальным deny-all.

### Permissions, trust и headless mode не образуют общий sandbox

OpenCode V2 использует ordered action/resource/effect rules; OMP tool list ограничивает только built-ins; Pi example запускает отдельный процесс без обещания sandbox. В Pi `confirmProjectAgents` по умолчанию спрашивает подтверждение только когда `ctx.hasUI`; доверенный same project может обойти prompt, поэтому это не универсальная headless защита ([index.ts][pi-index]).

Description является routing hint для LLM, а не permission boundary и не classifier. OMO и OpenCode показывают описание оркестратору; OMP использует description при выборе task agent. В Pi example definition содержит description, но сам tool принимает явно выбранный agent ID; автоматическая публикация всех descriptions в tool schema и ранжирование агентов по ним этим примером не подтверждены ([Pi discovery][pi-agents], [Pi dispatch][pi-index]). Exact ID lookup после выбора детерминирован; источник самого выбора нужно отличать от lookup.

## Локальный OMO и rulesync уже демонстрируют нужное разделение

Локальный OMO хранит канонический config в `.omo/omo.jsonc`; top schema URL указывает на moving `dev`, хотя plugin закреплён на `5.1.13` (`.omo/omo.jsonc:1`, `.config/opencode/opencode.json:132`). Пользовательский путь текущего общего конфига: `~/.omo/omo.jsonc`; прежние `oh-my-openagent.json(c)` не следует автоматически считать активным источником. Для выводов о semantics отчёт использует tag `v5.1.13`, а local file использует только как свидетельство настройки. Содержимое `~/.omo/omo.jsonc` также прочитано и совпадает с проектным файлом; symlink-идентичность не проверялась.

Текущая OMO dev documentation описывает shared base с `[opencode]`, `[native]`, `[codex]` и profiles ([moving configuration docs][omo-dev-config]). Это shared multi-harness configuration, но не доказательство cross-harness execution. В `v5.1.13` delegate tool имеет взаимоисключающие `category` и `subagent_type`, создаёт child OpenCode session через client API и не принимает harness/backend selector ([delegate types][omo-delegate-types], [delegate tools][omo-delegate-tools]). MCP или custom shell tool может быть мостом, но native agent/category schema его не предоставляет.

Локальный rulesync настроен на `opencode`, `claudecode`, `codexcli`, включает `subagents` и работает global (`.rulesync-global/rulesync.jsonc:3`, `.rulesync-global/rulesync.jsonc:12`, `.rulesync-global/rulesync.jsonc:23`). OMP и Pi targets в этом файле отсутствуют. Source agent `artificer` хранит модели именно в `claudecode`, `codexcli` и `opencode` sections (`.rulesync-global/.rulesync/subagents/artificer.md:12`). Это уже правильная стратегия: общая роль, целевые model IDs и permission details.

Отдельное правило для Codex явно приказывает вызвать `artificer` при запросе визуализации (`.rulesync-global/.rulesync/rules/50-codex-subagents-routing.md:9`). Оно показывает разницу между **definition** и **selection policy**: model mapping не заставляет runtime выбрать агента. Наличие source declarations не доказывает, что outputs сгенерированы, что установленная версия rulesync их поддерживает или что runtime вызвал агента. Генератор в этом исследовании не запускался.

## Переносимая декларация должна быть намеренно маленькой

Почти общий знаменатель выглядит так:

| Поле | Что переносится | Что обязан проверить adapter |
|---|---|---|
| `id` / `name` | Стабильная identity route | Native naming rules и collisions |
| `description` | Подсказка человеку или LLM | Не выдавать hint за deterministic trigger |
| `instructions` | System/body prompt | Роль prompt в конкретном runtime |
| `modelRef` per backend | Явная native model string или inherit | Auth, availability, variant syntax, parent inheritance |
| `scope` | User/project/both intent | Поиск ближайшего project file, override order, trust prompt |
| `toolIntent` | Read, write, shell, network, MCP intent | Native tool names, additive tools, effective deny behavior |
| `effort` optional | Нормализованное пожелание | Допустимые значения и связь с model pin |

Categories, OMP roles, OpenCode modes и Pi invocation forms не следует насильно сводить один к одному. Category описывает тип задачи, role может разрешать model availability, mode задаёт eligibility вызова, profile часто содержит launch policy. Loss-aware adapter должен либо преобразовать конкретный смысл, либо сохранить его в `nativeOverrides`, либо отказать.

Ниже проектное предложение автора отчёта, **не нативный конфиг ни одного продукта**:

```yaml
routes:
  review:
    description: Review correctness and regression risks.
    selection: { harness: opencode, profile: reviewer }
    constraints: { write: deny, network: deny }
    nativeOverrides:
      opencode: { model: "openai/gpt-5.6-sol#high" }
      omp: { model: "@review", blocking: true }
      pi: { model: "openai/gpt-5.6-sol", tools: "read,grep" }
```

Даже в такой схеме нужны три отдельные сущности:

1. `route definition` описывает кандидата и native mappings.
2. `selection policy` выбирает harness/profile по task type, complexity, privacy, cost и доступности.
3. `execution policy` запускает child, повторно проверяет constraints, собирает результат и решает retry, fallback или judge escalation.

## Архитектура над Paseo не должна повторять нативные runtimes

Рекомендуемая граница проста. **Общий policy layer над Paseo выбирает harness и profile.** Capability registry хранит версию adapter, доступные модели, supported constraints и способ foreground/background запуска. Rulesync доставляет agent definitions для OpenCode и OMP, где adapter уже существует; Ruler может быть альтернативой для OpenCode, если приемлем экспериментальный статус. OMO categories остаются native override, а Pi требует отдельного adapter или прямого extension config.

После выбора Paseo запускает нужный профиль, а нативный runtime создаёт дочернего агента. Внешний слой не должен повторять OpenCode child sessions, OMP recursion, Pi process protocol или OMO continuation hooks. Он должен записать resolved harness, profile, model, effort, effective permissions, reason выбора, fallback reason и result status.

Fallback является новым маршрутом, а не заменой одной строки model. Перед ним заново проверяются privacy и network policy, разрешение записи, project trust, headless behavior, доступность модели и лимит стоимости. Если hard constraint невозможно доказать на target, candidate исключается. Prompt вроде «не меняй файлы» не заменяет enforcement.

Judge или reviewer другого model family полезен как quality escalation, но это отдельная policy. Он не должен автоматически получать более широкие инструменты, сеть или доступ к приватному контексту. Аналогично background mode является execution property, а не обещанием независимого sandbox.

## Границы доказательств

Проверены документы и исходники, перечисленные ниже, а также локальные конфиги по указанным строкам. Харнесс, project code и generators не исполнялись; пакеты не устанавливались. Поэтому не проверены live behavior, auth, фактическая доступность моделей, installed versions кроме plugin pin в конфиге, effective permissions после запуска и round trip генераторов.

OMO `v5.1.13`, OMP commit `e4fe8782978e19c5de8b8830d050b95e63fc89ca` и Pi commit `a588a7bc4d1bc16554ed2a8044fd4be72ce26ec9` являются snapshots. OMO dev docs, OpenCode docs, rulesync `main` и Ruler `main` движутся. Текущее переименование OMO Metis/Momus в dev documentation показывает version drift, но не доказывает, что локальные keys сломаны.

Не подтверждены: generic runtime fallback chain в исследованной OpenCode agent schema; native cross-harness selector в OMO, OMP, OpenCode или Pi example; Pi dedicated thinking field; Pi subagent adapter в rulesync; dedicated OMP, OMO category или Pi routing generators в Ruler. Формулировка «не подтверждено» означает предел прочитанных первичных источников, а не глобальное доказательство отсутствия.

## Источники

### OMO, snapshot `v5.1.13`

[omo-categories]: https://github.com/code-yeongyu/oh-my-openagent/blob/v5.1.13/packages/omo-opencode/src/config/schema/categories.ts
[omo-agent-overrides]: https://github.com/code-yeongyu/oh-my-openagent/blob/v5.1.13/packages/omo-opencode/src/config/schema/agent-overrides.ts
[omo-config-schema]: https://github.com/code-yeongyu/oh-my-openagent/blob/v5.1.13/packages/omo-opencode/src/config/schema/oh-my-opencode-config.ts
[omo-delegate-tools]: https://github.com/code-yeongyu/oh-my-openagent/blob/v5.1.13/packages/omo-opencode/src/tools/delegate-task/tools.ts
[omo-delegate-types]: https://github.com/code-yeongyu/oh-my-openagent/blob/v5.1.13/packages/omo-opencode/src/tools/delegate-task/types.ts
[omo-sync-fallback]: https://github.com/code-yeongyu/oh-my-openagent/blob/v5.1.13/packages/omo-opencode/src/tools/delegate-task/sync-task-fallback.ts
[omo-dev-config]: https://github.com/code-yeongyu/oh-my-openagent/blob/dev/docs/reference/configuration.md
[omo-orchestration]: https://github.com/code-yeongyu/oh-my-openagent/blob/dev/docs/guide/orchestration.md
[omo-task-params]: https://github.com/code-yeongyu/oh-my-openagent/blob/dev/packages/senpi-task/src/tools/task/params.ts#L30-L75

### OMP, snapshot `e4fe8782978e19c5de8b8830d050b95e63fc89ca`

[omp-models]: https://github.com/can1357/oh-my-pi/blob/e4fe8782978e19c5de8b8830d050b95e63fc89ca/docs/models.md#L5-L15
[omp-settings]: https://github.com/can1357/oh-my-pi/blob/e4fe8782978e19c5de8b8830d050b95e63fc89ca/docs/settings.md#L435-L462
[omp-discovery]: https://github.com/can1357/oh-my-pi/blob/e4fe8782978e19c5de8b8830d050b95e63fc89ca/docs/task-agent-discovery.md
[omp-task]: https://github.com/can1357/oh-my-pi/blob/e4fe8782978e19c5de8b8830d050b95e63fc89ca/docs/tools/task.md

### OpenCode, движущаяся документация

[oc-agents]: https://opencode.ai/docs/agents/
[oc-permissions]: https://opencode.ai/docs/permissions/
[oc-models]: https://opencode.ai/docs/models/#variants
[oc-migration]: https://github.com/anomalyco/opencode/blob/dev/services/site/src/docs/content/migrate-v1.mdx

### Pi, snapshot `a588a7bc4d1bc16554ed2a8044fd4be72ce26ec9`

[pi-readme]: https://github.com/badlogic/pi-mono/blob/a588a7bc4d1bc16554ed2a8044fd4be72ce26ec9/packages/coding-agent/examples/extensions/subagent/README.md
[pi-agents]: https://github.com/badlogic/pi-mono/blob/a588a7bc4d1bc16554ed2a8044fd4be72ce26ec9/packages/coding-agent/examples/extensions/subagent/agents.ts
[pi-index]: https://github.com/badlogic/pi-mono/blob/a588a7bc4d1bc16554ed2a8044fd4be72ce26ec9/packages/coding-agent/examples/extensions/subagent/index.ts

### rulesync и Ruler, движущиеся ветки `main`

[rs-formats]: https://github.com/dyoshikawa/rulesync/blob/main/docs/reference/file-formats.md
[rs-tools]: https://github.com/dyoshikawa/rulesync/blob/main/docs/reference/supported-tools.md
[rs-base]: https://github.com/dyoshikawa/rulesync/blob/main/src/features/subagents/rulesync-subagent.ts
[rs-opencode]: https://github.com/dyoshikawa/rulesync/blob/main/src/features/subagents/opencode-subagent.ts
[rs-omp]: https://github.com/dyoshikawa/rulesync/blob/main/src/features/subagents/omp-subagent.ts
[rs-processor]: https://github.com/dyoshikawa/rulesync/blob/main/src/features/subagents/subagents-processor.ts
[ruler]: https://github.com/intellectronica/ruler/blob/main/README.md#subagents-support-experimental

## Вывод

Общий формат оправдан как **loss-aware manifest намерений**, а не как универсальный исполняемый agent config. Он сокращает дублирование identity, instructions и policy, но только adapters могут доказать, что конкретный model, effort, tool и permission contract сохранился.

Для Paseo практичная ставка состоит не в новом subagent runtime, а в проверяемом выборе уже существующего runtime. Так сохраняются сильные стороны OMO categories, OMP roles и prewalk, OpenCode permissions и Pi process isolation по context, не выдавая их разные механизмы за одну магическую абстракцию.
