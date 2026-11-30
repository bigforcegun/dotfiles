# Агентно-независимый роутинг coding-agent-харнессов

**Итоговый исследовательский отчёт.**

**Срез и дата чтения источников: 2026-11-23.** Язык: русский. Предмет: выбор *харнесса + модели + профиля/режима + места исполнения* для задачи, а не только выбор LLM endpoint. Проверены публичные документы и репозитории; найденные инструменты не устанавливались и не запускались. Совместимость и качество выполнения задач экспериментально не проверялись.

## Резюме

**Межхарнессная оркестрация уже существует; универсальный, доказанно зрелый совместный оптимизатор «задача → харнесс + модель + режим + tools + privacy» в изученных источниках не подтверждён.** Нельзя утверждать, что «в индустрии этого нет»: `harnessrouter` прямо позиционируется над харнессами, а `agent-hub` документирует task-type chains, capability filtering и опциональное адаптивное ранжирование. Это небольшие проекты, чьи гарантии здесь проверялись по документам, не по реальному выполнению. [H1], [H2]

Три наиболее важные находки:

1. **Для первой реализации достаточно Paseo как execution/control plane плюс отдельной routing policy.** SDK, discovery, profiles, MCP и lifecycle уже закрывают запуск и наблюдение разных агентов. Не требуется сначала построить собственный AgentAPI. [P1], [P3], [P4], [P5]
2. **ACP/acpx и Docker Agent показывают реальные способы работать с внешними харнессами.** Но ACP стандартизует сессию, Docker Agent делегирует внешнему CLI, а не переносит в него все собственные ограничения. ACP v2 на 2026-11-23 только Preview; выдавать его возможности за универсально доступную стабильную основу нельзя. [I1], [I2], [H3]
3. **Модельные роутеры и межхарнессные execution SDK начали сближаться, но слои всё ещё различны.** У LiteLLM есть beta API `agent()` для разных харнессов; Auto Router выбирает модель, не сам харнесс. OpenRouter Auto Code выбирает модель и reasoning effort *внутри* coding workflow, не Claude Code против Codex. [M1], [M2], [M3]

**Рекомендация:** заимствовать у `harnessrouter` bounded task/result contract, у `agent-hub` constraint-first policy и измеримые routing proposals, исполнение оставить Paseo. Прежде чем доверять автоматической оптимизации, собрать собственную матрицу задач и результатов для конкретных установленных версий. Это аналитический вывод отчёта, а не сравнительный benchmark.

### Четыре слоя, которые нельзя объединять словом «роутинг»

- **L1. Model gateway/router:** messages → model/provider/effort → completion. Примеры: LiteLLM Auto Router, OpenRouter, RouteLLM, Not Diamond, CCR. [M1], [M3], [M4], [M5], [M6]
- **L2. Harness/task orchestration:** task/workspace → coding runtime/profile → run/result/artifacts. Примеры: Paseo, harnessrouter, agent-hub, Docker Agent external harnesses. Семантический selector есть не у всех. [P1], [H1], [H2], [H3]
- **L3. Interoperability/control:** ACP, A2A, MCP, AgentAPI. Делают исполнителя доступным, но не определяют оптимального исполнителя задачи. [I1], [I2], [I3], [I4], [I5]
- **L4. Instructions/configuration:** AGENTS.md, rulesync, Ruler. Переносят текст и поддерживаемые настройки, но не живую сессию, способность выполнить задачу или доказанную эквивалентность permissions. [C1], [C2], [C3]

## Главная сравнительная таблица

Все факты в строке относятся к приведённым первичным источникам. «Н/п» означает **не подтверждено в этой проверке**, а не «отсутствует». Stars и релизы указаны только там, где они были прочитаны; округление GitHub сохранено. Дата чтения всех метрик: **2026-11-23**. «Заявлено» означает самоописание проекта без нашего runtime-аудита. Колонка применимости содержит авторскую оценку.

| Название | Слой | Что роутит (модели/харнессы/задачи) | Как выбирает | Поддерживаемые агенты | Интерфейс (CLI/lib/протокол/daemon) | Зрелость (stars, последний релиз, лицензия) | Применимость к Paseo-роутеру | Ссылка |
|---|---|---|---|---|---|---|---|---|
| **Paseo** | L2, control plane | Харнессы, сессии, workspaces; модель/режим как launch settings | Пользователь или orchestrator по `profiles.notes`; discovery; Hub triggers по событию | Claude Code, Codex, OpenCode, Pi, OMP и ACP-провайдеры | Daemon, apps, CLI, TS SDK, MCP, plugins | 24 776 stars; `v0.17.3`, 2026-11-22; Apache-2.0 с third-party оговоркой | **Основная база исполнения и дебага**; policy дописывать сверху | [P1], [P2], [P8], [P9], [P13] |
| **harnessrouter** | L2, непосредственный selector | Bounded task → harness/route profile; текст или patch | Local priority **без чтения task text**; optional decision model выбирает eligible route; модель закреплена в профиле | Codex, Claude Code, OpenCode, Pi | CLI, MCP; isolated Git snapshot; persisted runs | 0 stars по прочитанной странице; npm publish ещё не состоялся по README; последний релиз н/п; MIT | **Самый близкий минимальный референс** контракта, не зрелая готовая замена Paseo | [H1] |
| **agent-hub** | L2, selector + execution | Task type → agent/model chain; workflow tasks | Статическая chain + preflight/breaker; hard capabilities; weighted quality/cost/latency при `adaptive:true`, **по умолчанию false** | Antigravity agy, OpenCode, Copilot CLI, Codex, cloud Jules; Claude tier может исполнять caller | MCP, local dashboard, job/workflow storage | 1 star; README version 2.1.0 не равна подтверждённому release; релиз н/п; MIT | **Лучший policy-референс**, но большой execution layer дублирует Paseo; малое внешнее подтверждение | [H2] |
| **Docker Agent, external harnesses** | L2 | Подзадачи внешним coding CLI | YAML `harness.type`, descriptions; root agent вызывает `transfer_task` или background dispatch | Claude Code, Codex, OpenCode, Pi, Command Code | Docker CLI plugin, YAML, HTTP/SSE, multi-agent runtime | Около 4.7k stars; последний релиз н/п; Apache-2.0 | Содержательный альтернативный runtime; полезны capability boundaries, но второй control plane поверх Paseo избыточен | [H3] |
| **OpenClaw ACP agents** | L2 + L3 | Внешние harness sessions и conversation bindings | Explicit harness ID/runtime; natural-language dispatch; не доказан joint cost/quality optimizer | Claude Code, Gemini CLI, OpenCode, Cursor, Copilot, Droid и другие acpx targets; Codex ACP отдельно от native Codex path | Gateway, tools, ACP backend/acpx plugin | Stars, последний релиз и лицензия в этой проверке н/п | Пример session ownership, binding, completion delivery; не нужно вводить второй gateway для локальной версии | [H4] |
| **Multiharness Core / harness-bridge** | L2 + MCP | План → implementer, затем review planner-ом | Planner/implementer выбираются при setup; optional Jev/Laya решает answer/plan/direct implement, **не best harness** | Claude Code, Codex, OpenCode, Command Code; Muse Code только implementer без resume | Go CLI, MCP, background jobs, session ID, Git evidence | 1 star; `v1.0.5`, 2026-11-16; лицензия н/п | Хороший шаблон «агент как tool» и независимого diff evidence; не принимать planner instructions за enforcing gate | [H5] |
| **omp-multi-harness** | L2, OMP extension | Delegation в Claude/Codex; auto selector пока roadmap | `ask_claude`/`ask_codex` доступны; rules/model auto в Phase 5 со статусом todo | OMP supervisor; Claude Code и Codex workers | OMP extension, tools, slash commands | 0 stars; API latest release вернул 404; лицензия н/п; PROGRESS: Phases 0–3 завершены | Идеи config/availability полезны; **не готовая автоматическая маршрутизация** | [H6] |
| **Composio Agent Orchestrator** | L2, fleet/PR workflow | Задачи → workers/worktrees/PR/CI feedback | Orchestrator декомпозирует; agent/model назначаются; универсальный capability selector н/п | README заявляет Claude Code, Codex и широкий набор дополнительных агентов | CLI, orchestrator, worktrees, dashboard/status | Stars, последний релиз, лицензия н/п | Заимствовать реакции на CI/review и lifecycle; не приравнивать orchestration к оптимальному выбору харнесса | [H7] |
| **Orch / Orchestragent** | L2, execution engine | Planner/test designer/builders/merge gates | Роли и настройки CLI/API; frozen tests ограничивают merge; learned harness selector н/п | Claude Code, Codex, Cursor; MCP clients шире worker matrix | CLI, MCP, watch/audit/trace | Stars, последний релиз, лицензия н/п | Идея независимой проверки и frozen acceptance; как зависимость слишком сильно владеет workflow | [H8] |
| **Paradev, ранее Superset** | L2, workspace platform | Параллельные agent workspaces; event/schedule launches | Пользователь, CLI или orchestrator выбирает agent; task-quality selector н/п | Claude Code, Codex, OpenCode, Pi и другие CLI; глубина интеграции различна | Desktop, CLI `superset`, SDK, MCP, remote/cloud | Stars н/п; просмотренный release `desktop-v2.0.11`, 2026-11-20; MIT; часть функций платная | Ориентир UX и workspace lifecycle, не компонент автоматической policy | [H9] |
| **OpenHands Agent Canvas** | L2, profile/session selection | Разговор → встроенный agent или ACP profile | Активный профиль/явный выбор при создании разговора | OpenHands, Claude Code, Codex, Gemini CLI, custom ACP | Canvas UI, agent profiles, ACP | Stars, последний релиз, лицензия н/п | Пример границы profile/adaptor; нет подтверждения task-aware selector | [H10] |
| **Claude Squad** | L2, session manager | Параллельные CLI sessions/worktrees, не автоматический task router | Пользователь задаёт agent/program/profile | Claude Code, Codex, Gemini, Aider и другие | TUI, tmux, Git worktrees | Stars/последний релиз н/п; AGPL-3.0 по README; не путать commit date с release | Контрастный пример: простота запуска ещё не policy; поверх Paseo почти всё дублирует | [H11] |
| **LiteLLM Auto Router / Gateway** | L1 | Messages → model/tier/provider | Keyword/heuristic/LLM/custom classifier; tier mapping; model pools; отдельные retry/fallback | Харнессы не выбирает; клиенты используют API | Python SDK, HTTP gateway | MIT для OSS core по docs; enterprise функции отдельно; stars/последний релиз н/п | Опциональный gateway и источник policy-паттернов, **не** готовый harness selector | [M1] |
| **LiteLLM Agents SDK** | L2 execution + L1 model traffic | Task в **явно указанный** harness; usage/files/events | Caller передаёт `Harness`; модель отдельно, возможен gateway | Claude Code, Codex, OpenCode, Pi, Deep Agents, Tool Loop | Python `agent()`/`aagent()`/sessions | API beta; `agent_eval()` отдельно помечен **unreleased preview**; stars/релиз этой функции н/п; core MIT | Сильная альтернатива для Python/headless исполнения и идеи eval; не дублировать с Paseo без нужды | [M2] |
| **OpenRouter Auto Router / Auto Code** | L1 | Модель + reasoning effort на turn, затем provider | Eligibility/privacy/capabilities, decision model, quality/cost/speed/cache; feedback | Coding harness как API-клиент; не выбирает CLI | Hosted API, router metadata | Hosted service; OSS-лицензия backend не установлена; stars/release SaaS неприменимы | Полезен внутри eligible harness, не вместо внешнего router; приватность проверять отдельно | [M3] |
| **RouteLLM** | L1 | Strong/weak model | Learned scoring + threshold; MF, ranking, BERT/LLM варианты | Модели через совместимые API, не харнессы | Python lib, OpenAI-compatible server, eval tooling | Около 5.7k stars; последний релиз н/п; Apache-2.0 | Калибровка price/quality thresholds, но task-level coding eval надо строить отдельно | [M4] |
| **Not Diamond** | L1 | Messages + candidate models → chosen model/session ID | Quality; cost/latency tradeoff; custom router training по response scores | Модельные API; coding router early access, не harness selector | Hosted selection API; SDK-интеграции | Сервис: релиз/лицензия backend н/п; Python/Node SDK repos archived 2025-12-11, это **не** доказательство закрытия сервиса | Идея обучать selection по своим оценкам; не зависеть от непроверенного coding cost claim | [M5] |
| **claude-code-router (CCR)** | L1 | Provider/model/account для входящего inference request | Rules, transforms, retries, ordered model fallbacks | Клиенты Claude Code, Codex, OpenCode, Pi и другие по README | Local gateway, CLI/config | Около 38.3k stars; README ссылается на v3.1.6, точная дата release здесь н/п; MIT | Перенастраивает backend выбранного агента, **не выбирает харнесс** | [M6] |
| **ACP, Agent Client Protocol** | L3 | Session/prompt/control/events, не routing policy | Version/capability negotiation; agent заранее выбран | ACP-native agents и adapters; поддержка зависит от версии/capabilities | JSON-RPC; SDK; registry | v2 Preview опубликован 2026-11-20, не frozen; stars/единая лицензия всех SDK н/п | Базовый протокол расширения worker surface; не брать v2 как обязательный общий минимум | [I1] |
| **acpx** | L3 + workflow primitives | Единая CLI/runtime форма к ACP workers; flows | Explicit agent/launch profile; orchestration/decisions задаёт caller/flow | README: 30 launch profiles, включая Claude, Codex, OpenCode, Pi, Gemini | CLI, NDJSON, `acpx/runtime`, `acpx/flows`, persistent sessions | 3 457 stars; `v0.22.0`, 2026-11-07 по releases; pre-1.0; MIT | Хорошая внешняя ACP-опора; **внутри Paseo сначала использовать его ACP shim**, не вставлять acpx обязательно | [I2] |
| **A2A** | L3 | Независимые remote tasks/messages/artifacts | Agent Card объявляет skills/capabilities/security; policy выбора снаружи | Любые A2A agents; coding CLI нужен wrapper | Network protocol, SDK, streaming/push при capability | Stars, последний релиз, лицензии конкретных SDK н/п | Когда появятся remote executors вне Paseo; для локального v1 необязателен | [I3] |
| **MCP agent-as-tool** | L3 | Tool call → agent job/result; mapping задаёт wrapper | Host/model или внешний scheduler по schema/description | Любой агент за MCP wrapper | Tools protocol; sync/async контракт реализации | Версию MCP надо фиксировать; stars/release/license зависят от SDK, н/п | Удобный `route_task` вход для любого harness; job lifecycle и authorization всё равно проектировать | [I4] |
| **Coder AgentAPI** | L3, legacy CLI adapter | HTTP message/status/events к заранее выбранному CLI | Agent задаётся при старте; policy отсутствует | Claude Code, Codex, OpenCode, Goose, Aider, Gemini, Copilot, Amp, Cursor и др. | HTTP/SSE, terminal emulator/PTY parsing | Около 1.5k stars; archived 2026-09-13; deprecated; последний релиз н/п; MIT | **Не выбирать новой основой**; полезный исторический пример цены terminal scraping | [I5] |
| **AGENTS.md** | L4 | Инструкции в repo context, не tasks/models | Загрузка и scope определяет harness | Агенты, читающие формат; это не матрица полной совместимости | Markdown convention | Stars/релиз/лицензия реализации н/п; формат ≠ runtime | Общие repo constraints; не capability attestation | [C1] |
| **rulesync** | L4 | Native rules/MCP/skills/config там, где target это поддерживает | Import/generate/convert и target feature matrix | Claude Code, Codex CLI, OpenCode, Pi, OMP и др. | CLI, configuration generation | Stars/последний релиз/лицензия н/п | Предпочтительный вспомогательный config layer при уже имеющемся rulesync; не session migration | [C2] |
| **Ruler** | L4 | Общие rules из `.ruler/` и MCP configs | Target-specific generation | Claude Code, Codex, Pi, OpenCode и другие targets | CLI, native files generation | Stars/последний релиз/лицензия н/п | Альтернатива для единого источника инструкций; не нужно добавлять рядом с rulesync без причины | [C3] |

### Дополнительные лиды и ограничения классификации

- `yaao` описывает исполняемые YAML-планы, dependencies, worktrees и явные agent assignments; `Taskplane` описывает dependency-aware batches и durable task files, но в просмотренном источнике не установлена полноценная межхарнессная матрица. Это полезные task-engine идеи, не доказанный joint selector. [Дополнительные первоисточники: yaao](https://github.com/david-franz/yaao), [Taskplane](https://github.com/HenryLach/taskplane).
- `dot-agent-deck` документирует orchestrator/worker роли и dispatch, а одноимённый `agent-deck` другого автора в первую очередь менеджер сессий. Не смешивать их как один проект. [dot-agent-deck](https://github.com/vfarcic/dot-agent-deck/blob/main/docs/orchestration.md), [agent-deck](https://github.com/asheshgoplani/agent-deck).
- `Agent Router` полезен как deterministic phase/capability/evidence policy; сам README ограничивает статус автоматической интеграции. Он не доказывает переключение coding-харнессов на каждую задачу. [Repo и датированный статус](https://github.com/FlorianBruniaux/agent-router), [capability evidence ADR](https://github.com/FlorianBruniaux/agent-router/blob/main/docs/adr/0021-host-capability-evidence.md).
- YC `qm` нельзя уверенно приводить как актуальный cross-harness router по старому обзору: первичные источники описывают Pi runtime, а PR об удалении отдельных Codex/OpenCode harnesses показывает изменение архитектуры. [README](https://github.com/yc-software/qm/blob/main/README.md), [PR #2277](https://github.com/yc-software/qm/pull/2277), [v0.1.16](https://github.com/yc-software/qm/releases/tag/v0.1.16).
- По Vibe Kanban в этой проверке недостаточно прочитанной первичной документации для характеристики именно автоматического harness selector. Это **не подтверждено**, не отрицательный вывод о возможностях продукта. [Официальный репозиторий](https://github.com/BloopAI/vibe-kanban).

## Паттерны роутинга

### 1. Декларативные правила и constraints прежде ранжирования

**Наблюдение:** harnessrouter local mode использует заданные приоритеты; agent-hub начинает с task-type chain и проверок доступности, умеет требовать capabilities; адаптивное ранжирование выключено по умолчанию. [H1], [H2]

**Вывод для Paseo:** сначала исключить кандидатов по data policy, shell/browser/MCP, writable scope, unattended support, модели, бюджету и доступности. Затем применить понятную priority table. Если не осталось кандидатов, вернуть `no_eligible_route`, не превращать отказ privacy policy в «полезный fallback».

Различать `declared` capability из профиля и `observed` из discovery/проверки конкретного runtime. Например, имя профиля «UI» не доказывает доступность browser. У Docker Agent есть особенно полезный образец явных `execution_capabilities`: native и external harness имеют разные budget/approval/compaction возможности; неизвестное значение не принимается за supported. [H3]

### 2. Классификатор не должен владеть допусками

**Наблюдение:** LiteLLM допускает keyword/heuristic/LLM/custom classifiers; harnessrouter optional selector возвращает route из eligible набора; bridge Jev/Laya классифицирует workflow, а не выбирает модель работника. [M1], [H1], [H5]

**Вывод:** LLM можно дать только уже разрешённые route IDs и bounded описание задачи. Выход валидировать; неизвестный route, недостаточная уверенность или недоступный classifier должны вести к явному configured policy либо отказу. Классификатору не поручать решать, допустим ли cloud provider для секретного кода. Также не отправлять ему исходный приватный prompt до решения о допустимом размещении самого classifier.

### 3. Retry, failover и эскалация решают разные проблемы

**Наблюдение:** LiteLLM разделяет pool selection и reliability fallback; Docker Agent не повторяет автоматически failed Codex turn, поскольку он уже мог изменить файлы. [M1], [H3]

**Предлагаемая политика:**

- `rate_limit`/`unavailable`: другой eligible кандидат того же класса, с сохранением privacy/tool constraints.
- `permission_pending`: ждать человека или завершить blocked; не трактовать как слабость модели.
- `verification_failed`: диагностировать причину; дать bounded rework той же сессии либо повысить effort/класс.
- `transport_lost` после записи: сначала reconcile run/session/artifacts; не запускать второй writer вслепую.
- `policy_denied`: не обходить другим provider. Cancel/timeout тоже не доказывают отсутствие побочных эффектов.

OpenRouter Auto Code сначала предпочитает менять effort, сохраняя cache, и только затем модель при failure signals. Это полезная идея эскалации, но не доказательство эффективности такого же порядка для разных харнессов. [M3]

### 4. Агент как MCP-tool: короткий вход, долговременная работа

**Наблюдение:** bridge и harnessrouter имеют start/delegate/route, status/wait/get и cancel-поверхности; Paseo MCP создаёт worker асинхронно и уведомляет caller о завершении. [H1], [H5], [P3]

**Вывод:** portable tool `route_task` должен возвращать task/run ID и выбранный route; исполнение и результат не должны зависеть от жизни одного tool request. Отмена MCP-запроса, остановка foreground turn и уничтожение дерева процессов являются разными действиями. MCP обеспечивает интерфейс инструмента, не автоматически эти гарантии. [I4]

### 5. Capability registry: использовать идеи A2A, но не обещать больше источника

A2A Agent Card описывает identity, skills, интерфейсы и security requirements; ACP initialization согласует protocol/runtime capabilities; profiles Paseo описывают пригодность settings для работы. Ни один из этих документов не является независимым доказательством task-quality. [I1], [I3], [P2]

Предлагаемая запись кандидата: `executor`, `host`, `harness`, `version`, `model`, `profile`, `mode`, `requiredTools`, `dataPolicy`, `observedCapabilities`, `checkedAt`, `availability`, `costKnown`. Это схема будущего проекта, **не существующий стандарт**. Включать также fingerprint rules/skills/MCP: одинаковая модель с разными tools и инструкциями не является одинаковым исполнителем.

### 6. Судья/ревьюер: другой взгляд, отдельная стоимость

Agent-hub описывает deterministic checks и judge/revision loop; bridge предполагает, что planner проверяет сам репозиторий, а не только рассказ implementer; Orch связывает merge с frozen tests. [H2], [H5], [H8]

Для Paseo разумно разделить producer и read-only reviewer, по возможности разных model lineages. Но «другая модель» не гарантирует независимость ошибки. Проверять diff, внешние acceptance checks и результат использования; судье передавать исходное требование и артефакты. Принимать решение по verifier evidence, не по декларации worker «готово». Стоимость судьи и rework входит в полную стоимость маршрута.

### 7. Cost/quality routing: оптимизировать принятую задачу, не токен

RouteLLM показывает threshold calibration; Not Diamond обучает custom routers на responses с оценками; LiteLLM рекомендует representative traffic и учёт classifier cost. [M1], [M4], [M5]

Для межхарнессной задачи предлагается метрика:

```text
effective_cost = worker_cost + classifier_cost + reviewer_cost
               + retry_and_rework_cost + integration_cost
cost_per_accepted_task = sum(effective_cost) / accepted_tasks
```

Это аналитическое определение, не измерение. Сохранять latency, acceptance, human intervention, regression rate и долю unknown cost отдельно. Subscription quota нельзя автоматически переводить в нулевую цену. При отсутствии данных использовать статические правила и обозначать неизвестность; не назначать экспериментальному кандидату «плохой quality score» только потому, что у него нет истории.

### 8. Контекст: handoff envelope вместо иллюзии общей памяти

ACP/A2A унифицируют обмен, но не скрытую память, native skill execution или внутренний transcript разных агентов. AGENTS.md/rulesync/Ruler распространяют инструкции, не рабочую сессию. [I1], [I3], [C1], [C2], [C3]

Предлагаемый envelope: задача и границы, base commit/snapshot, входные файлы и допустимые tools, acceptance criteria, ограничения записи/сети, ссылки на артефакты предыдущей попытки, формат результата. При смене харнесса открывать новую сессию с handoff; resume ID использовать только в том runtime, которому он принадлежит. Для параллельных writers нужны отдельные worktrees/snapshots и явная merge ownership. Worktree разделяет файлы, **не изолирует процесс и секреты хоста**. [H1], [H9], [P10]

## Что уже даёт Paseo

### Управляющий слой уже есть

Paseo документирует запуск агентов разных провайдеров, parent/child-связи, обмен сообщениями, изолированные worktree, CLI, SDK и MCP. Профили объединяют provider, model, mode, thinking и feature settings, а `notes` описывают специализацию для выбирающего агента. Следовательно, *семантический роутинг по описаниям уже возможен*, но документированный механизм выбора здесь представляет собой решение оркестрирующего агента по заметкам, а не продемонстрированный обученный оптимизатор цены и качества. [P1], [P2], [P3]

Важная поправка к возможной реализации: в MCP `create_agent` **нет параметра `profile`**. Нужно прочитать `list_profiles`, выбрать профиль и материализовать provider/model и settings. Если модель не закреплена, её нужно получить через discovery. Для внешних клиентов `create_agent` возвращает управление до завершения; состояние и активность читаются отдельно. [P3]

SDK позволяет обнаружить готовых провайдеров, модели, режимы, thinking и features, создать агента, продолжить его по ID и получить результат через `run()`/`waitForFinish()`. Статусы ожидания различают `idle`, `permission`, `error`, `timeout`; тайм-аут ожидания **не отменяет** агента. JSON output schema документирована, но распарсенный результат всё равно нужно валидировать. Это подходящая граница исполнительного адаптера, а не повод строить ещё один session manager. [P4], [P5]

### Куда встраивать выбор, а куда не надо

- `agent.create.before` меняет сохраняемую конфигурацию, кроме `cwd`; provider и model в этом hook представлены **раздельными** полями. Можно проверять и нормализовать разрешённую комбинацию и сохранять routing metadata. [P6]
- `agent.open.before` меняет только launch-time env, инструкции, tools и MCP. Это **не точка смены харнесса** существующей сессии. Открытие происходит также при resume/import/history, поэтому запускать здесь новую классификацию задачи некорректно. Документированный payload create-hook не содержит отдельного исходного task prompt; полноценный выбор лучше сделать до `agents.create()` в собственном `route_task`/SDK-входе. Последнее предложение является архитектурным выводом из контрактов hooks, а не заявленной функцией Paseo. [P6]
- `agent.turn.before` является уведомлением, не ожидающим завершения обработчика. `agent.turn.after` сообщает outcome, но не передаёт историю; старое `timeline` всегда пусто. Hooks доставляются live/best effort, без replay/persistence/automatic retry. На них нельзя опереть надёжный workflow ledger без собственного восстановления. [P6]
- В SDK после reconnect пропущенная история автоматически не проигрывается: нужны cursor/epoch и явное чтение. Завершение turn следует определять по терминальным событиям, а не по наблюдению `idle` в directory update. [P7]

### Расширять адаптеры, а не копировать их

Для новых ACP-харнессов Paseo уже предлагает `runAcpProvider()`, владеющий процессом, сессией, permissions и преобразованием timeline. Для нативного SDK/JSON-RPC есть direct provider plugin. Это снимает необходимость оборачивать каждый CLI в собственный tmux/PTY-парсер. При этом capability и feature support должны проверяться у конкретного провайдера. [P8]

OMP тоже уже документирован как встроенный, выключенный по умолчанию провайдер с импортом сессий и показом нативных сабагентов. Поэтому для первой версии роутера не требуется отдельный OMP subprocess adapter поверх Paseo. [P9]

### Приватность и permissions: сходные названия не означают одинаковые гарантии

Provider options принадлежат конкретному харнессу; `modeId` и options различаются, а при конфликте options имеют приоритет. Документы прямо предупреждают: это не граница изоляции хоста; для недоверенной работы нужен контейнер или отдельная машина. Ограничение каталога Paseo MCP тоже не является security boundary при доступном shell. [P3], [P10]

Практический вывод: ограничение «данные остаются локально» должно отсеивать не только хост запуска, но и внешний LLM endpoint, классификатор, судью, MCP-сервисы и телеметрию. Локальный daemon и шифрованный relay не доказывают локальность inference. У Paseo транспорт клиента и аутентификация provider CLI описаны как разные механизмы. [P11] Это требование к проектируемому роутеру, а не обнаруженная готовая privacy policy engine.

Отдельно: Paseo Hub уже сопоставляет внешние события с декларативными triggers, daemon, cwd и agent configuration, ведёт activity и умеет продолжать сессию по обсуждению. Это **event routing**, а не доказательство автоматического выбора оптимального харнесса по сложности кода. Если первая задача приходит из Slack/GitHub/Linear, Hub можно оставить входным слоем. [P12]

## Пробелы и неподтверждённые утверждения

### Подтверждённые границы найденных решений

1. **Единый launch API не равен единой policy.** Paseo, acpx и LiteLLM Agents API позволяют выбрать executor; автоматическая оптимизация полного tuple не следует из наличия общего метода. [P4], [I2], [M2]
2. **Протокольная совместимость не равна feature parity.** ACP v2 Preview существенно меняет lifecycle и replay; ACP v1 остаётся нужен. Paseo отдельно предупреждает, что его ACP adapter не отправляет system instructions провайдерам, несмотря на наличие client-provided system prompts в развивающемся ACP. Поэтому переносимость инструкций надо проверять на конкретной связке client/adapter/agent, а не по последней версии спецификации. [I1], [P6]
3. **Контроли не наследуются через границу харнесса автоматически.** В Docker Agent external harness toolsets игнорируются, native budget enforcement не покрывает внешний CLI, reported tool events не проходят native pre-tool approval pipeline. Документированный Claude Code harness запускается с bypass permissions; worktree не sandbox, а `--sandbox` без provisioned CLI/login проблему не решает. [H3]
4. **Стадии зрелости легко перепутать.** AgentAPI archived; ACP v2 Preview; LiteLLM `agent()` beta, `agent_eval()` ещё unreleased; omp-multi-harness auto-routing в todo. Публичная страница умеет описывать будущее с той же типографикой, что настоящее. В отчёте эти статусы намеренно разделены. [I5], [I1], [M2], [H6]
5. **Термин ACP неоднозначен.** Agent Client Protocol не следует путать с прежним IBM/BeeAI Agent Communication Protocol, для которого официальная страница сравнения отмечает объединение с A2A. [I1]

### Gap, который имеет смысл закрывать своим проектом

По просмотренной выборке **не подтверждена широко принятая готовая система**, одновременно предоставляющая:

- автоматический выбор harness/model/mode/host по проверяемым capability и privacy constraints;
- сопоставимую оценку принятых coding tasks, а не только отдельных ответов LLM;
- корректный fallback с учётом уже сделанных файловых и внешних side effects;
- portable handoff, при котором честно видно, какие skills/tools/memory потеряны;
- versioned объяснимую policy и воспроизводимый audit trail решения;
- единый способ применить всё это к existing human-configured Paseo profiles без второй fleet-платформы.

Это **вывод о пределах найденных первоисточников**, не доказательство отсутствия любого такого продукта в мире. Ближайшие partial solutions: harnessrouter и agent-hub. У них есть релевантные контракты и policy, но прочитанные страницы не доказывают зрелость, универсальность privacy enforcement и измеримое преимущество на задачах пользователя. [H1], [H2]

Не подтверждены в этом исследовании: runtime-совместимость конкретных версий Paseo/OMO/OMP; экономия денег от любого предложенного маршрута; качество неизвестных моделей; актуальность всех feature claims в последнем binary release; точная дата переименования Superset. Отсутствующие stars/release/license не восполнялись по памяти.

## Топ-3 рекомендации для Paseo

### 1. Основной путь: тонкая routing policy над Paseo SDK

**Что взять как основу:** existing Paseo discovery, profiles, create/run/timeline/workspace APIs. **Что написать:** один harness-neutral routing contract, constraint filter, простую декларативную таблицу выбора и run ledger. Экспортировать его как MCP `route_task` для вызывающего агента любого харнесса и, при необходимости, CLI. Policy держать отдельно от Paseo adapter. Это предлагаемый дизайн. [P2], [P3], [P4], [P5]

**Почему первое место:** максимальное переиспользование существующего daemon/UI без собственного process manager. `agent.create.before` использовать как последнюю проверку policy/нормализацию и для metadata; семантический selection делать там, где известен task. [P6]

**Заимствовать, не подключать целиком:** task/run/result границу harnessrouter; task-type chains и capability evidence agent-hub. В частности, не переносить фиксированные модели и специализации из чужой delegation map как универсальный факт. [H1], [H2]

**Проверяемый критерий будущего прототипа:** один и тот же bounded task из Claude Code, Codex и OpenCode получает одинаковый policy decision при одинаковых inputs, видимый в Paseo; запрещённый privacy route не запускается; run переживает разрыв клиента без второго writer. Это целевые проверки, **не выполненный здесь эксперимент**.

### 2. Worker interoperability: нативные провайдеры Paseo + его ACP shim; acpx как резервный независимый адаптер

**Что взять:** доступные native providers для глубокой интеграции; `runAcpProvider()` для нового ACP runtime. **Что взять как идею/внешнюю опору:** acpx session/flows/NDJSON contract, если execution нужно вынести за Paseo. [P8], [I2]

**Почему второе место:** ACP снижает количество разных transport adapters, но не должен затереть capabilities. Version negotiation и v1 compatibility важнее гонки за v2 Preview. Не вставлять acpx между Paseo и уже поддерживаемым agent только ради слова «универсальный». A2A добавлять при появлении самостоятельных remote agents, которым нужен task/artifact protocol, не заранее. [I1], [I3]

**Не выбирать:** archived AgentAPI как новую основу; OpenClaw или Docker Agent как обязательный второй control plane поверх Paseo. У них есть полезные паттерны, но они сами управляют lifecycle и добавляют ещё одну границу permissions/ownership. [I5], [H3], [H4]

**Проверяемый критерий:** отдельная таблица фактической поддержки model/mode/tools/approvals/resume/cancel/structured result для каждой версии adapter-а, неизвестные capability не считаются доступными.

### 3. Data-driven routing вводить после task eval и безопасного каскада

**Что взять:** прозрачные priority rules сейчас; позднее LLM classifier среди eligible profiles и versioned routing proposals по своим данным. Идеи RouteLLM, Not Diamond и LiteLLM применимы к policy/evaluation, OpenRouter Auto Code к effort/cache/failure feedback. Но их модельные benchmark claims не переносятся автоматически на выбор харнесса. [M1], [M3], [M4], [M5]

**Почему третье место:** цена классификатора и переобучение на случайных успешных задачах легко съедают предполагаемую экономию. Agent-hub явно различает статический порядок и opt-in adaptive ranking; LiteLLM eval preview полезен как дизайн независимых trials и checks, **не как обещание доступной выпущенной библиотеки**. [H2], [M2]

**Минимальная программа измерения:** одинаковые исходные snapshots; representative задачи research/fix/feature/review; независимые acceptance checks; cost/time/intervention/unknown-cost; разделение train/calibration и holdout; сравнение с лучшим fixed-profile baseline; routing decisions сначала shadow-only. Количество задач не задаётся без оценки бюджета и вариативности. Это рекомендации для следующего этапа, не выполненный benchmark.

**Критерий перехода к adaptive:** улучшение acceptance-adjusted cost/latency на held-out задачах без нарушения constraints, а не рост доли дешёвых workers. Иначе система безупречно оптимизирует не тот показатель.

### Предлагаемая минимальная граница компонентов

```text
MCP / CLI / Paseo plugin tool
         → bounded TaskRequest
         → hard-constraint eligibility
         → rules; позже optional classifier/ranker
         → RouteDecision + policy version + reasons
         → PaseoExecutor: workspace + agents.create/run
         → events/history reconciliation + durable RunRecord
         → independent verification / optional reviewer
         → TaskResult: evidence, artifacts, outcome, measured cost
```

Смысл агентно-независимости здесь: **policy не зависит от вызывающего харнесса**, а executor является заменяемым адаптером. Первая платформа Paseo может оставаться единственным executor. Не требуется одновременно строить собственный daemon, стандарт профилей и глобальную биржу агентов.

## Источники и методика

Все источники ниже прочитаны 2026-11-23. Страницы `main` и deployed docs отражают наблюдавшееся состояние, не гарантируют присутствия каждой функции в конкретном опубликованном binary release. Метрики stars измеряют внимание, не корректность, безопасность или production readiness.

### Paseo: первичные документы

- [P1] [Orchestration](https://paseo.sh/docs/orchestration.md).
- [P2] [Agent profiles](https://paseo.sh/docs/agent-profiles.md).
- [P3] [MCP reference](https://paseo.sh/docs/mcp.md).
- [P4] [Agents with the SDK](https://paseo.sh/docs/sdk/agents.md).
- [P5] [Providers with the SDK](https://paseo.sh/docs/sdk/providers.md).
- [P6] [Plugin hooks](https://paseo.sh/docs/plugins/hooks.md).
- [P7] [SDK events](https://paseo.sh/docs/sdk/events.md).
- [P8] [Build a provider plugin](https://paseo.sh/docs/plugins/providers.md).
- [P9] [Oh My Pi provider](https://paseo.sh/docs/supported-providers/omp.md).
- [P10] [Provider options](https://paseo.sh/docs/sdk/provider-options.md).
- [P11] [Security](https://paseo.sh/docs/security.md).
- [P12] [How Hub works](https://paseo.sh/docs/hub/concepts.md).
- [P13] [Repository API: stars](https://api.github.com/repos/getpaseo/paseo), [latest release API](https://api.github.com/repos/getpaseo/paseo/releases/latest), [LICENSE](https://raw.githubusercontent.com/getpaseo/paseo/main/LICENSE). Прочитано: 24 776 stars; latest stable `v0.17.3`, опубликован 2026-11-22; лицензия основного кода Apache-2.0, отдельно оговорены third-party components. В API license определяется как `NOASSERTION`, поэтому лицензия проверена по самому тексту, не угадана по полю API.

### Харнессы и оркестраторы

- [H1] **harnessrouter:** [README](https://github.com/ozgureyilmaz/harnessrouter/blob/master/README.md), [route profiles](https://github.com/ozgureyilmaz/harnessrouter/blob/master/docs/ROUTE_PROFILES.md), [repository](https://github.com/ozgureyilmaz/harnessrouter). Установлено по README: local selector не читает текст задачи; hosted selector выбирает route ID, не worker model; init и старые configs имеют различающиеся selector defaults; публикация npm ещё не состоялась. Не включать hosted selector неявно. На странице, прочитанной исследователем, 0 stars, MIT. Работоспособность не запускалась.
- [H2] **agent-hub:** [README](https://github.com/jalejandrov93/agent-hub/blob/main/README.md), [routing](https://github.com/jalejandrov93/agent-hub/blob/main/docs/routing.md), [security](https://github.com/jalejandrov93/agent-hub/blob/main/docs/security.md), [repository](https://github.com/jalejandrov93/agent-hub). В routing явно: preflight ladder, static delegation map, `adaptive:false` default, quality/latency/cost scoring, unknown dimensions dropped, human-accepted proposals; `route()` advisory, raw delegation может обойти рекомендацию. README предупреждает, что delegated agents вне caller sandbox и dashboard не аутентифицирован. На странице, прочитанной исследователем: 1 star; MIT. README badge 2.1.0 не принят за release evidence.
- [H3] **Docker Agent:** [coding harnesses](https://docs.docker.com/ai/docker-agent/features/harnesses/), [execution capabilities и API](https://docs.docker.com/ai/docker-agent/features/api-server/#execution-capabilities), [repository](https://github.com/docker/docker-agent). Прочитаны 4.7k stars в округлении GitHub, Apache-2.0. Документация отделяет native pipeline от внешнего harness; отмечает неработающие native toolsets/budgets и отсутствие безопасного автоматического retry после side effects. Последний release не установлен.
- [H4] **OpenClaw:** [ACP agents](https://docs.openclaw.ai/tools/acp-agents), [operator runbook](https://docs.openclaw.ai/tools/acp-agents/runbook). Подтверждают external-harness runtime и отличие native Codex от explicit ACP path; не подтверждают универсальную cost/quality policy.
- [H5] **Multiharness Core:** [README](https://github.com/ErOr-0/Multiharness-Core/blob/main/README.md), [реальная реализация route decision](https://github.com/ErOr-0/Multiharness-Core/blob/main/internal/route/route.go), [repository](https://github.com/ErOr-0/Multiharness-Core), [latest release API](https://api.github.com/repos/ErOr-0/Multiharness-Core/releases/latest), [v1.0.5](https://github.com/ErOr-0/Multiharness-Core/releases/tag/v1.0.5). Прочитаны 1 star и release published_at 2026-11-16. `route.go` возвращает answer/needs_planning/direct_implement и отдельный review verdict; не выбирает между харнессами. README: тесты используют fake CLIs, workflow instructions planner может пропустить. Лицензия не подтверждена.
- [H6] **omp-multi-harness:** [README](https://github.com/abdevts/omp-multi-harness/blob/master/README.md), [PROGRESS](https://github.com/abdevts/omp-multi-harness/blob/master/_plan/PROGRESS.md), [repository](https://github.com/abdevts/omp-multi-harness). Прочитаны 0 stars. `delegate` auto, model router, fallback, parallel runs и hardening отмечены как будущие стадии. PROGRESS датирован 2026-09-18; заявленный автором live Claude тест не выполнялся в этом исследовании, Codex live там blocked quota. Endpoint `/releases/latest` вернул 404; это отсутствие доступного latest-release объекта, не доказательство отсутствия tags.
- [H7] **Composio Agent Orchestrator:** [repository / README](https://github.com/ComposioHQ/agent-orchestrator). Lifecycle задачи/PR/CI и заявленная поддержка нескольких coding agents. Полная agent-by-feature матрица и автоматический quality selector не установлены.
- [H8] **Orch / Orchestragent:** [repository / README](https://github.com/Orchestragent/orchestragent). Роли, frozen tests, merge gates, watch/audit/trace. Вендорские результаты измерений не использовались как независимо подтверждённая экономия.
- [H9] **Paradev:** [README](https://github.com/paradevai/paradev/blob/main/README.md), [releases](https://github.com/paradevai/paradev/releases). README подтверждает прежнее имя Superset и сохраняющийся CLI `superset`, MIT, explicit workspace selection, отсутствие sandbox-гарантий у worktrees. Просмотренный release `desktop-v2.0.11`: 2026-11-20; наличие более позднего canary не смешивалось с stable. Дата самого переименования не установлена.
- [H10] **OpenHands Canvas:** [agent profiles](https://docs.openhands.dev/openhands/usage/agent-canvas/agent-profiles), [ACP agents](https://docs.openhands.dev/openhands/usage/agent-canvas/acp-agents). Подтверждают профиль разговора и custom ACP workers, не автоматический task router.
- [H11] **Claude Squad:** [repository / README](https://github.com/smtg-ai/claude-squad). TUI/tmux/worktree управление агентами, AGPL-3.0 по README. Дата коммита не трактуется как дата релиза.

### Model routing и пересечение с execution

- [M1] **LiteLLM Auto Router:** [SDK](https://docs.litellm.ai/docs/autorouter_sdk), [classifiers](https://docs.litellm.ai/docs/autorouter_sdk/classifiers), [routing](https://docs.litellm.ai/docs/autorouter_sdk/routing), [evaluation](https://docs.litellm.ai/docs/autorouter_sdk/evaluation), [reliability](https://docs.litellm.ai/docs/proxy/reliability). Разделение classifier/pool/fallback и учёт стоимости classifier; MIT core указан в официальных docs. Общая лицензия enterprise-функций не утверждается.
- [M2] **LiteLLM Agents:** [overview](https://docs.litellm.ai/docs/harness), [eval guide](https://docs.litellm.ai/docs/harness/evaluation). Overview: beta `agent()` с explicit `Harness` и normalized events. Eval guide отдельно содержит предупреждение «Unreleased API preview», функции пока не доступны в published release. Это важное ограничение, не готовый компонент для запуска немедленно.
- [M3] **OpenRouter:** [Auto Router](https://openrouter.ai/docs/guides/routing/routers/auto-router), [Auto Code](https://openrouter.ai/docs/guides/routing/routers/auto-code), [provider selection](https://openrouter.ai/docs/guides/routing/provider-selection). Auto Code документирует model/effort, failure/cache signals, eligibility и routing metadata. Заявленные benchmark-результаты и privacy controls здесь не проходили независимый аудит.
- [M4] **RouteLLM:** [repository / README](https://github.com/lm-sys/RouteLLM). Strong/weak routing, threshold calibration, evaluation framework. Прочитаны около 5.7k stars, Apache-2.0; latest release не установлен. Рекламные проценты экономии не перенесены в выводы о харнессах.
- [M5] **Not Diamond:** [routing quickstart](https://docs.notdiamond.ai/docs/quickstart-routing), [custom router training](https://docs.notdiamond.ai/docs/router-training-quickstart), [code early access](https://docs.notdiamond.ai/docs/pre-trained-router-code), [API](https://docs.notdiamond.ai/reference/token_model_select_v2_modelrouter_modelselect_post), [Python SDK](https://github.com/Not-Diamond/notdiamond-python), [Node SDK](https://github.com/Not-Diamond/notdiamond-node). Архивирование SDK repo не приравнивается к прекращению hosted service. Message hashing не принят за гарантию retention policy.
- [M6] **CCR:** [repository / README](https://github.com/musistudio/claude-code-router), [v3.1.6](https://github.com/musistudio/claude-code-router/releases/tag/v3.1.6). По прочитанной странице около 38.3k stars, MIT. Точная дата v3.1.6 не включена: исследователь видел её в поисковом результате, что слабее прямого release evidence. Multi-client gateway не классифицирован как harness selector.

### Протоколы и переносимый контекст

- [I1] **ACP:** [v2 overview](https://agentclientprotocol.com/protocol/v2/overview), [initialization](https://agentclientprotocol.com/protocol/v2/initialization), [config options](https://agentclientprotocol.com/protocol/v2/session-config-options), [related protocols](https://agentclientprotocol.com/get-started/related-protocols), [registry](https://agentclientprotocol.com/get-started/registry), [v2 Preview announcement](https://agentclientprotocol.com/announcements/acp-v2-preview), [migration](https://agentclientprotocol.com/protocol/v2/migration). Announcement опубликован **2026-11-20**: v2 ещё не frozen, remote transports и стандартизованная steering/queueing семантика не входят в Preview; v1 сохраняется. Registry не равен runtime policy.
- [I2] **acpx:** [README](https://github.com/openclaw/acpx/blob/main/README.md), [agents](https://acpx.sh/agents.html), [releases](https://github.com/openclaw/acpx/releases), [repository](https://github.com/openclaw/acpx). По прочитанным исследователем страницам 3 457 stars, `v0.22.0` от 2026-11-07; README MIT/pre-1.0/30 profiles. Последний `main` может содержать больше, чем этот release. Наличие launch profile не доказывает parity tools/model/permissions.
- [I3] **A2A:** [официальная спецификация](https://github.com/a2aproject/A2A/blob/main/docs/specification.md). Agent Cards, task states, artifacts, capabilities, cancellation; сам выбор наилучшего coding executor не является алгоритмом спецификации.
- [I4] **MCP:** [tools, revision 2025-11-25](https://modelcontextprotocol.io/specification/2025-11-25/server/tools), [Streamable HTTP, revision 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http). Источники используются для различения tool interface и фактического worker lifecycle; не заявлена совместимость всех клиентов с одной последней revision. Асинхронный worker contract должен отдельно задавать status, result и stopping semantics.
- [I5] **Coder AgentAPI:** [repository / README](https://github.com/coder/agentapi). Непосредственно прочитаны banner об архивировании **2026-09-13**, deprecated warning, около 1.5k stars, MIT, HTTP endpoints и описание terminal emulator. Использовать как исторический архитектурный пример, не поддерживаемый новый runtime.
- [C1] **AGENTS.md:** [официальный репозиторий](https://github.com/agentsmd/agents.md). Markdown guidance, не enforcement/execution specification.
- [C2] **rulesync:** [README](https://github.com/dyoshikawa/rulesync), [target/feature matrix](https://rulesync.dyoshikawa.com/reference/supported-tools). Поддержка target не означает поддержку каждого вида skills/MCP/permissions.
- [C3] **Ruler:** [официальный репозиторий / README](https://github.com/intellectronica/ruler). Единый источник правил и target-specific configuration.

### Методика и границы уверенности

Исследование разделено на независимые направления: межхарнессные менеджеры, протоколы/контекст и model routers; отдельно прочитана актуальная документация Paseo, Docker Agent и новые небольшие проекты. Поиск выполнялся на английском, включая запросы по 2026 году. Search snippets использовались для обнаружения, не как достаточное доказательство числового или датированного факта. Для решающих границ дополнительно прочитаны `agent-hub/docs/routing.md`, `Multiharness-Core/internal/route/route.go` и `omp-multi-harness/_plan/PROGRESS.md`: это позволило отличить adaptive opt-in, workflow classification и ещё не реализованный selector от общего README-обещания.

Повторный просмотр первичных страниц выявил существенную оговорку: LiteLLM evaluation API описан, но прямо отмечен unreleased. Архивирование AgentAPI и Preview-статус ACP подтверждены непосредственно. Отсутствующая лицензия не означает разрешение на копирование кода; перед заимствованием кода требуется отдельная проверка LICENSE выбранного commit.

Классификация и архитектурные рекомендации являются аналитическим синтезом. Сравнительного запуска задач, установки пакетов, измерения цены/качества или проверки безопасности найденного ПО **не было по ограничению брифа**. Отчёт предназначен для выбора основы следующего прототипа, не для заявления production readiness. Другие файлы репозитория в рамках исследования не изменялись.

[P1]: https://paseo.sh/docs/orchestration.md
[P2]: https://paseo.sh/docs/agent-profiles.md
[P3]: https://paseo.sh/docs/mcp.md
[P4]: https://paseo.sh/docs/sdk/agents.md
[P5]: https://paseo.sh/docs/sdk/providers.md
[P6]: https://paseo.sh/docs/plugins/hooks.md
[P7]: https://paseo.sh/docs/sdk/events.md
[P8]: https://paseo.sh/docs/plugins/providers.md
[P9]: https://paseo.sh/docs/supported-providers/omp.md
[P10]: https://paseo.sh/docs/sdk/provider-options.md
[P11]: https://paseo.sh/docs/security.md
[P12]: https://paseo.sh/docs/hub/concepts.md
[P13]: https://api.github.com/repos/getpaseo/paseo
[H1]: https://github.com/ozgureyilmaz/harnessrouter/blob/master/README.md
[H2]: https://github.com/jalejandrov93/agent-hub/blob/main/docs/routing.md
[H3]: https://docs.docker.com/ai/docker-agent/features/harnesses/
[H4]: https://docs.openclaw.ai/tools/acp-agents
[H5]: https://github.com/ErOr-0/Multiharness-Core/blob/main/README.md
[H6]: https://github.com/abdevts/omp-multi-harness/blob/master/_plan/PROGRESS.md
[H7]: https://github.com/ComposioHQ/agent-orchestrator
[H8]: https://github.com/Orchestragent/orchestragent
[H9]: https://github.com/paradevai/paradev/blob/main/README.md
[H10]: https://docs.openhands.dev/openhands/usage/agent-canvas/agent-profiles
[H11]: https://github.com/smtg-ai/claude-squad
[M1]: https://docs.litellm.ai/docs/autorouter_sdk
[M2]: https://docs.litellm.ai/docs/harness
[M3]: https://openrouter.ai/docs/guides/routing/routers/auto-code
[M4]: https://github.com/lm-sys/RouteLLM
[M5]: https://docs.notdiamond.ai/docs/quickstart-routing
[M6]: https://github.com/musistudio/claude-code-router
[I1]: https://agentclientprotocol.com/announcements/acp-v2-preview
[I2]: https://github.com/openclaw/acpx
[I3]: https://github.com/a2aproject/A2A/blob/main/docs/specification.md
[I4]: https://modelcontextprotocol.io/specification/2025-11-25/server/tools
[I5]: https://github.com/coder/agentapi
[C1]: https://github.com/agentsmd/agents.md
[C2]: https://rulesync.dyoshikawa.com/reference/supported-tools
[C3]: https://github.com/intellectronica/ruler
