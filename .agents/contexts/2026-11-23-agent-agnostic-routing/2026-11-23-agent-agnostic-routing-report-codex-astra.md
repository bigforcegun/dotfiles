# Агентно-независимый роутинг: индустрия и основа для Paseo

Срез и дата чтения источников: **23 ноября 2026**. Автор: Codex Astra. Исследование по публичным первоисточникам; найденное ПО не устанавливалось и не запускалось.

## Вывод

**Межхарнессная оркестрация уже существует; готовый универсальный оптимизатор «задача → харнесс + модель + профиль + проверенный результат» в изученных источниках не подтверждён.** Это ограниченный результат поиска, не утверждение об отсутствии такого продукта во всём мире. Paseo уже предоставляет основную исполнительную инфраструктуру; поверх неё разумнее добавить небольшое независимое ядро политики, чем внедрять второй менеджер процессов. Основания: [Paseo SDK][psdk], [CAO launch decisions][cao-dec], [Meridian][meridian], [Agent Orchestrator][ao].

Самая близкая находка — **`panrafal/paseo-plugins/profile-routing`**, но здесь важна поправка: его функция выбора получает идентификатор настроенной модели и effort, **а не текст задачи**. Следовательно, это готовая оболочка запуска и возврата ответа, но не готовый семантический классификатор задачи. Роутер без содержания задачи безупречно выбирает по всему, кроме самой задачи. [код: `pick.ts`][pick], [код: `route.ts`][route]

Три особенно важные поправки к потенциально устаревшему представлению о рынке:

- **AgentAPI deprecated и архивирован**: использовать как исторический пример PTY-адаптера, не как основу нового сервиса. [README][agentapi], [GitHub API][meta-agentapi]
- **Vibe Kanban переходит на community maintenance** после закрытия bloop; наличие свежих релизов не отменяет этого статуса. [Объявление][vk-shutdown], [релизы][rel-vk]
- **Legacy API Not Diamond объявлены к отключению 16 декабря 2026**. Их нельзя рекомендовать как долгосрочную зависимость нового роутера; новый Not Diamond Code здесь не исследован достаточно для такой рекомендации. [Документация][nd]

## Как читать доказательства

`[док]` означает опубликованный контракт или заявление разработчика, а не проверку исполнения. `[код]` — прочитанный исходник, без runtime-проверки. `[вывод]` — аналитическая оценка автора. `[предложение]` — предлагаемая архитектура. «Не подтверждено» не равнозначно «невозможно».

В главной таблице функциональные сведения имеют статус `[док]`, кроме явно отмеченного кода; последний столбец содержит источник для соответствующей строки. Применимость — `[вывод]`. Stars и лицензии считаны через публичный GitHub REST API; при `NOASSERTION` дополнительно прочитан LICENSE. Последний релиз — именно ответ `/releases/latest`, а не дата последнего коммита, npm-версии или preview. HTTP 404 здесь означает «GitHub latest release не найден», а не «проект никогда не выпускался». Все метрики прочитаны **2026-11-23**, даты релизов приведены по UTC. Stars не доказывают надёжность.

## Главная таблица

Обозначения слоёв: **M** — модель/API deployment; **H** — исполнение задач разными харнессами; **P** — протокол/адаптер; **F** — описание и доставка конфигураций. Поддерживаемые агенты перечислены выборочно; это не обещание одинаковой поддержки всех функций.

| Название | Слой | Что роутит (модели/харнессы/задачи) | Как выбирает | Поддерживаемые агенты | Интерфейс (CLI/lib/протокол/daemon) | Зрелость (stars, последний релиз, лицензия) | Применимость к Paseo-роутеру | Ссылка |
|---|---|---|---|---|---|---|---|---|
| Paseo | H | Задачи в выбранный provider/model; режим и features | Пользователь или агент читает notes профиля; SDK позволяет реализовать политику | Claude Code, Codex, OpenCode, Pi; OMP встроен, выключен по умолчанию; ACP | daemon, UI, CLI, TS SDK, MCP | 24 776★; v0.17.3, 2026-11-22; Apache-2.0, исключая сторонние компоненты [метрики][meta-paseo] / [релиз][rel-paseo] / [лицензия][lic-paseo] | **Основной исполнитель** и интерфейс наблюдения | [Профили][profiles], [SDK][psdk], [OMP][pomp] |
| Paseo `profile-routing` | H | Харнесс + модель + настройки delegate | Shell script → JSON agent config; effort; текст задачи в picker не передаётся [код] | Настроенные providers Paseo; универсальность каждой комбинации не проверена | Provider plugin; relay/handoff/detach | 7★ у всего монорепо; latest release 404; MIT [метрики][meta-pr] | Ближайший донор оболочки; классификатор и policy надо добавить | [README][pr], [pick][pick], [route][route] |
| CLI Agent Orchestrator, AWS Labs (CAO) | H | Делегации между CLI; отдельно model/effort decisions | Профиль/явный override; fixed table или decider; off/shadow/on. Автовыбор provider ограничен, см. ниже | Claude Code, Codex, Kiro, OpenCode, Cursor, Copilot и другие документированные providers | CLI, сервер HTTP, MCP, terminal backends | 1 646★; v2.5.5, 2026-11-23; Apache-2.0 [метрики][meta-cao] / [релиз][rel-cao] | **Лучший донор policy/decision audit**, не обязательный второй runtime | [Профили][cao-profile], [решения][cao-dec], [конфиг][cao-config] |
| Agent Orchestrator / Orchestrator.inc, ранее ComposioHQ | H | Задачи/ветки/PR разным coding agents | Main agent дробит работу; agent/model выбираются на задачу; feedback возвращается владельцу ветки | Claude Code, Codex, OpenCode, Aider, Pi, OMP и другие; роли worker/chat/reviewer имеют разную поддержку | Desktop/mobile, локальная orchestration platform | 15 050★; v0.15.4, 2026-11-22; Apache-2.0 [метрики][meta-ao] / [релиз][rel-ao] | Брать lifecycle «задача → CI → review → исправление»; внедрение целиком дублирует Paseo | [README и support matrix][ao] |
| Meridian CLI | H | Межхарнессные specialist tasks | Именованный специалист с настроенными model/harness; caller выбирает специалиста | Claude Code, Codex CLI, OpenCode | CLI, MCP; результаты на диске | 30★; v0.27.1, 2026-11-23; Apache-2.0 [метрики][meta-meridian] / [релиз][rel-meridian] | Компактный ориентир независимого task/result API | [README][meridian] |
| AgentsCollaborationLayer (ACL) | H | DAG задач → CLI | intent mapping; availability fallback; tie-break trust_score → latency → cost | Codex, Claude, Gemini | Runner CLI/Python orchestration; JSON artifacts | 0★; latest release 404; MIT [метрики][meta-acl] | Простой образец декларативных правил; не доказанная quality policy | [README][acl] |
| `araozmd/multi-cli-orchestrator` | H + F | Implementation/review workflow между CLI | Claude-led skills, `route-task`, отдельный routing judge, специализация workers | Claude Code, OpenCode, Gemini, Codex; дополнительные native subagent definitions | Skills, shell bridge, native agent files | 0★; latest release 404; README заявляет v0.2.0; MIT [метрики][meta-mco] | Идея независимого reviewer; центральная роль Claude ограничивает агностичность | [README][mco] |
| Vibe Kanban | H | Issues/workspaces в выбранный coding agent | Выбор исполнителя и управление задачами; общего cost/quality optimizer не подтверждено | Claude Code, Codex, Gemini CLI, Copilot, OpenCode и др. | Локальный backend/UI, CLI launcher | 28 793★; v0.1.46.1794744340, 2026-11-15; Apache-2.0; community maintained [метрики][meta-vk] / [релиз][rel-vk] | Идеи изоляции и diff review; не первый выбор нового runtime | [README][vk], [статус][vk-shutdown] |
| Agent Client Protocol (ACP) | P | Не выбирает; унифицирует взаимодействие client ↔ coding agent | Negotiation версий/capabilities; выбор делает клиент | Реализующие ACP агенты и адаптеры | JSON-RPC; локально stdio; remote support развивается | 4 723★; schema-v1.34.1, 2026-11-21; Apache-2.0 [метрики][meta-acp] / [релиз][rel-acp] | **Основной стандарт адаптера** новых харнессов | [Введение][acp], [инициализация][acp-init] |
| ACP Registry | P + F | Каталог дистрибутивов ACP-агентов, не задач | Клиент выбирает entry/version/platform | Entries ACP, включая codex-acp в примере формата | Публикуемый JSON + manifests; binary/npx/uvx | 469★; v2026.11.23-e2bf02b, 2026-11-23; Apache-2.0 [метрики][meta-reg] / [релиз][rel-reg] | Discovery/install metadata; отдельно нужна таблица качества и прав | [README][registry], [FORMAT][reg-format] |
| A2A | P | Сообщения и задачи между агентными сервисами | Agent Card/skills описывают кандидатов; выбор вне протокола | Любые реализации A2A; наличие обёртки для нужного CLI надо подтвердить отдельно | Сетевой протокол, task/artifact/status/streaming | 26 643★; v1.0.1, 2026-05-28; Apache-2.0 [метрики][meta-a2a] / [релиз][rel-a2a] | Полезен для удалённых автономных исполнителей; избыточен для первого локального MVP | [Спецификация][a2a] |
| MCP | P | Вызовы tools, в том числе самописного agent-as-tool | Host/LLM выбирает tool по schema/description; policy приложения | Любые MCP clients/servers; CLI-агент требует своей обёртки | Протокол; tools/list и tools/call | 9 755★; spec release 2026-07-28; переход MIT → Apache-2.0, docs CC-BY-4.0 [метрики][meta-mcp] / [релиз][rel-mcp] / [LICENSE][lic-mcp] | Входной интерфейс роутера; не готовая стратегия маршрутизации | [Tools, актуальная версия][mcp] |
| Coder AgentAPI | P | Команды/ответы существующего CLI через HTTP | Исполняемый процесс указан явно | Claude, Codex, OpenCode, Copilot, Gemini, Amp, CursorCLI; Aider/Goose | HTTP/SSE поверх терминального эмулятора | 1 494★; v0.12.2, 2026-05-27; MIT; **archived/deprecated** [метрики][meta-agentapi] / [релиз][rel-agentapi] | Исторический fallback-паттерн для CLI без API | [README][agentapi] |
| LiteLLM Router | M | LLM deployments/API requests | Load balancing, retries, cooldown, fallback | API deployments; это не список coding harnesses | Python lib, proxy | 63 771★; v1.110.2, 2026-11-20; MIT вне enterprise directory [метрики][meta-lite] / [релиз][rel-lite] / [LICENSE][lic-lite] | Нижний слой API reliability; строка относится к Router, не ко всем продуктам LiteLLM | [Router docs][lite] |
| OpenRouter Auto / Auto Code | M | Модель и reasoning, затем inference provider | Классификация запроса + цены/health/cache; allowed models и governance | API clients, включая coding harnesses | Hosted API | Новый Auto Code объявлен 2026-11-06; stars/latest OSS release/OSS license для сервиса не применимы | Брать policy-first, cache affinity и feedback; не запускает другой CLI | [Официальный анонс][or] |
| RouteLLM | M | Сильная/слабая LLM | Обучаемый router, cost threshold | LLM endpoints | Python framework, OpenAI-compatible server | 5 728★; latest release 404; Apache-2.0 [метрики][meta-route] | Методология калибровки, но перенос качества на полные harness runs не доказан | [README][routellm] |
| Not Diamond, legacy | M | Модели и оптимизация prompt | Pretrained/custom routers | Model APIs, не CLI | Python/TS/REST | Stars и последний SDK release не подтверждены; коммерческий API; отключение legacy 2026-12-16 | Только источник идей; не новая runtime-зависимость | [Документация с notice][nd] |
| Claude Code Router (CCR) | M | Model/provider requests за общим endpoint | Routing rules/scripts, retries/fallback; agent configuration profiles | Claude Code, Codex, OpenCode, Pi и другие clients | Local gateway, desktop/CLI UI | 38 337★; v3.1.6, 2026-11-21; MIT [метрики][meta-ccr] / [релиз][rel-ccr] | Не путать поддержку многих клиентов с выбором и запуском CLI | [README][ccr] |
| AGENTS.md | F | Ничего не запускает: передаёт инструкции проекту/агенту | Читать применимые инструкции должен харнесс | Codex, OpenCode, Aider и другие перечисленные consumers | Markdown convention | 25 671★; latest release 404; MIT у репо [метрики][meta-agents] | Общий проектный контекст; не capabilities/permission schema | [Формат][agents] |
| rulesync | F | Генерирует конфигурации, а не исполняемые задачи | Targets/features и единые входные файлы | Claude Code, Codex, OpenCode, Pi, oh-my-pi и др.; feature support различается | Node CLI | 1 638★; v43.12.0, 2026-11-22; MIT [метрики][meta-rules] / [релиз][rel-rules] | **Доставка профилей/skills/rules**, не runtime-router | [README и матрица][rulesync] |
| Ruler | F | Распространяет rules/MCP/skills/subagents | `.ruler/`, target settings в `ruler.toml` | Claude Code, Codex, Cursor, Copilot и др. по матрице | CLI/config generator | 2 998★; v0.3.46, 2026-10-22; MIT [метрики][meta-ruler] / [релиз][rel-ruler] | Альтернатива слоя доставки, не второй источник runtime-policy | [README][ruler] |

## Что особенно важно в ближайших решениях

### Paseo и profile-routing: готов исполнитель, не вся политика

[док] Профиль Paseo сохраняет provider/model/mode/thinking/features; поле **When to use** передаёт рекомендации оркестрирующему агенту. Изменение сохранённого профиля не перенастраивает уже запущенных агентов. Это описание для выбора, а не обещание детерминированного автоматического роутинга. [Профили][profiles]

[док] SDK позволяет обнаруживать реально доступные providers/models/modes/features и отличать `ready`, `unavailable`, `error`. Рекомендация документации — брать IDs с конкретного демона, а не переносить их с другой машины. [Providers SDK][psdk]

[код] `profile-routing` вызывает `pick(modelId, effort)`, затем отправляет `options.text` уже выбранному исполнителю. В `pickFromScript` есть script/effort/cwd, но нет параметра prompt и передачи текста через stdin. Скрипт может использовать внешнее состояние, однако встроенного task classifier в этом пути нет. [pick.ts][pick], [route.ts][route]

[код] Relay возвращает `lastMessage`, reuse проверяет совпадение `provider/model`; при смене выбора создаётся другой delegate с текущим prompt. В этом пути нет автоматического переноса прежней истории в новый харнесс. При permission/timeout ошибка прямо сообщает, что delegate оставлен работающим. Это существенно для retry: автоматический повтор может породить двух одновременно пишущих исполнителей. [route.ts][route]

[док] Для интеграции есть `agent.create.before`, который меняет сохранённый config, и `agent.open.before` для launch-only окружения/инструментов. `agent.turn.before` — notification, **не блокирующий перехватчик prompt**. У ожидаемых hooks лимит 30 секунд. Поэтому классификацию и выбор лучше завершать до создания агента, а hooks использовать для проверки конфигурации и регистрации событий. [Hooks][hooks]

### CAO: наиболее содержательная policy-модель, с реальным ограничением

[док] CAO описывает profile capabilities/tags, provider preference, роль, model, provider-specific конфигурацию, `allowedTools` и потолок делегации `delegateTools`. `tools` в профиле — не эквивалент enforcement allowlist. [Agent Profile Format][cao-profile]

[док] В decisions есть off/shadow/on, confidence threshold, deterministic fallback, отдельные решения model/effort/provider и task features. Явный выбор вызывающего обходит decider; потолки/пороги задаются политикой; timeout/unsure/invalid answer имеют отдельные причины. [Launch decisions][cao-dec]

**Ограничение:** [док] `provider.route` относится к opt-in ephemeral auto specs, а не всем обычным делегациям. Документация прямо объясняет, что на текущей capability table нельзя собрать допустимый equivalent set для межхарнессного auto-routing; пример перехода Claude → Codex условный, после появления нужного sandbox enforcement. Обычная явная делегация по provider профиля — отдельная работающая по контракту возможность. Сводить эти две функции в «CAO уже автоматически выбирает любой CLI» было бы неверно. [Matching helpers to models][cao-dec], [provider_route policy][cao-config], [precedence][cao-profile]

[вывод] Полезнее перенести архитектуру решений и shadow-аудита, чем заимствовать незавершённую ветвь automatic provider matching как готовую библиотеку.

### Контекст, результаты и наблюдаемость

| Решение | Как передаётся контекст | Как получается результат | Что наблюдаемо |
|---|---|---|---|
| Paseo SDK | cwd/workspace, prompt, systemPrompt, MCP settings; продолжение по agent ID | `waitForFinish` / `run`, status и lastMessage; outputSchema требует проверки результата | Stable ID, labels, timeline, runtimeInfo, usage при наличии; lifecycle hooks [SDK agents][pagents], [hooks][hooks] |
| profile-routing | Текущий prompt; relay reuse для прежнего provider/model | Финальный текст или routing note; permission/timeout отдельно | Ссылка на delegate и routing-note; это не полный decision trace [README][pr], [код][route] |
| Meridian | Свежий контекст специалиста и переданный caller контекст | Дисковые результаты, `spawn wait/show` | Именованные специалисты и spawn lifecycle; полная сопоставимость cost не подтверждена [README][meridian] |
| ACL | Task prompt и DAG dependencies | JSON artifacts, success/duration по задачам | Выбор agent, результаты pipeline; trust_score задан профилем, не измерен этим исследованием [README][acl] |
| Agent Orchestrator | Task в отдельной ветке/worktree | Работа проходит PR/CI/review цикл | Board и feedback владельцу ветки; это workflow observability [README][ao] |
| A2A | Message/parts, contextId, task | Artifacts и task status | Streaming/status updates; не общий перенос скрытого состояния CLI [Спецификация][a2a] |

## Паттерны роутинга

1. **Декларативные правила → допустимый исполнитель.** [док] У ACL intent mapping, у CAO fixed tables и профильный provider. [вывод] Это лучший старт: воспроизводимый выбор, прозрачный override, отсутствие дополнительного LLM-вызова для очевидных задач. Нельзя выдавать ручной `trust_score` за benchmark качества. [ACL][acl], [CAO][cao-dec]
2. **LLM-классификатор → признаки, затем детерминированный selector.** [док] CAO отделяет task features от локального matching; OpenRouter описывает классификацию запроса перед выбором модели. [предложение] Классификатор возвращает тип/сложность/needs_tools, но не произвольную команду запуска. Он выбирает только внутри предварительно разрешённого набора. [CAO][cao-dec], [OpenRouter][or]
3. **Каскад и эскалация.** [док] RouteLLM калибрует cost/quality threshold на уровне LLM; OpenRouter учитывает ошибки следующих turns. [предложение] Для харнессов переходить к более сильному профилю после проверяемого провала acceptance gate; отличать сбой установки/авторизации от недостаточного качества решения. Экономию полных coding runs надо измерять отдельно. [RouteLLM][routellm], [OpenRouter][or]
4. **Fallback с сохранением ограничений.** [док] LiteLLM даёт cooldown/retry/fallback для API; CAO ограничивает выбор policy envelope. [предложение] Внешний router должен запрещать fallback к кандидату с иной privacy/network/tool policy. Нехватка кандидатов — явный отказ или ожидание, а не молчаливое ослабление требований. [LiteLLM][lite], [CAO][cao-dec]
5. **Agent-as-MCP-tool.** [док] MCP описывает вызов tools, а Meridian документирует MCP поверхность. [предложение] Выставить небольшой API `route_task`, `get_run`, `cancel_run`, возвращать run ID и типизированный статус. Выбор MCP не устраняет необходимость хранения состояния долгой задачи. [MCP][mcp], [Meridian][meridian]
6. **Независимый reviewer.** [док] Agent Orchestrator поддерживает reviewer workflow; multi-cli-orchestrator назначает Codex PR reviewer. [предложение] Reviewer получает diff и acceptance criteria, желательно из другого model family; его согласие не заменяет тесты. В комплекте multi-cli-orchestrator есть auto-merge — это отдельная политика продукта, не обязательная часть заимствуемого паттерна. [AO][ao], [MCO][mco]
7. **Capability registry из нескольких источников.** [док] ACP negotiation описывает protocol capabilities; Registry описывает дистрибутивы; A2A Agent Card — сервис и skills. [предложение] Объединить identity/version/install provenance, runtime discovery и собственные результаты оценок. Не делать из поля description доказательство наличия инструмента или хорошего качества. [ACP][acp-init], [Registry][reg-format], [A2A][a2a]
8. **Affinity и контролируемый handoff.** [док] profile-routing сохраняет прежний delegate при совпадении provider/model, OpenRouter учитывает стоимость потери cache. [предложение] Новую маршрутизацию делать на границах задачи/фазы; смену харнесса сопровождать context bundle, а не обещанием бесшовной миграции памяти. [profile-routing][pr], [OpenRouter][or]

## Gaps: что остаётся строить

Это **пробелы относительно данного брифа в просмотренных решениях**, а не доказательство глобального отсутствия технологии.

- **Общая модель возможностей и ограничений.** ACP capabilities, A2A skills и CAO profile metadata решают разные задачи; единого проверенного контракта «умеет инструмент X, enforce read-only, держит данные локально, имеет ожидаемую стоимость Y» здесь не найдено. [ACP][acp-init], [A2A][a2a], [CAO][cao-profile]
- **Сравнимое качество всей связки.** RouteLLM выбирает LLM; ACL задаёт эвристическую специализацию. Надёжный score для конкретной связки harness/version/model/profile/tools на пользовательских репозиториях не подтверждён. [RouteLLM][routellm], [ACL][acl]
- **Точный бюджет подписок и полная стоимость задачи.** Наличие usage-поля в Paseo не доказывает одинаковый billing/quota API для всех провайдеров. Нужны отдельные состояния `known/estimated/unknown`, стоимость повторов, reviewer и прогрева контекста. [SDK agents][pagents]
- **Перенос состояния между харнессами.** A2A передаёт сообщения/артефакты; свежая сессия Meridian и новая ветка profile-routing не доказывают миграцию native conversation/tool state. Нужен собственный task context bundle. [A2A][a2a], [Meridian][meridian], [код profile-routing][route]
- **Единый контракт завершения.** `idle` в Paseo означает завершение turn, не выполнение acceptance criteria; timeout не отменяет агента. Нужны task-level validator, cancellation acknowledgement и защита от повторного запуска. [SDK agents][pagents]
- **Policy engine, отделимый от первого runtime.** У Paseo есть executor и hooks, у CAO — собственные decisions и профили, у Meridian — свой spawn API. Готовый общий drop-in selector для всех трёх не подтверждён. [Paseo][psdk], [CAO][cao-dec], [Meridian][meridian]

## Топ-3 рекомендации для собственного Paseo-роутера

### 1. Paseo SDK как executor; profile-routing — донор интеграции, не готовая policy

[вывод] Это кратчайший путь к видимому и отлаживаемому прототипу: provider discovery, создание, reuse, статусы и UI уже описаны. Заимствовать из profile-routing отображение выбранного delegate и relay-поведение; собственный selector разместить до create. [SDK providers][psdk], [SDK agents][pagents], [profile-routing][pr]

[предложение] Ядро получает `TaskSpec + CandidateSnapshot + Policy`, возвращает `Decision`; адаптер Paseo превращает решение в SDK config. Не передавать SDK types внутрь policy core. Зафиксировать `taskId`, policy version, выбранный harness/model/profile, причины исключения кандидатов, confidence и fallback reason. Поддержать dry-run, затем shadow, затем active.

[предложение] Первый проход — явные правила по task type и обязательным ограничениям. Классификатор добавить только для неоднозначных задач и только после получения baseline. Не делать медленный model call внутри 30-секундного blocking hook. [Ограничения hooks][hooks]

### 2. Перенести из CAO семантику решений и ограничений

[вывод] CAO — наиболее полезный источник для `off/shadow/on`, fallback reasons, confidence threshold, caps и проверки допустимости выбора. Но его текущий automatic cross-provider matching нельзя считать готовым заменителем собственной реализации. [Launch decisions][cao-dec], [конфигурация][cao-config]

[предложение] Сначала фильтровать кандидатов по privacy/network/tools/working directory/availability; затем ранжировать оставшихся. Explicit user choice и hard constraints имеют приоритет. Неизвестная способность не считается доступной. Review failure повышает quality tier, transport error меняет availability state — это разные переходы.

[предложение] Для проверки сделать небольшой корпус реальных задач с ожидаемыми constraints и конечными acceptance checks; считать success rate, стоимость успешной задачи, latency, число повторов и нарушений ограничений. Этот отчёт такого benchmark не запускал и обещаний экономии не даёт.

### 3. ACP для расширения исполнителей; rulesync для доставки инструкций

[вывод] ACP снижает стоимость интеграции очередного coding harness; registry даёт версионированную установочную метаинформацию. rulesync закрывает доставку rules/skills/subagents в разные native форматы. Эти слои дополняют runtime policy, а не заменяют её. [ACP][acp], [Registry][reg-format], [rulesync][rulesync]

[предложение] Начать с доступных через Paseo providers; OMP уже описан как встроенный отключённый provider. OpenCode+OMO учитывать как отдельный **профиль окружения OpenCode**, пока конкретный launch contract OMO не подтверждён; независимый provider OMO в этом исследовании не установлен. A2A добавлять при реальной необходимости удалённых сервисов вне Paseo. [OMP][pomp], [Paseo providers SDK][psdk], [A2A][a2a]

[предложение] Хранить переносимый смысл профиля отдельно от native файлов: назначение, необходимые tools, privacy, budget, acceptance criteria. Нативный adapter сообщает, какие поля реально применились. Одинаковый Markdown не равен одинаковым permissions.

## Минимальный проектный контракт — предложение, не существующий API

```text
TaskSpec:
  id, prompt_ref, task_type, acceptance, context_refs,
  privacy, required_tools, network_policy, write_scope, budget, deadline
Candidate:
  id, host, harness, harness_version, model, profile, mode,
  verified_capabilities, enforcement_class, availability, cost_estimate
Decision:
  task_id, candidate_id, policy_version, reason_codes,
  excluded_candidates, confidence, fallback_chain
RunResult:
  run_id, agent_id, status, artifacts, validation,
  usage_known_or_estimated, errors, cancel_acknowledged
```

[предложение] Цикл: discovery → hard filters → rules/classifier → запись решения → запуск через executor → наблюдение → acceptance validator → ограниченная эскалация. Контекстный пакет включает задачу, зафиксированный commit/diff, разрешённую область записи, проверенные факты, ссылки на артефакты и критерии завершения. Приватный prompt не обязан попадать в общий audit log.

[вывод] Для MVP не нужны второй daemon, универсальный перенос скрытой памяти и автоматическое обучение на неподтверждённых оценках. Нужны проверяемое решение, исполнитель и ясное различение «turn закончился» и «задача выполнена».

## Ограничения проверки

- Использованы публичные документы, README, LICENSE, GitHub REST metadata и два файла реализации profile-routing. Не запускались агенты, тесты, установщики, демоны, inference API и исследованные CLI.
- Интеграция с локальной установленной версией Paseo не проверялась; описания относятся к публичной документации на дату среза. Документация `main` может опережать release; свежий релиз не доказывает наличие каждой просмотренной функции в установленном бинарнике.
- Прямое чтение `paseo.sh/docs/mcp.md` не удалось; guessed raw GitHub путь дал 404. Конкретные MCP-сигнатуры Paseo поэтому не воспроизводятся; рекомендации опираются на прочитанный SDK. Ошибки доступа не интерпретируются как отсутствие MCP.
- У Not Diamond guessed GitHub repository дал 404: числовые метрики не подставлены; использована официальная документация сервиса.
- Поиск охватил новые репозитории 2026 года, в частности Agent Orchestrator, Meridian, ACL и multi-cli-orchestrator; даты создания доступны в соответствующих GitHub API. Это не исчерпывающий каталог рынка.

## Первичные источники и метрики

Все ссылки ниже использованы для утверждений выше. Для API-метрик дата чтения едина: **2026-11-23**. Ссылки на `main` и `/latest` изменяемы; значения зафиксированы текстом таблицы.

[profiles]: https://paseo.sh/docs/agent-profiles.md
[psdk]: https://paseo.sh/docs/sdk/providers.md
[pagents]: https://paseo.sh/docs/sdk/agents.md
[hooks]: https://paseo.sh/docs/plugins/hooks.md
[pomp]: https://paseo.sh/docs/supported-providers/omp.md
[pr]: https://github.com/panrafal/paseo-plugins/blob/main/profile-routing/README.md
[pick]: https://github.com/panrafal/paseo-plugins/blob/main/profile-routing/server/pick.ts
[route]: https://github.com/panrafal/paseo-plugins/blob/main/profile-routing/server/route.ts
[cao-dec]: https://github.com/awslabs/cli-agent-orchestrator/blob/main/docs/decisions.md
[cao-profile]: https://github.com/awslabs/cli-agent-orchestrator/blob/main/docs/agent-profile.md
[cao-config]: https://github.com/awslabs/cli-agent-orchestrator/blob/main/docs/configuration.md
[ao]: https://github.com/OrchestratorInc/agent-orchestrator/blob/main/README.md
[meridian]: https://github.com/haowjy/meridian-cli/blob/main/README.md
[acl]: https://github.com/skudykorea/AgentsCollaborationLayer/blob/main/README.md
[mco]: https://github.com/araozmd/multi-cli-orchestrator/blob/main/README.md
[vk]: https://github.com/BloopAI/vibe-kanban/blob/main/README.md
[vk-shutdown]: https://www.vibekanban.com/blog/shutdown
[acp]: https://agentclientprotocol.com/get-started/introduction
[acp-init]: https://agentclientprotocol.com/protocol/v1/initialization
[registry]: https://github.com/agentclientprotocol/registry/blob/main/README.md
[reg-format]: https://github.com/agentclientprotocol/registry/blob/main/FORMAT.md
[a2a]: https://a2a-protocol.org/latest/specification/
[mcp]: https://modelcontextprotocol.io/specification/2026-07-28/server/tools
[agentapi]: https://github.com/coder/agentapi/blob/main/README.md
[lite]: https://docs.litellm.ai/docs/routing
[or]: https://openrouter.ai/blog/announcements/auto-and-auto-code-routers/
[routellm]: https://github.com/lm-sys/RouteLLM/blob/main/README.md
[nd]: https://docs.notdiamond.ai/docs/what-is-not-diamond
[ccr]: https://github.com/musistudio/claude-code-router
[agents]: https://agents.md/
[rulesync]: https://github.com/dyoshikawa/rulesync/blob/main/README.md
[ruler]: https://github.com/intellectronica/ruler/blob/main/README.md
[lic-paseo]: https://github.com/getpaseo/paseo/blob/main/LICENSE
[lic-lite]: https://github.com/BerriAI/litellm/blob/main/LICENSE
[lic-mcp]: https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/LICENSE
[meta-paseo]: https://api.github.com/repos/getpaseo/paseo
[rel-paseo]: https://github.com/getpaseo/paseo/releases/tag/v0.17.3
[meta-pr]: https://api.github.com/repos/panrafal/paseo-plugins
[meta-cao]: https://api.github.com/repos/awslabs/cli-agent-orchestrator
[rel-cao]: https://github.com/awslabs/cli-agent-orchestrator/releases/tag/v2.5.5
[meta-ao]: https://api.github.com/repos/OrchestratorInc/agent-orchestrator
[rel-ao]: https://github.com/OrchestratorInc/agent-orchestrator/releases/tag/v0.15.4
[meta-meridian]: https://api.github.com/repos/haowjy/meridian-cli
[rel-meridian]: https://github.com/haowjy/meridian-cli/releases/tag/v0.27.1
[meta-acl]: https://api.github.com/repos/skudykorea/AgentsCollaborationLayer
[meta-mco]: https://api.github.com/repos/araozmd/multi-cli-orchestrator
[meta-vk]: https://api.github.com/repos/BloopAI/vibe-kanban
[rel-vk]: https://github.com/BloopAI/vibe-kanban/releases/tag/v0.1.46.1794744340
[meta-acp]: https://api.github.com/repos/agentclientprotocol/agent-client-protocol
[rel-acp]: https://github.com/agentclientprotocol/agent-client-protocol/releases/tag/schema-v1.34.1
[meta-reg]: https://api.github.com/repos/agentclientprotocol/registry
[rel-reg]: https://github.com/agentclientprotocol/registry/releases/tag/v2026.11.23-e2bf02b
[meta-a2a]: https://api.github.com/repos/a2aproject/A2A
[rel-a2a]: https://github.com/a2aproject/A2A/releases/tag/v1.0.1
[meta-mcp]: https://api.github.com/repos/modelcontextprotocol/modelcontextprotocol
[rel-mcp]: https://github.com/modelcontextprotocol/modelcontextprotocol/releases/tag/2026-07-28
[meta-agentapi]: https://api.github.com/repos/coder/agentapi
[rel-agentapi]: https://github.com/coder/agentapi/releases/tag/v0.12.2
[meta-lite]: https://api.github.com/repos/BerriAI/litellm
[rel-lite]: https://github.com/BerriAI/litellm/releases/tag/v1.110.2
[meta-route]: https://api.github.com/repos/lm-sys/RouteLLM
[meta-ccr]: https://api.github.com/repos/musistudio/claude-code-router
[rel-ccr]: https://github.com/musistudio/claude-code-router/releases/tag/v3.1.6
[meta-agents]: https://api.github.com/repos/agentsmd/agents.md
[meta-rules]: https://api.github.com/repos/dyoshikawa/rulesync
[rel-rules]: https://github.com/dyoshikawa/rulesync/releases/tag/v43.12.0
[meta-ruler]: https://api.github.com/repos/intellectronica/ruler
[rel-ruler]: https://github.com/intellectronica/ruler/releases/tag/v0.3.46
