---
updated: 2026-11-24
status: active
next: "Прочитать код harness-dispatch (router.ts, route-policy.ts) и сравнить с планом route_task над Paseo по 4 сценариям; решить: форк/обёртка harness-dispatch vs своё ядро."
---

# Агентно-независимый роутинг сабагентов

[[DOTFILES]]

## Purpose

Ресёрч индустрии: инструменты, протоколы и приёмы роутинга задач между разными агентскими харнессами (CC/Codex/OpenCode/Pi) вне рамок одной системы; база для своего роутера поверх Paseo.

## Вывод

Межхарнессная **оркестрация** есть (Paseo, CAO, Agent Orchestrator, Docker Agent, acpx, Claudexor, HarnessRouter CE). **Поправка раунда 2:** автоматический селектор харнесса + модели + safety-профиля по task hints и constraints существует — `harness-dispatch` (0★, MIT, npm 0.12.0 ✓; скоринг `cliCapability × capabilityScore(taskType) × quota × weight` + route policy, `router.ts:614` ✓). Не найдено: системы, которая сама извлекает constraints из текста задачи, честно сохраняет их между харнессами и доказывает выигрыш на своих задачах. Прочие частичные решения: `harnessrouter` (0★), `agent-hub` (1★), `profile-routing` для Paseo (7★); CAO cross-harness auto-match «routes nothing yet» ✓.

Консенсус Codex и OC (Sonnet частично): Paseo оставить executor-ом; написать тонкое policy-ядро `TaskSpec + Candidates + Policy → Decision` с hard-фильтрами до ранжирования, декларативными правилами сначала, классификатором потом, decision log и режимами off/shadow/on (идея CAO). Вход — MCP `route_task` → run ID. Выбор делать **до** `agents.create()`: hooks Paseo не видят текст задачи, `agent.turn.before` не блокирующий, лимит 30 с.

## Сводная таблица

Метка ✓ — я лично перепроверил через GitHub API / файл / HTTP 200 (2026-11-23). Остальное — заявления отчётов. Источник: S = Sonnet, C = Codex Astra, O = OC Hephaestus Sol.

| Проект | Слой | Что роутит / как выбирает | Зрелость | Для Paseo-роутера | Кто нашёл |
|---|---|---|---|---|---|
| **Paseo** | харнессы | profiles + notes, выбирает агент-оркестратор; SDK discovery/run; hooks | 24.8k★, v0.17.3, Apache-2.0 | **executor и UI дебага** | C O |
| **paseo-plugins/profile-routing** | харнессы | `pickFromScript(script, effort, cwd)` → agent config; текст задачи не передаётся ✓ | 7★ ✓, MIT | донор relay/handoff-оболочки | C |
| **harnessrouter** | харнессы | bounded task → route profile; local priority без чтения задачи, optional decision model из eligible | 0★ ✓, MIT, npm не опубликован | **референс task/result-контракта** | O |
| **agent-hub** | харнессы | task-type chain + capability filter + preflight; weighted quality/cost/latency при `adaptive:true` (по умолчанию false ✓) | 1★ ✓, MIT | **референс policy** | O |
| **CLI Agent Orchestrator (awslabs)** | харнессы | профили с capabilities, decisions off/shadow/on, confidence, fallback reasons; cross-provider auto «routes nothing yet» ✓ | 1.6k★ ✓, v2.5.5, Apache-2.0 | **донор семантики решений и аудита** | C |
| **Claudexor** | харнессы | control plane над CC/Codex/Cursor/OpenCode, ротация квот подписок, cross-model review ✓ (описание) | 527★ ✓, MIT | изучить: ротация квот + мультиревью | S |
| **Agent Orchestrator (OrchestratorInc, ex-Composio)** | харнессы | декомпозиция → workers/worktrees → CI/review-цикл | 15k★ ✓, Apache-2.0 | lifecycle «задача→CI→ревью»; целиком дублирует Paseo | C O |
| **Docker Agent (external harnesses)** | харнессы | YAML `harness.type`, `transfer_task`; явные execution_capabilities | 4.7k★ ✓, Apache-2.0 | идея declared vs observed capabilities | O |
| **Omnigent (Databricks)** | харнессы | мета-харнесс, агент описан YAML, единый API (docs 200 ✓) | alpha, Apache-2.0 (заявлено) | референс архитектуры | S |
| **Meridian CLI** | харнессы | именованные специалисты (harness+model), MCP, результаты на диске | 30★ ✓, Apache-2.0 | компактный task/result API | C |
| Multiharness-Core, omp-multi-harness, ACL, multi-cli-orchestrator, agent-router | харнессы | planner→implementer, DAG+intent mapping, auto-селектор в roadmap | 0–3★ ✓ | идеи, не зависимости | C O |
| Vibe Kanban, Claude Squad, Paradev, OpenHands Canvas | харнессы (ручной выбор) | пользователь выбирает агента на задачу; worktrees | VK → community maintenance; CS 8.9k★ ✓ AGPL | UX/изоляция; policy нет | S C O |
| **ACP** + Registry | протокол | client↔agent сессия; выбор делает клиент. v2 Preview 2026-11-20 (страница 200 ✓) | ~4.7k★ | транспорт новых харнессов (у Paseo есть `runAcpProvider`) | S C O |
| **acpx** | протокол | единый CLI/runtime к ACP-агентам, 30 launch profiles, flows | 3.5k★ ✓, MIT, pre-1.0 | резервный адаптер вне Paseo | O |
| **A2A** | протокол | Agent Card = capabilities для discovery; выбор вне протокола | v1.0.1, Apache-2.0 | шаблон capability-дескриптора; для локального MVP лишний | S C O |
| **MCP agent-as-tool** | протокол | host/LLM выбирает тул по описанию | spec 2026-07-28 | вход `route_task`/`get_run`/`cancel_run` | S C O |
| Coder AgentAPI | протокол | HTTP поверх PTY заранее выбранного CLI | **archived ✓** 2026-09-13 | не брать (Sonnet ошибочно рекомендовал) | S C O |
| LiteLLM Router / Auto Router / Agents SDK | модели (+beta харнессы) | fallback/cooldown; классификатор→tier; beta `agent(Harness)`, eval — unreleased (docs 200 ✓) | 63.8k★, MIT | нижний слой API; идеи eval | S C O |
| OpenRouter Auto Code | модели | модель+effort на turn, cache affinity, failure feedback | hosted, анонс 2026-11-06 | идея «сначала effort, потом модель» | S C O |
| RouteLLM, Not Diamond | модели | обучаемый strong/weak; ND legacy API отключают 2026-12-16 | RouteLLM 5.7k★ | методология калибровки | S C O |
| Claude Code Router (CCR) | модели | правила/fallback провайдеров за общим endpoint | 38.3k★, MIT | не выбирает харнесс | S C O |
| AGENTS.md, rulesync, Ruler | конфиги | доставка правил/skills/MCP в нативные форматы | rulesync уже в сетапе | доставка профилей, не runtime | S C O |

## Паттерны (сведено)

1. Hard constraints → потом ранжирование; нет кандидатов = `no_eligible_route`, не тихое ослабление privacy.
2. Классификатор выбирает только из eligible route ID, выход валидируется; приватный prompt ему не отдавать до решения о его размещении.
3. Разные сбои — разные переходы: rate_limit → другой кандидат того же класса; verification_failed → эскалация; transport_lost после записи → reconcile, не второй writer.
4. Агент как MCP-тул: короткий вызов, возврат run ID, долгий lifecycle отдельно.
5. Reviewer из другого семейства моделей — по diff и acceptance, не вместо тестов; судья — слабое звено каскадов (Sonnet ссылается на arXiv 2026, не проверял).
6. Метрика — `cost_per_accepted_task`, не токены; квота подписки ≠ ноль.
7. Смена харнесса = новая сессия + handoff-конверт; память не переносится.

## Gaps

Нет: стандартного capability-дескриптора для coding-харнесса (tools, sandbox, privacy, квоты); сравнимой оценки связки harness+model+profile на своих задачах; fallback с учётом side effects; единого decision trace «почему выбран этот харнесс». Это и есть ниша своего роутера.

## Раунд 2: роутинг внутри харнессов и в конфигах

Первый бриф исключил внутренние роутеры (OMO/OMP/CC) как «уже решённые» — моя ошибка постановки; раунд 2 ([[2026-11-23-agent-agnostic-routing-brief-2]]) их инвентаризировал. Направления разделены: O = OMO/OMP/OpenCode/Pi, C = CC/Codex/Gemini/Copilot/Amp/Cursor/Factory/Kiro + опровержение, S = Kilo/Roo/Cline/Aider/Goose/Crush/Qwen/Continue + компиляторы.

| Харнесс | Единица роутинга | Кто решает | Модель / fallback | Наружу в другой харнесс | rulesync / Ruler |
|---|---|---|---|---|---|
| **OMO 5.1.13** | agent или **category** (`.omo/omo.jsonc`: 11 agents, 9 categories) | LLM-оркестратор по description; category→модель кодом | упорядоченный `models[]` = кандидаты fallback; runtime по `model_fallback`/`runtime_fallback`; локально только `ultrabrain` имеет 2 модели | нет: `delegate_task(category \| subagent_type)` ✓ → child OpenCode session | rulesync — OpenCode agents, но не categories |
| **OMP** | model role (`modelRoles`), agent, task | LLM по description; resolution детерминирован | `@role`, CSV = первая доступная; `retry.fallbackChains` отдельно; **prewalk** — смена модели на первой записи, `agentPrewalkAuto` — judge по тексту задачи ✓; `perCallModel` | нет; agents из .claude/.codex намеренно не импортирует | rulesync OMP adapter есть |
| OpenCode V1/V2 | agent (`mode: primary/subagent/all`) | пользователь / LLM по description | `provider/model#variant`; generic fallback-цепи нет | нет (только MCP-мост) | rulesync `opencode`=V2, `opencodev1`; Ruler experimental |
| Pi (example extension) | agent; single/parallel/chain | parent LLM явно | `model ?? parent`; fallback нет | запускает только `pi` | нет |
| **Claude Code** | agent (`.claude/agents/*.md`), `opusplan` по фазе | LLM по description / явно | `model`, `effort`; `fallbackModel` цепь; `CLAUDE_CODE_SUBAGENT_MODEL` | MCP/shell-адаптер | rulesync + Ruler |
| Codex CLI | profile (`~/.codex/<name>.config.toml`, с 0.134) + custom agent `.codex/agents/*.toml` | вызывающий / по запросу | `model`, `model_reasoning_effort`; sandbox наследуется от родителя | MCP/shell | rulesync `codexcli`; Ruler (алиасы Claude дропает) |
| **Gemini CLI** | model alias/tier | **встроенный LLM-классификатор** (`classifierStrategy.ts`) + availability | `modelConfigs.modelChains` | нет | router-схема не генерируется |
| Copilot CLI | custom agent `.github/agents/*.agent.md` | LLM / `--agent` | `models[]` + `modelPolicy: required`, `reasoningEffort` | MCP/shell | rulesync `copilotcli` |
| Amp | main model; плагины `createAgent` (TS) | пользователь / LLM | built-ins наследуют модель с 2026-10-23 | плагин | без subagents |
| Cursor / Factory / Kiro | subagent / droid / agent (md+frontmatter) | LLM по description | `model` (+`reasoningEffort` у Factory) | MCP/shell | rulesync да; Ruler — Cursor |
| Kilo (ex-Kilo Code, форк OpenCode) | agent; Orchestrator deprecated | пользователь / LLM | `model` per agent | нет | rulesync `kilocode` без model |
| Roo Code | mode | Orchestrator `new_task` | Sticky Models (UI) | нет | **archived 2026-05-15 ✓** |
| Aider | роли main/editor/weak | конфиг; weak — сам Aider | 3 модели | нет | Ruler rules only |
| **Goose** | subagent / subrecipe | главный агент | recipe `settings.goose_model` > env; lead/worker **удалён** | **да: ACP-клиент** (`GOOSE_PROVIDER=claude-acp`/`codex-acp`) | rulesync да |
| Continue | роль модели (chat/edit/apply…) | конфиг + UI | — | нет | rulesync deprecated |

**Компиляторы.** rulesync: общая схема сабагента = `targets, name, description` ✓ (`rulesync-subagent.ts:23`), `model` только в секции харнесса — общего поля нет, маппинга «sonnet → модель Codex» нет. Ruler (`--subagents`, experimental): общий `model` с адаптацией под target, но `readonly` компилируется семантически неверно (Codex sandbox не изолирует; Copilot `disable-model-invocation` ≠ запрет записи). **Политику выбора, fallback-цепочки и effort не компилирует никто.**

**Общий знаменатель** (C+O+S сошлись): `id`, `description`, `instructions`, `modelRef` per backend (+inherit), `effort` (опц.), `scope`, `toolIntent` (намерение, не native-токены: `tools: []` в OMP = нет built-ins, в Pi = defaults). Не переносится: categories/roles/prewalk, fallback, permissions, opusplan, Gemini classifier.

**Архитектурный вывод раунда 2:** три сущности — route definition (компилируется rulesync, как уже сделано для `artificer`), selection policy (внешний слой над Paseo), execution/failure policy (availability ≠ runtime fallback ≠ quality escalation — хранить раздельно). Пример разрыва definition/selection уже в сетапе: `.rulesync-global/.rulesync/rules/50-codex-subagents-routing.md` — правило-промпт «зови artificer».

**Опровержение (C):** 12 запросов (GitHub/HN/Reddit/npm/PyPI/GitHub REST/npm REST) → `harness-dispatch` (контрпример), HarnessRouter CE (4.4k★ ✓, Apache-2.0, протокол UHP — execution layer, автоселектор не подтверждён), harness-engineering (23★, не разобран), Standard Harness (методология), harnessgrid (404).

## Качество отчётов

- **Codex Astra** — первоисточники, код `profile-routing`, метрики через GitHub API. Самый точный. Все проверенные мной утверждения подтвердились.
- **OC Hephaestus Sol** — самый широкий (harnessrouter, agent-hub, Docker Agent, acpx, ACP v2), разбор hooks Paseo. Проверенные утверждения подтвердились.
- **Sonnet** — только WebSearch, без чтения источников, 3 минуты. Ошибся с AgentAPI (archived, а назван «прямо применимым»). Уникальное ценное: Claudexor, Omnigent.
- Раунд 2: все трое работали по первоисточникам; Sonnet (с прямым требованием открывать страницы) — 4 сабагента, проверенное подтвердилось. Codex — ключевая находка harness-dispatch. OC — разбор OMO/OMP по SHA + локальный конфиг.

## Files

- [[2026-11-23-agent-agnostic-routing-brief]] — бриф, отданный трём исследователям.
- [[2026-11-23-agent-agnostic-routing-report-codex-astra]] — отчёт Codex Astra: 21 решение, разбор profile-routing и CAO, проектный контракт TaskSpec/Decision.
- [[2026-11-23-agent-agnostic-routing-report-oc-hephaestus-sol]] — отчёт OpenCode Hephaestus (gpt-6.1-sol): 4 слоя, hooks Paseo, политика сбоев, схема компонентов.
- [[2026-11-23-agent-agnostic-routing-report-sonnet]] — отчёт Sonnet: обзор по WebSearch, много «не подтверждено».
- [[2026-11-23-agent-agnostic-routing-brief-2]] — бриф раунда 2: роутинг внутри харнессов и в конфигах.
- [[2026-11-23-agent-agnostic-routing-report2-oc-hephaestus-sol]] — OMO/OMP/OpenCode/Pi по SHA, сверка с локальным `.omo/omo.jsonc` и rulesync, контрпример `tools: []`.
- [[2026-11-23-agent-agnostic-routing-report2-codex-astra]] — CC/Codex/Gemini/Copilot/Amp/Cursor/Factory/Kiro, ошибки Ruler с `readonly`, журнал опровержения и разбор harness-dispatch.
- [[2026-11-23-agent-agnostic-routing-report2-sonnet]] — Kilo/Roo/Cline/Aider/Goose/Crush/Qwen/Continue, исходники rulesync/Ruler по полю `model`.

## Load policy

Для «что есть в индустрии / с чего начать роутер» хватает этой заметки. Отчёты открывать за ссылками и деталями контрактов. Метрики на 2026-11-23.

## Related

- [[2026-10-19-omo-vs-omp-research]] — роутинг внутри OMO/OMP; этот контекст — следующий уровень, над харнессами.
- [[2026-09-29-claude-code-subagent-models]] — выбор моделей сабагентов внутри Claude Code; частный случай той же задачи.
