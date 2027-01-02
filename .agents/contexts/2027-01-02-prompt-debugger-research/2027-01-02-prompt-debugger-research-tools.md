# Отладчик промптов: список проверенных инструментов

[[2027-01-02-prompt-debugger-research]]

Срез на 2027-01-02. Звёзды и дата последнего коммита — на день проверки. Ни один инструмент из второго раунда не запускался; в первом раунде запускались Omnilogue и Agent Context Viewer.

Сокращения харнесов: CC — Claude Code, CX — Codex CLI, OC — OpenCode, AG — Antigravity CLI, OMP — Oh My Pi. Pi — исходный агент, от которого OMP ответвился; поддержка Pi не означает поддержку OMP.

Колонка «Проверка»:
- **сам** — исходники прочитаны или инструмент запущен лично;
- **код** — агент читал код и дал ссылку на строки;
- **README** — известно только по описанию.

Колонка «Терминал»: есть ли вывод нужного разбора без графического интерфейса.

## Несколько харнесов, с диска

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [Agent Context Viewer](https://github.com/arafays/agent-context-viewer) | 1 | 2026-12-27 | TypeScript | CC, CX, OC, Pi | диск | Системный промпт CC и base CX дословно; OC собирает из устаревших шаблонов; на OMP падает | нет | сам |
| [Bram](https://github.com/judell/bram) | 73 | 2027-01-01 | Rust | CC, CX, OC, AG | диск | Стек блоков с размером и номером вызова; отдаёт только последний стек. У OC берёт текущие значения, у AG текстовый транскрипт | нет | сам |
| [Chattering](https://github.com/MaximeRivest/chattering) | 7 | 2026-12-30 | JavaScript | CC, CX, AG, Pi | диск | AG: полный системный промпт, именованные секции, схемы инструментов, дерево токенов из последнего снимка. CC: shape и blob. CX: base и сообщения | нет | сам |
| [ContextScope](https://github.com/open-mercato/context-scope) | 9 | 2026-10-07 | JavaScript | CC, CX | диск + файлы | Блоки с номером первого запроса, хешем, меткой и оценкой; часть префикса считает остатком; `prompt_snapshot` отбрасывает | да | сам |
| [Highwater](https://github.com/nickcox/highwater) | 1 | 2027-01-01 | Rust | CC, CX, OC, Pi | диск | Модель «вызов ↔ блоки с интервалами присутствия», списки добавленного и выпавшего. Записи запросов Claude не читает, поэтому у CC нет системного промпта и инструментов | да | сам |
| [sesh](https://github.com/ddarmon/sesh) | 4 | 2026-12-29 | Python | CC, CX, Pi, Copilot, Cline; OC и AG только чат | диск | Текст системного промпта и скрытых вставок с временем первой отправки; учитывает отменённые ветки. Без описаний инструментов и размеров | да | сам |
| [TokenAtlas](https://github.com/Magnus-Gille/tokenatlas) | 10 | 2026-12-31 | Python | CC, CX, OC, Pi, AG | диск → своя база | Размеры постоянной части первого запроса и стоимость. Текста нет. Для AG инструкции оцениваются по файлам на диске | да | сам |
| [Tokenograph](https://github.com/AI-et-al/Tokenograph) | 0 | 2026-12-05 | Python | CC, CX, AG, Pi | диск | Панель сессии: ряд по запросам «категория → токены», причины пересборки кэша. AG читает из transcript.jsonl, не из базы | да | сам |
| [TokenScope](https://github.com/bdaly3412/tokenscope) | 3 | 2027-01-02 | Python | CC, CX, OC, Hermes | диск → своя база | Команда `composition`: размеры частей, повторы между запросами, рост, сбросы кэша. Текст намеренно выбрасывает. На начало января не выпущена | да | сам |
| [tokprof](https://github.com/ignatov/tokprof) | 1 | 2026-12-12 | Rust | CC, CX, OC, Pi, Copilot, Junie | диск | По каждому запросу: что вошло и что изменилось (инструменты добавлены или убраны, длина system). У OC только расход. В строке не больше трёх групп, текста нет | да | сам |
| [walle](https://github.com/c10dev/wallE) | 0 | 2026-11-01 | Python | CC, CX | диск | Первый запрос по источникам с необъяснённым остатком; сравнение двух сессий; план выкидывания неиспользуемого | да | сам |
| [agent-session-inspector](https://github.com/kishanmundha/agent-session-inspector) | 9 | 2026-12-09 | TypeScript | CC, CX, OC, Copilot, Cursor, Gemini, Hermes | диск | Хронология с системным промптом, каталогом инструментов и вставками с длиной | частично | код |
| [AgentShark](https://github.com/naisslab/AgentShark) | 26 | 2026-11-19 | TypeScript | CC, CX, AG, Copilot, Gemini | диск | Записанные блоки контекста и причины сброса кэша; сам заявляет, что точный запрос недоступен | да | код |
| [ai-agent-session-center](https://github.com/coding-by-feng/ai-agent-session-center) | 99 | 2027-01-02 | TypeScript | CC, CX | диск + хуки | Разбивка окна по категориям; `prompt_snapshot` исключён намеренно | нет | код |
| [ccaudit](https://github.com/kmcheung12/ccaudit) | 8 | 2026-09-03 | Python | CC, CX | диск | Токены по обменам, без скрытых блоков | нет | код |
| [codeburn](https://github.com/getagentseal/codeburn) | 12237 | 2027-01-01 | TypeScript | CC, CX, Grok | диск | Токены по ролям и типам блоков; без системного промпта и источников | да | код |
| [coding.sh](https://github.com/jackulau/coding.sh) | 43 | 2026-12-12 | TypeScript | AG, CC, CX, OC | диск + хуки | AG: метаданные вызовов из protobuf; полный системный промпт не собирает | да | код |
| [Context Inspector](https://github.com/AngelCantugr/context-inspector) | 0 | 2026-10-19 | Python | CC, CX, Kimi | диск | Токены по категориям из снимка и заголовка сессии; границ запросов нет | да | код |
| [context-autopsy](https://github.com/AlistairClark7/context-autopsy) | 1 | 2026-10-14 | JavaScript | CC, CX, OC, Pi | диск | Относит записи транскрипта к категориям и оценивает, сколько они живут в контексте | да | код |
| [context-lens](https://github.com/Prisma-Labs-Dev/context-lens) | 0 | 2026-10-19 | Swift | CC, CX | диск | Файлы инструкций с путями, системный промпт, скиллы, инструкции MCP; только первая копия каждого | да | код |
| [context-viewer](https://github.com/auditt98/context-viewer) | 9 | 2026-04-23 | HTML | CC, CX | диск | Бюджет контекста; запросы не восстанавливает | нет | код |
| [context-window-inspector](https://github.com/androidZzT/context-window-inspector) | 3 | 2026-10-13 | Python | CC, CX | диск | Состав активного контекста по корзинам; не по запросам | да | код |
| [Harness Scope](https://github.com/InariAimu/harness-scope) | 5 | 2026-12-25 | Rust | CC, CX, OC, AG | диск | OC: снимок инструкций по ключам. AG: системный промпт с секциями и расход по генерациям. CC и CX: метрики вызовов | нет | код |
| [HarnessTax](https://github.com/HarnessTax/harnesstax) | 38 | 2026-12-09 | Python | CC, CX, Pi | диск | Состав и стоимость префикса; в отчёте первый запрос и агрегаты | да | код |
| [inspect_swe + inspect_scout](https://github.com/meridianlabs-ai/inspect_swe) | 46 | 2027-01-01 | Python | CC, CX | диск | Импорт в события Inspect; у CX восстановлен base_instructions, у CC список инструментов пуст | да | код |
| [LoopPrism](https://github.com/atlasmarkz/LoopPrism) | — | 2026-11-18 | Python | CC, CX, OC | диск | Шаги с блоками и пулом по хешам; у CX одна форма на все шаги, поздний каталог виден с шага 1 | нет | код |
| [measure_startup_context](https://github.com/FDL32/orquestador-de-agentes) | 0 | 2027-01-01 | Python | CC, CX, OC | диск | Замер старта: снимок, вставки, размеры описаний инструментов | да | код |
| [Opaline](https://github.com/evrendom/opaline) | 317 | 2026-12-12 | TypeScript | CC, CX | диск → своя база | Карта окна по активности; отмечает только факт наличия системного промпта | нет | код |
| [Overburden](https://github.com/noweieth/overburden) | 0 | 2026-12-29 | TypeScript | CC, CX | диск | Состав и вес контекста по запросам; у CC по shape, blob, keep и tail | нет | код |
| [Professor · context-audit](https://github.com/rezzminator/professor) | 9 | 2026-12-29 | Go | CC, CX, OC | диск + файлы | Стартовые слои против файлов на диске: источник, байты, токены, остаток | да | код |
| [Raft](https://github.com/botiverse/raft-source) | 899 | 2026-12-16 | TypeScript | CC, CX | диск + свой сервис | Пересобирает запрос, связанный с отправкой через Raft; произвольную сессию не читает | да | код |
| [Sessiontrove](https://github.com/maedmatt/sessiontrove) | — | 2026-12-29 | Python | несколько | диск → свой архив | `context <id> --json`: тексты по имени с числом повторов и вариантами; порядок возврата теряется | да | код |
| [Skill Cabinet · Context Stack](https://github.com/sethkvam/skill-cabinet) | 0 | 2027-01-02 | TypeScript | CC, CX | диск + файлы | Первый запрос по источникам с сопоставлением с файлами на диске; дальше рост и главная причина | да | код |
| [Verbatim](https://github.com/Vivswan/verbatim) | 0 | 2027-01-02 | TypeScript | CC, CX, OC, AG | диск + запуск харнеса с подменой модели | Собирает следующий запрос, который отправил бы харнес. Историю отправленного не показывает | да | код |
| [agent-trace](https://github.com/Tomatio13/agent-trace) | 0 | 2026-11-19 | Python | CC, CX, OC | диск | Хронология времени и ошибок одной HTML-страницей | нет | README |
| [agentdiet](https://github.com/rktdev/agentdiet) | 0 | 2026-12-20 | TypeScript | CC, CX, OC | файлы конфигурации | Статическая оценка старта по конфигурации, не по сессиям | да | README |
| [bb-plugin-thread-instructions](https://github.com/VKirill/bb-plugin-thread-instructions) | 0 | 2026-12-10 | TypeScript | CC, CX, Pi, AG, OC | диск + события BB | Стартовый контекст: блоки с размерами; вкладка внутри приложения BB | нет | README |
| [EPTI-Context](https://github.com/hsandir/epti) | 0 | 2026-12-08 | JavaScript | CC, CX | диск | База после сжатия и размеры вложений; разбор Codex автор называет неубедительным | да | README |

## Только Claude Code, с диска

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [brainstorm](https://github.com/buggerlogger/brainstorm) | 13 | 2026-11-05 | JavaScript | CC | диск | Каждый запрос по блокам: вид, размер, метка, строка транскрипта; поиск фразы по запросам. Сообщения без blob сопоставляет по позиции | да | сам |
| [cc-token-lens](https://github.com/kuhyx/cc-token-lens) | 0 | 2027-01-02 | Python | CC | диск | Каждый запрос по цепочке base, keep, tail; сообщения ищет по sha256; блоки с точным текстом. В терминал печатает только суммы по группам | частично | сам |
| [Omnilogue](https://github.com/jhlee0409/omnilogue) | 2393 | 2027-01-02 | TypeScript | CC (разбор запросов); остальные только чат | диск | Режим «API requests»: system, инструменты и сообщения каждого запроса | частично | сам |
| [Agent Flight Recorder](https://github.com/yuyuu-8/agent-flight-recorder) | 0 | 2026-12-21 | TypeScript | CC | диск | Реконструкция запроса, часть сообщений по позиции; размеры в байтах | нет | код |
| [aleph](https://github.com/crsmithdev/aleph) | 0 | 2026-12-13 | TypeScript | CC | диск | По каждому запросу: разделы system, инструменты, файлы инструкций по пути, хуки | частично | код |
| [boite](https://github.com/beboite/boite) | 29 | 2027-01-02 | TS/Rust | CC | диск | Блоки system и инструменты последнего запроса | нет | код |
| [bro trails](https://github.com/dzhioev/bro) | 12 | 2026-12-16 | Python | CC | диск | Транскрипт с системными сообщениями из shape; без размеров | нет | код |
| [cc_transcript_viewer](https://github.com/tim-hua-01/cc_transcript_viewer) | — | 2026-12-18 | Python | CC | диск | Просмотр транскрипта; при оптимизации отбрасывает параметры и часть blob | нет | код |
| [cc-audit](https://github.com/pa-arth/cc-audit) | 10 | 2026-11-17 | TypeScript | CC | диск | Вставленный префикс первого хода по категориям | да | код |
| [cc-context-insights](https://github.com/xpangjia/cc-context-insights) | 1 | 2026-11-03 | TypeScript | CC | диск | Каждый запрос по 7 категориям до элемента с текстом; пометка нового относительно прошлого запроса | частично | код |
| [cc-injected](https://github.com/Marcello00921/cc-injected) | 0 | 2026-12-29 | Python | CC | диск | Вложения в порядке файла с категориями и размерами; без связи с запросами | да | код |
| [cc-startup-audit](https://github.com/Ankit3794/claude-code-startup-audit) | 0 | 2026-08-07 | Python | CC | диск | Категории и оценка токенов стартовых вложений | да | код |
| [cctop](https://github.com/tomstagl/cctop) | 19 | 2026-12-31 | Rust | CC | диск + хуки | Строки префикса по видам с байтами и токенами; причины промаха кэша. Хранит только размеры и хеши | да | код |
| [Claude Watcher](https://github.com/nineteen-zero-nine/claude-watcher) | 0 | 2026-11-24 | Rust | CC | диск | Цепочка запросов, схемы инструментов, напоминания, токены; разбор идёт с последнего запроса | да | код |
| [claude-code-jsonl-parser](https://github.com/book000/claude-code-jsonl-parser) | 0 | 2027-01-01 | TypeScript | CC | диск | Библиотека схем записей; отчёта не собирает | нет | код |
| [claude-context-cost](https://github.com/peterwkdev-creator/claude-context-cost) | 0 | 2026-10-24 | Python | CC | диск | Токены по источникам перед каждым ответом; system и инструменты одним остатком | да | код |
| [claude-session-inspector](https://github.com/tjain1511/claude-session-inspector) | 0 | 2026-12-31 | TypeScript | CC | диск | Промпт, инструменты, скиллы, инструкции MCP, CLAUDE.md с путём и строкой происхождения | нет | код |
| [claude-xray (Agent X-Ray)](https://github.com/stvkoch/claude-xray) | 0 | 2026-12-03 | Python | CC; CX и AG только события | диск | Точный запрос: блоки system, каждый инструмент, напоминания, токены по элементам. В терминале только сводка | частично | код |
| [Claudoscope](https://github.com/cordwainersmith/Claudoscope) | — | — | Swift | CC | диск | С версии 1.5.0 «что заполняет контекст»: каждый запрос на system, встроенные инструменты, MCP по серверам, напоминания, разговор | нет | код |
| [csift](https://github.com/wdhwg001/csift) | 34 | 2027-01-01 | Rust | CC | диск | Поиск по всем типам записей; вложения классифицированы; запросы не восстанавливает | да | код |
| [ctxray](https://github.com/MairwunNx/ctxray) | 0 | 2026-12-28 | TypeScript | CC | диск | Последний запрос: system, инструменты, MCP, скиллы с токенами; динамики нет | да | код |
| [equin](https://github.com/equinai/equin) | 249 | 2027-01-02 | TypeScript | CC | диск | Сравнивает соседние shape, читает описания и схемы инструментов | нет | код |
| [HarnessSpy](https://github.com/chrisnas/HarnessSpy) | 4 | 2026-11-01 | C# | CC | диск | Читает `prompt_snapshot`; запросы между собой не связывает | нет | код |
| [orca-claude-trajectory](https://github.com/chrisluo5311/orca-claude-trajectory) | 1 | 2026-11-14 | TypeScript | CC | диск | Траектория по запросам; system одной суммой | нет | код |
| [PAI · pai audit](https://github.com/mnott/PAI) | 76 | 2026-12-24 | TypeScript | CC | диск | Прирост контекста по ходам и источникам; system и схемы одним остатком; отменённые ветки исключены | да | код |
| [show-context](https://github.com/bernatsampera/show-context) | 3 | 2026-12-03 | JavaScript | CC | диск | Стартовая загрузка и каждое последующее чтение | нет | код |
| [tokdiet](https://github.com/naenote/tokdiet) | 0 | 2026-12-28 | Python | CC | диск | Диагноз накладных расходов: файлы инструкций, список скиллов, блоки MCP | да | код |
| [trace-mcp · startup audit](https://github.com/nikolai-vysotskyi/trace-mcp) | 224 | 2027-01-02 | TypeScript | CC | диск | Стартовый блок по источникам, усреднённо за 30 дней | частично | код |
| [TracePilot](https://github.com/MattShelton04/TracePilot) | 19 | 2026-11-29 | Rust | CC, Copilot | диск | Shape и параметры запросов; содержимое blob не хранит | нет | код |
| [Wireshark · диссектор сессий Claude](https://github.com/wireshark/wireshark) | 10764 | 2027-01-01 | C | CC | диск | Поля записей shape и blob; по запросам не соединяет | частично | код |
| [cc-context](https://github.com/jiangwenhan/cc-context) | 0 | 2026-12-15 | — | CC | диск | Плагин `/ctx`, панель; читает записи запросов и вложения | нет | README |
| [cc-viewer](https://github.com/Capofret2/cc-viewer) | 5 | 2026-12-08 | — | CC | диск | Разбор сообщений до элемента; system не раскрывает | нет | README |
| [claude-code-startup-context](https://github.com/sumitsuke/claude-code-startup-context) | 0 | 2026-09-26 | Python | CC | диск + повторные запуски | Мерит стоимость старта, убирая части по одной | да | README |
| [claude-measure-usage](https://github.com/zytedata/claude-measure-usage) | 3 | 2026-12-04 | Python | CC | диск | Токены по ходам и субагентам | частично | README |
| [cldviewer](https://github.com/con3code/cldviewer) | 0 | 2026-12-26 | Python | CC | диск | Просмотр лога сессии | нет | README |
| [jalon](https://github.com/a-lafon/jalon) | 0 | 2026-12-08 | Go | CC | диск | Советник по стоимости; записи запросов пропускает | да | README |

## Только Codex CLI, с диска

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [Codex Trace](https://github.com/levqing/codex-trace) | 0 | 2026-12-27 | JavaScript | CX | диск: rollout или трасса | При наличии трассы читает тело запроса отдельно от истории; обычный rollout группирует события | нет | код |
| [codex_trace_viewer](https://github.com/cqh6666/codex_trace_viewer) | 4 | 2026-04-26 | TypeScript | CX | диск | Хронология rollout | нет | код |
| [codex-harness-debugger](https://github.com/0-ki/codex-harness-debugger) | 2 | 2026-10-30 | JavaScript | CX | диск | Хронология вызовов модели, инструментов, вставок, субагентов, сжатия | нет | код |
| [CtxWise](https://github.com/FramY2/ctxwise) | 8 | 2026-12-30 | TypeScript | CX | конфигурация | Инвентарь скиллов, плагинов, MCP и оценка стартового объёма | да | код |
| [DSH Trace](https://github.com/xz1220/dsh-trace-plugin) | 2 | 2026-11-19 | Python | CX | диск: отдельная трасса | Разделы сырого запроса, ответа и инструментов; запись включается для будущих запусков | нет | код |
| [xangi-context](https://github.com/karaage0703/xangi-context) | 0 | 2026-12-23 | JavaScript | CX | диск | Состав начального контекста: base, инструменты, AGENTS.md, скиллы | нет | код |
| [codex-session-display](https://github.com/yukihito-jokyu/codex-session-display) | 1 | 2026-07-06 | Go | CX | диск | Визуализация сессии | нет | README |

## Только Antigravity, с диска

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [Antigravity Context Pro](https://github.com/pigzzz104/antigravity-context-pro) | 1 | 2026-11-23 | Python | AG | диск | Декодер protobuf; категории system, инструменты, MCP, плагины для текущего состояния; расход по генерациям | да | сам |
| [agy-acp](https://github.com/shindgew/agy-acp) | 21 | 2026-08-19 | TypeScript | AG | диск | Читает шаги и счётчики промпта и кэша; инвентаря промпта нет | нет | код |
| [agy-reader](https://github.com/mjacobs/agy-reader) | 24 | 2027-01-01 | Go | AG | диск | Траектория и protobuf, включая метаданные генератора; сводки по источникам нет | да | код |
| [Hakiprism](https://github.com/ffainy/Hakiprism) | 1 | 2027-01-02 | JavaScript | AG | диск | Секции системного промпта, правила, скиллы, серверы MCP, схемы инструментов; истории ходов нет | частично | код |
| [agy-context](https://github.com/SaigyoujiYusora/agy-context) | 7 | 2026-12-24 | TypeScript | AG | диск | Системный промпт и схемы инструментов по вызовам; GUI под Windows через внедрение DLL | нет | README |
| [agy-context-dashboard](https://github.com/wycocoyu/agy-context-dashboard) | 538 | 2026-12-31 | JavaScript | AG | диск | Состав контекста, кэш, квоты | нет | README |

## Только OpenCode

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [openchamber-context](https://github.com/MltStephane/openchamber-context) | 13 | 2026-12-08 | TypeScript | OC | диск | Текущие инструкции через blob, разрезанные на скиллы, серверы MCP, файлы, пространства инструментов; прежних состояний нет | нет | сам |
| [opencode-context-insights](https://github.com/LyricsYo/opencode-context-insights) | 5 | 2026-12-24 | TypeScript | OC | хук + диск | Через хук видит собранные system, сообщения и инструменты; с диска читает только сообщения | нет | код |

## Перехват: прокси, плагины, расширения

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [cc-tracer](https://github.com/luoluow/claude-code-tracer) | 0 | 2026-06-03 | HTML | CC | прокси + хуки | Перенаправляет адрес API на локальный сервер | нет | код |
| [claude-tap](https://github.com/liaohch3/claude-tap) | 3400 | 2026-11-25 | Python | CC, AG и другие | прокси | Сетевой перехват; обычный транскрипт Claude на вход не принимает. `export --format prompt-md` выбирает один запрос | да | код |
| [Coding Agent Inspector](https://github.com/ionionascu/coding-agent-inspector) | 1 | 2027-01-01 | Rust | CC, CX | OTLP, свои файлы или прокси | Читает собственные записи; обычные транскрипты не читает | да | код |
| [omp-extensions · Wiretap](https://github.com/luobochuanqi/omp-extensions) | 0 | 2026-09-27 | TypeScript | OMP | расширение | Пишет тела запросов к провайдеру дельтами; нужен заранее | частично | код |
| [opencode-plugin-session-record](https://github.com/Max10240/opencode-plugin-unicorn) | 2 | 2026-12-29 | TypeScript | OC | плагин | Записывает prompt, контекст и HTTP-запрос, сравнивает записанное | частично | код |
| [opencode-prompt-logger](https://github.com/hugobatista/opencode-prompt-logger) | 5 | 2026-12-28 | TypeScript | OC | плагин | Пишет тело HTTP-запроса; только для будущих сессий | нет | код |
| [opencode-wiretap](https://github.com/tranphucbol/opencode-wiretap) | 2 | 2026-09-01 | TypeScript | OC | обёртка над fetch | Перехват внутри процесса | нет | код |
| [pi-context-view](https://github.com/dimk90/pi-context-view) | 157 | 2026-12-29 | TypeScript | Pi | расширение | Копирует тело запроса перед отправкой; совместимость с OMP не подтверждена | нет | код |
| [pi-request-dump-extension](https://github.com/Phoobobo/pi-request-dump-extension) | 0 | 2026-07-12 | TypeScript | Pi | расширение | Нумерованные файлы с телом запроса | частично | код |
| [pi-session-viewer](https://github.com/HFrancisla/pi-session-viewer) | 8 | 2026-12-20 | TypeScript | Pi | расширение + диск | Наблюдаемый системный промпт и инструменты, различия между запросами | нет | код |
| [cc-wire-analyzer](https://github.com/FuHehe12/cc-wire-analyzer) | — | — | — | CC | прокси | Сетевой перехват | — | README |
| [codex-viewer](https://github.com/joyang1/codex-viewer) | 19 | 2026-12-25 | JavaScript | CX | прокси | Живой просмотр HTTP и WebSocket | нет | README |
| [context-tracker](https://github.com/conrad621/context-tracker) | 1 | 2026-08-28 | JavaScript | CC, CX, OC | прокси | Зеркалит HTTP-запросы в просмотрщик | нет | README |
| [ContextSpy](https://github.com/RimantasZ/contextspy) | — | — | Python | несколько | прокси | Полный состав промпта по запросам | — | README |
| [hv](https://github.com/oto1720/hv) | 0 | 2026-12-12 | Go | CC | хук | Дерево агентов и скиллов, проверка правил | нет | README |
| [my-claude-code-mods · context-inspector](https://github.com/YeonwooSung/my-claude-code-mods) | 769 | 2026-12-13 | TypeScript | CC | мод внутри процесса | Кто занимает контекст, повторные чтения, потери при сжатии | нет | README |
| [opencode-context-editor](https://github.com/logo749/opencode-context-editor) | — | — | — | OC | плагин | Перехват во время работы | нет | README |

## Просмотр, экспорт и перенос сессий

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [Agent Session Manager](https://github.com/izll/agent-session-manager) | 5 | 2026-09-25 | — | несколько | диск | Терминалы и поиск по сессиям | — | код |
| [Agent Sessions](https://github.com/jazzyalex/agent-sessions) | — | — | — | несколько | диск | Просмотр чата и оценка размера | нет | код |
| [agent-session-to-atif](https://github.com/rushabhpat/agent-session-to-atif) | — | 2026-09-22 | — | несколько | диск | Конвертер сессий в ATIF | да | код |
| [agentsview](https://github.com/kenn-io/agentsview) | 6800 | 2027-01-02 | Go | много, включая все наши кроме OMP | диск | Чат, вызовы, расход, закладки и заметки. У AG читает базу только ради расхода | — | код |
| [casr](https://github.com/Dicklesworthstone/cross_agent_session_resumer) | — | 2026-11-30 | Rust | несколько | диск | Перенос разговора; у AG берёт transcript.jsonl, базу только для заголовка | да | код |
| [claude-devtools](https://github.com/matt1398/claude-devtools) | — | — | — | CC | диск | Просмотр чата и оценка размера | нет | код |
| [cli-continues](https://github.com/yigitkonur/cli-continues) | — | 2026-12-30 | TypeScript | несколько | диск | Перенос разговора между харнесами | да | код |
| [session-migrate](https://github.com/xhluca/session-migrate) | 225 | 2026-11-19 | Python | CC, CX, OC, AG, OMP, Pi | диск | Перенос сессий между форматами; читает формат OMP, но `committed-head` не разбирает | да | код |
| [session-reader](https://github.com/haowang02/session-reader) | 1 | 2026-12-15 | Python | CC, CX, OC, AG, Pi | диск | Экспорт чата; у Pi секции system и добавленные или убранные инструменты как скрытые события | да | код |
| [Zoetrope](https://github.com/furkankly/zoetrope) | 1263 | 2026-12-27 | Rust | CC, CX, OMP, Pi | диск | Воспроизводит поток событий; распознаёт записи OMP, запросы не восстанавливает | нет | код |

## Встроенное в сами харнесы

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [Codex · debug trace-reduce](https://github.com/openai/codex) | 141045 | 2026-12-28 | Rust | CX | диск: отдельная трасса | Для каждого вызова модели ссылка на тело запроса; работает только если трасса была включена заранее | да | код |
| [Oh My Pi · /context и /dump](https://github.com/can1357/oh-my-pi) | 42387 | 2027-01-02 | TypeScript | OMP | состояние живой сессии | Системный промпт с источниками и токены описаний инструментов активной сессии | нет | код |

## Не инструмент

| Инструмент | ★ | Коммит | Язык | Харнесы | Данные | Что показывает | Терминал | Проверка |
|---|---|---|---|---|---|---|---|---|
| [Agent Context Panel](https://github.com/magiccodelab/agent-context-panel) | 0 | 2026-11-03 | TypeScript | — | синтетика | Демо-панель на выдуманных данных | нет | код |

## Форматы, стандарты и смежное

| Что | Зачем смотрели |
|---|---|
| [Harbor · ATIF](https://github.com/harbor-framework/harbor) | Формат траекторий агента. Описания инструментов лежат на агенте, шаг знает число вызовов модели, но состав входа каждого вызова не хранит |
| [OpenTelemetry GenAI](https://github.com/open-telemetry/semantic-conventions-genai) | Словарь для одного вызова модели: системные инструкции, входные сообщения, описания инструментов. Происхождения блока нет |
| [Plannotator](https://github.com/backnotprop/plannotator) | Пометки к Markdown: `annotate --gate --json --result-file`; возвращает текст отзыва, не структурные выделения |

## Исходники харнесов

Читались как первоисточник о том, что и когда пишется на диск: [openai/codex](https://github.com/openai/codex), [can1357/oh-my-pi](https://github.com/can1357/oh-my-pi) (в выдаче встречался и форк [ompweb-dev/oh-my-pi](https://github.com/ompweb-dev/oh-my-pi)), [anomalyco/opencode](https://github.com/anomalyco/opencode), [anthropics/claude-code](https://github.com/anthropics/claude-code) (только issues), [google-antigravity/antigravity-cli](https://github.com/google-antigravity/antigravity-cli).

Прежнее имя Omnilogue — [claude-code-history-viewer](https://github.com/jhlee0409/claude-code-history-viewer). Вторая половина пары inspect_swe — [inspect_scout](https://github.com/meridianlabs-ai/inspect_scout).

## Попали в выдачу, не разбирались

Известно только имя, описание или совпадение по маркеру формата. Среди них может быть что-то полезное.

- **Парсеры и библиотеки форматов:** [agentminutes](https://github.com/agent-ecosystem/agentminutes), [pond](https://github.com/tenequm/pond), [huihua](https://github.com/wibus-wee/huihua), [trace_view](https://github.com/Picrew/trace_view), [gage](https://github.com/gageml/gage), [txcript](https://github.com/skillsynchq/txcript). У agentminutes журнал запросов хранится как системные события (CC, CX, AG); у trace_view есть проектор AG.
- **Только Claude Code:** [cclens](https://github.com/lambdalisue/cclens), [cli](https://github.com/reporails/cli), [claude-history](https://github.com/ems107/claude-history), [claude-stats](https://github.com/de-otio/claude-stats), [contextclues](https://github.com/MaxwellVolz/contextclues), [context-doctor](https://github.com/KushalP1/context-doctor), [cc-stretch](https://github.com/pro-vi/cc-stretch), [agent-console](https://github.com/nefr0/agent-console), [ccxray](https://github.com/alexnieves-cs/ccxray), [ctxrent](https://github.com/itsmylife44/ctxrent), [lcc](https://github.com/lucasmartins-ai/lcc), [claude-harness-optimizer](https://github.com/patzelbert/claude-harness-optimizer). cclens и reporails взвешивают форму запроса, только размеры.
- **Codex:** [Elpis](https://github.com/MasihMoafi/Elpis), [codex-session-trajectory](https://github.com/swcake1/codex-session-trajectory). Elpis — форк Codex с атрибуцией.
- **Antigravity:** [agy-context](https://github.com/linannn/agy-context), [agy-context-cost](https://github.com/maytoku-alon/agy-context-cost), [antigravity-context-intelligence](https://github.com/souhhcong/antigravity-context-intelligence), [antigravity-usage-monitor](https://github.com/yuhuan-dev/antigravity-usage-monitor).
- **OpenCode:** [opencode-context-indicator](https://github.com/VladSmr/opencode-context-indicator), [opencode-context-view](https://github.com/restranger/opencode-context-view), [opcode](https://github.com/zackarysantana/opcode).
- **Pi:** [pi-context-inspector](https://github.com/slim-bean/pi-context-inspector), [pi-context-inspect](https://github.com/drg407/pi-context-inspect), [pi-devtools](https://github.com/jbcampbe/pi-devtools) — расширения, живой захват.
- **Несколько харнесов или неясно:** [agnostic-skills](https://github.com/drawcode/agnostic-skills), [token-max](https://github.com/kixel-ai/token-max), [session-xray](https://github.com/RCliang/session-xray), [agent-xray](https://github.com/jinlio/agent-xray), [agent-xray](https://github.com/fonecc/agent-xray), [context-audit](https://github.com/ishwar170695/context-audit), [cones](https://github.com/YuvalSarel1/cones), [magpie-context](https://github.com/zrtzrt/magpie-context), [zcode-context](https://github.com/Kevinzzz6/zcode-context), [oar](https://github.com/oarstack/oar), [agents-devtools](https://github.com/alot1z/agents-devtools), [verovo](https://github.com/roy-tong/verovo), [ovo](https://github.com/roy-tong/ovo), [tokenauditor](https://github.com/victorchatter/tokenauditor), [prompt-profiler](https://github.com/aagam-headout/prompt-profiler), [doubleagent](https://github.com/seanthegeek/doubleagent), [agent-trace-mechanism](https://github.com/wcook04/agent-trace-mechanism), [agent-session-manager](https://github.com/yk-liang/agent-session-manager), [agent-session-manager](https://github.com/changroro/agent-session-manager). agnostic-skills меряет размер первого запроса CC, CX, OC; cones — TUI для CC и CX; fonecc/agent-xray оценивает старт по файлам конфигурации.
- **Прокси:** [cpa-context](https://github.com/thebtf/cpa-context), [llm-request-logger](https://github.com/mhujer/llm-request-logger), [llm-inspector](https://github.com/hirohana77/llm-inspector).
- **Каталоги, по которым шёл обход:** [awesome-claude-code](https://github.com/hesreallyhim/awesome-claude-code), [awesome-opencode](https://github.com/awesome-opencode/awesome-opencode), [awesome-codex](https://github.com/jqueryscript/awesome-codex), [awesome-pi-agent](https://github.com/thevibeworks/awesome-pi-agent).
