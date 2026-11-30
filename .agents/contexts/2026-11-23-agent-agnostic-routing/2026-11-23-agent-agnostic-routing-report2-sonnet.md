# Ресёрч №2: роутинг внутри харнессов и в конфигах (срез 2026-11-24)

Отчёт по брифу `2026-11-23-agent-agnostic-routing-brief-2.md`. Направление: Kilo Code, Roo Code, Cline, Aider, Goose, Crush, Qwen Code, Continue, rulesync, Ruler. Собран из четырёх параллельных под-ресёрчей; каждый факт в каждом под-ресёрче получен открытием первоисточника (WebFetch страниц документации, `gh api`/прямое чтение исходников на GitHub), не только поисковой выдачи. Даты чтения источников — 2026-11-24.

**Важный методологический результат, не предполагавшийся при постановке брифа**: два из восьми целевых харнессов не существуют в том виде, в каком их называет бриф.
- **Roo Code архивирован владельцем 15 мая 2026** (`github.com/RooCodeInc/Roo-Code`: «This repository was archived... read-only», README: «shut down on May 15th»). Документация ниже по Roo Code описывает историческое, не актуальное состояние.
- **Kilo Code ребрендирован в «Kilo»** — CLI-продукт, по собственному FAQ форк OpenCode, а не классическое VS Code-расширение. Старая схема `.kilocodemodes` — legacy-формат; **Orchestrator mode помечен deprecated**, заменяется «native subagents».
- **Lead/Worker у Goose удалён** из актуальных версий (подтверждено блог-постом block/goose: «Lead/Worker mode has been removed from goose, as has the Planning Mode that replaced it»). Бриф предполагал, что механизм есть — это устарело.

## Главная таблица

| Харнесс | Файл/ключи конфига | Единица роутинга | Кто решает | Модель per unit | Fallback/эскалация | Делегирование в другой харнесс | Покрытие rulesync/Ruler | Ссылка |
|---|---|---|---|---|---|---|---|---|
| **Kilo (бывш. Kilo Code)** | Markdown+YAML frontmatter в `.kilo/agents/` (legacy: `.kilocode/agents/`), либо ключ `agent` в `kilo.jsonc`. Поля: `description`, `model` (`provider/model`), `prompt`, `mode` (`primary`/`subagent`/`all`), `permission`, `steps`, `temperature`, `top_p`, `variant`, `hidden`, `disable` | Agent (built-in: code/ask/plan/debug; Orchestrator — **deprecated**) | Пользователь — UI-дропдаун/`/agents`/`Cmd+.` для primary-агентов; для subagent — родительский агент сам решает через tool-call (имя тула для текущего CLI не подтверждено; `new_task` — только в legacy-коде) | `model: provider/model` прямо в конфиге агента, профилей как отдельного слоя нет | Не описан в документации | Не подтверждено — делегирование, судя по всему, только внутри Kilo | rulesync: да, под именем `kilocode` (rules→`AGENTS.md`, mcp→`.kilocode/mcp.json`, skills→`.claude/skills/`); поле `model` для субагентов **НЕ переносится** (Kilo Code отсутствует в списке 6 целей rulesync с переносом `model`). Ruler: Kilo Code — rules-таргет `kilocode`; subagents-экспериментальная фича Ruler Kilo Code не включает в список native-таргетов | kilo.ai/docs/customize/custom-modes, github.com/Kilo-Org/kilocode |
| **Roo Code** (архивирован 2026-05-15) | `.roomodes` (YAML/JSON, ключ `customModes`), глобально `settings/custom_modes.yaml`. Поля: `slug`, `name`, `description`, `roleDefinition`, `whenToUse`, `customInstructions`, `groups` (`read`/`edit`/`command`/`mcp`, edit — tuple с `fileRegex`) | Mode | Orchestrator (Boomerang): LLM сама решает разбивку и `mode` подзадачи через тул `new_task`, под гейтом подтверждения пользователем (по умолчанию approve на старте/завершении каждой подзадачи, можно включить авто-подтверждение) | Явного поля `apiConfiguration` в схеме мода нет; привязка модели к моду — через UI «Sticky Models» (ручная/автозапоминаемая), подзадачи Orchestrator наследуют профиль родителя на всё время жизни | Не описан | Не подтверждено — делегирование только между modes внутри Roo Code | rulesync: да, под именем `roo` (⚠️ deprecated-метка в rulesync); Ruler: rules-таргет `roo` есть, но Roo Code **явно исключён** из native-subagent-таргетов Ruler («Windsurf, RooCode, Aider, Gemini CLI, and others are skipped with a warning») | roocodeinc.github.io/Roo-Code/features/custom-modes, /boomerang-tasks, /api-configuration-profiles, github.com/RooCodeInc/Roo-Code |
| **Cline** | UI-настройка (тоггл «Use different models for Plan and Act»), не файл конфига; точные имена JSON-ключей в публичной документации не найдены | Plan mode / Act mode | Человек — ручное переключение (кнопка/команда); автопереключения нет | Да: отдельная модель на Plan и на Act, если тоггл включён | Не подтверждено | Не найдено: `/newtask` — «developer handoff» (чистый контекст, перенос прогресса), не вызов внешнего coding-agent | rulesync: да, `cline` в списке таргетов (rules/ignore/mcp/commands/subagents/skills/hooks/permissions, без деталей по модели/режиму). Ruler: rules-файл `.clinerules`, без MCP/model/mode полей | docs.cline.bot/features/plan-and-act, /focus-chain |
| **Aider** | `.aider.conf.yml` / CLI-флаги: `--model`, `--editor-model`, `--weak-model`, `--architect`, `--editor-edit-format`, `--auto-accept-architect` | Роль: main (architect) / editor / weak | Пользователь явно задаёт роль→модель в конфиге/флагах; внутри запуска Aider сам решает, когда звать weak-model (commit message, суммаризация истории чата) | Да: main model, editor model (дефолт зависит от `--model`, override через `--editor-model`), weak model (аналогично, override через `--weak-model`) | Явного fallback/retry-on-error флага в опциях не найдено | Не найдено | rulesync: **aider не упомянут** в README. Ruler: `aider` указан — rules `AGENTS.md`, config `.aider.conf.yml`, MCP `.mcp.json`; перенос ролей main/editor/weak в README не описан | aider.chat/docs/config/options.html, /usage/modes.html, /git.html |
| **Goose** | `recipe.yaml`: `settings.goose_provider`/`settings.goose_model`; env `GOOSE_SUBAGENT_PROVIDER`/`GOOSE_SUBAGENT_MODEL`. **Lead/Worker (`GOOSE_LEAD_MODEL` и т.п.) удалён из продукта** | Subagent / Subrecipe | Главный агент сам решает, когда спавнить subagent, по естественноязыковому запросу пользователя — не детерминированное правило | Приоритет: `recipe.settings.goose_provider/goose_model` > `GOOSE_SUBAGENT_PROVIDER/GOOSE_SUBAGENT_MODEL` > модель родительской сессии | `GOOSE_SUBAGENT_MAX_TURNS` (наследует `GOOSE_MAX_TURNS`, иначе 1000), таймаут 5 минут на subagent; при неудаче — без вывода, эскалации к «lead» нет (механизм удалён) | **Да, исходящее**: Goose как ACP-клиент — `GOOSE_PROVIDER=claude-acp`/`codex-acp` через бинари `claude-agent-acp`/`codex-acp`; расширения Goose передаются внешнему агенту как MCP-серверы | rulesync: да, Goose в таблице поддержки (rules/mcp/skills; субагенты → `.goose/agents/`). Ruler: таргет `goose` → `.goosehints`, MCP не указан | goose-docs.ai/docs/guides/recipes/recipe-reference, /acp-providers, /blog/.../lead-worker-model (удаление подтверждено) |
| **Crush** | `crush.json` (формат деклариван **deprecated**, актуальный — `crushrc`); документированные ключи: `$schema`, `env`, `providers`, `mcp`, `options.tui.active_theme` | Не подтверждено — документированной единицы «агент→модель» в README не нашлось | Не подтверждено | Не подтверждено — предположение задания про отдельные модели для «Coder»/«Task» агента **не нашло подтверждения** в README | Не упомянуто | Не упомянуто | rulesync: да, `crush` (rules+commands+skills, добавлен в релизе v16.22.0, skills → `.crush/skills/`). Ruler: таргет `crush` → `CRUSH.md`, MCP → `.crush.json` | github.com/charmbracelet/crush (README) |
| **Qwen Code** | Путь файла настроек на странице репозитория не назван явно; Ruler называет `.qwen/settings.json` как MCP-конфиг | SubAgents упомянуты («delegate focused subtasks to specialized agents with their own context and toolsets»), но наличие собственной модели у каждого subagent **не подтверждено** — модель описана только на уровне провайдера (OpenAI/Anthropic/Gemini/Qwen/Ollama/vLLM) | Не подтверждено | Не подтверждено | Не подтверждено | **Входящее** подтверждено: Claude/Codex могут делегировать задачи в Qwen Code через ACP («Qwen Code Claw»); исходящее не упомянуто | rulesync: да, целевой идентификатор `qwen`/«Qwen Code». Ruler: `qwen` → `AGENTS.md`, MCP → `.qwen/settings.json` | github.com/QwenLM/qwen-code (README) |
| **Continue** | `config.yaml`, блок `models:`, поле `roles:` на модели (`chat`/`autocomplete`/`edit`/`apply`/`embed`/`rerank`/`summarize`) | Роль → модель | Смешанно: назначение роли на модель статично в конфиге, но **активную модель для роли пользователь переключает через UI-дропдаун** — не чисто детерминированная автоматика без участия человека | Одна модель может иметь несколько ролей; дефолт ролей `[chat, edit, apply, summarize]`, если не заданы edit/apply — используется chat-модель | Явной цепочки эскалации нет; только fallback на chat-модель при отсутствии edit/apply | Не упомянуто | **Continue отсутствует в Ruler** (ни одной строки в README). rulesync: присутствует, но помечен ⚠️ deprecated/«frozen-compatibility target» — не следит за апстримом | docs.continue.dev/reference, /customize/model-roles/intro |

## Фрагменты реальных конфигов

**Kilo** (`kilo.jsonc`, kilo.ai/docs/customize/custom-modes):
```jsonc
"docs-writer": {
  "model": "anthropic/claude-sonnet-4-20250514"
  // prompt/permission/steps и т.п. — источник не процитировал блок целиком
}
```

**Roo Code** (`.roomodes`, roocodeinc.github.io/Roo-Code/features/custom-modes):
```yaml
customModes:
  - slug: docs-writer
    name: 📝 Documentation Writer
    # groups с fileRegex-tuple для ограничения edit на доки
```

**Cline** — чисто UI-настройка, файлового фрагмента нет (тоггл «Use different models for Plan and Act» в настройках расширения).

**Aider** (`.aider.conf.yml`, aider.chat/docs/config/options.html):
```yaml
model: xxx
editor-model: xxx
weak-model: xxx
architect: false
editor-edit-format: xxx
auto-accept-architect: true
```
Из доки: «Aider sends the `--weak-model` a copy of the diffs and the chat history and asks it to produce a commit message» (aider.chat/docs/git.html).

**Goose** (`recipe.yaml`, goose-docs.ai/docs/guides/recipes/recipe-reference):
```yaml
settings:
  goose_provider: "anthropic"
  goose_model: "claude-sonnet-4-20250514"
  temperature: 0.7
  max_turns: 50
sub_recipes:
  - name: "security_scan"
    path: "./subrecipes/security-analysis.yaml"
    values:
      scan_level: "comprehensive"
```
Goose как ACP-клиент (goose-docs.ai/docs/guides/acp-providers):
```bash
export GOOSE_PROVIDER=claude-acp
export GOOSE_MODEL=default
export GOOSE_MODE=smart-approve
```

**Crush** (`crush.json`, github.com/charmbracelet/crush README):
```json
{
  "$schema": "https://charm.land/crush.json",
  "env": { "AWS_PROFILE": "my-sso-profile" },
  "providers": { "bedrock": { "aws_auth_refresh": "aws sso login --profile my-sso-profile" } },
  "options": { "tui": { "active_theme": "gruvbox-dark" } }
}
```

**Continue** (`config.yaml`, docs.continue.dev/reference):
```yaml
models:
  - name: GPT-4o
    provider: openai
    model: gpt-4o
    roles:
      - chat
      - edit
      - apply
```

## rulesync и Ruler — что реально переносят (проверено по исходникам, не README)

**rulesync** (dyoshikawa/rulesync): README декларирует ~70 target-харнессов плюс AGENTS.md/AgentsSkills. Субагенты — да, source `.rulesync/subagents/*.md`, общая Zod-схема (`src/features/subagents/rulesync-subagent.ts`) содержит только `targets`, `name`, `description` + per-tool passthrough-секции. **Общего поля `model` на уровне source-схемы нет.** Модель видна только внутри tool-specific секций:
- Claude Code (`claudecode-subagent.ts`): своя схема с `model: z.optional(z.string())`, переносится round-trip через секцию `claudecode: {...}`.
- Roo Code (`roo-subagent.ts`): целевая `RooModeSchema` содержит только `slug, name, description, roleDefinition, whenToUse, groups, customInstructions` — **ни `model`, ни `apiConfiguration` там нет**. По коду подтверждено: rulesync НЕ переносит модель в Roo Code.

Итог: rulesync переносит `model` только между форматами, у которых он сам есть в целевой схеме (прежде всего Claude Code) — это не универсальное каноническое поле, а поле внутри per-tool секции источника.

**Ruler** (intellectronica/ruler): 33 rules-таргета. Вопреки гипотезе брифа («Ruler — только rules+MCP»), Ruler **экспериментально** (флаг `--subagents`, по умолчанию выключен) умеет компилировать субагентов с полем `model`, источник `.ruler/agents/<name>.md` (frontmatter `name, description, tools, model, readonly, is_background` + `targets.opencode.{model,permission}`). Код `SubagentsProcessor.ts` переносит `model` с адаптацией под каждый таргет:
- Claude Code/CodeBuddy: прямой перенос `meta.model = fm.model`.
- Cursor: `model: fm.model ?? 'inherit'`.
- Codex CLI: алиасы Claude (`sonnet/opus/haiku/inherit`) дропаются с warning, иначе пишется в `config.model`.
- GitHub Copilot: `model` пишется, кроме `inherit` (тогда `disable-model-invocation: true`).
- OpenCode: резолв `targets.opencode.model` > shared `model` > inherit, формат `provider/model`, обязательный `mode: subagent`.
- **Roo Code, Windsurf, Aider, Gemini CLI — явно «skipped with a warning»**: Ruler переносит для них rules-файл, но не субагента/модель.

MCP: у rulesync есть отдельная feature (`src/features/mcp`, детали source-формата не вскрыты). У Ruler — `.ruler/mcp.json` (легаси) и предпочтительный `ruler.toml` c `[mcp_servers.<name>]` + per-agent overrides.

## Общий знаменатель (кандидат в переносимую схему роутинга)

Поля, которые реально встречаются почти у всех харнессов и уже умеют переноситься хотя бы одним компилятором:
- **`model` как строка `provider/model` на уровне агента/мода** — Kilo, Claude Code, OpenCode, Cursor, Codex CLI, Continue (`roles` → модель), Aider (роль→модель через CLI-флаги); Ruler уже переносит это поле с per-target адаптацией для 5–6 целей.
- **Текстовое описание/промпт роли** (`description`/`roleDefinition`/`prompt`) — есть у всех и переносится и rulesync, и Ruler как часть субагент-файла.
- **Tools/permissions allowlist** — есть у всех (Roo `groups`, Claude `tools`/`disallowedTools`, OpenCode `permission`, Kilo `permission`), но **не декларативно маппится** — Ruler и rulesync реализуют это как захардкоженную per-target логику в коде инструмента, не как конфиг пользователя.
- **MCP-серверы** — у rulesync и Ruler уже есть отдельный компилируемый слой, независимый от субагентов.

## Что не переносится ни одним из найденных компиляторов

1. **Политика выбора/роутинга** (когда какой агент/mode вызывается, по какому триггеру) — ни rulesync, ни Ruler не компилируют логику диспетчера, только статическое описание агента.
2. **Fallback/эскалационные цепочки моделей** — ни у одного из 8 харнессов не нашлось документированного поля для этого (Goose Lead/Worker, который был ближайшим кандидатом, удалён из продукта).
3. **API Configuration Profiles / провайдер+ключи+эндпоинт** как переносимая сущность — Ruler прямо пишет «Ruler does not register providers or configure credentials»; Roo Code привязывает профиль к moду через UI «Sticky Models», не через файл.
4. **Делегирование во внешний (не свой) харнесс** — за пределами ACP (Goose исходящий клиент; Qwen Code, предположительно Claude Code через адаптер — входящие) подтверждённых примеров нет ни у одного из 8 харнессов.
5. **Effort/thinking-level как поле схемы** — не подтверждено ни у одного харнесса как документированный ключ файла конфига (у Roo Code есть UI-настройка «Thinking budgets» в API Configuration Profiles, но не в схеме `.roomodes`).

## Не подтверждено / ограничения ресёрча

- Kilo: точное имя tool-call для делегирования подзадач в текущем CLI (`task` по документации; `new_task` — только в устаревшем коде-зеркале, происхождение не проверено); полная схема `kilo.jsonc` не процитирована первоисточником целиком.
- Roo Code: эффективный статус Orchestrator mode на момент архивации отдельно не проверялся по changelog.
- Cline: наличие MCP-инструмента, вызывающего внешний coding-agent — не найдено в открытых разделах docs.cline.bot, но код `cline/cline` на GitHub не проверялся напрямую.
- Aider: не упомянут в README rulesync вообще (не «не переносится», а «отсутствует как таргет»).
- Goose: наследование/переопределение модели в `sub_recipes` подтверждено только косвенно (через наличие блока `settings` в subrecipe-файле), страницы block.github.io отдавали 404, использовалось зеркало goose-docs.ai.
- Crush: гипотеза о раздельных моделях для «Coder»/«Task» агента (из исходного брифа) **не подтвердилась** в README — либо описана на непроверенном docs-сайте, либо неточна.
- Qwen Code: точный путь файла настроек и наличие per-subagent модели — не подтверждены первоисточником репозитория, только README Ruler.
- Continue: гипотеза «роль→модель — чисто детерминированный роутинг без участия человека» не подтвердилась — пользователь переключает активную модель роли через UI.
- rulesync: полный список субагент-таргетов (десятки файлов в `src/features/subagents`) проверен не по каждому; точный source-формат MCP-файла не вскрыт.
- Ruler: README/код по оставшимся native-subagent-таргетам (кроме Claude Code/Cursor/Codex CLI/GitHub Copilot/OpenCode/CodeBuddy) не процитированы детально.
- Существование третьего компилятора, переносящего `model` между харнессами (кроме rulesync/Ruler) — целенаправленно не искалось за пределами этих двух в данном раунде.
