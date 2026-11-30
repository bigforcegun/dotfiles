# Skill library: ресерч решений

Назад: [[2026-12-01-skill-library]]

## Задача

Хомяк: тащить все скиллы в одну «либу». В агентской системе действует скоуп
(проект), и из библиотеки нужно при необходимости достать скилл и запустить его —
пусть вручную, без автосрабатывания. Работать должно в Claude Code, Codex, OpenCode.

## Вывод

MCP для этого не нужен. Задача закрывается штатными средствами харнесов плюс
готовыми менеджерами библиотек.

## Классы готовых решений

### 1. Флаги ручного вызова (нативный скилл, невидимый для модели)

| Харнес | Флаг | Эффект |
|---|---|---|
| Claude Code | `disable-model-invocation: true` во frontmatter | описание не в контексте, вызов через `/name` |
| Codex | `policy.allow_implicit_invocation: false` в `agents/openai.yaml` | убран из видимого модели списка, вызов через `$skill` |
| OpenCode | `metadata["opencode/autoinvoke"]: "false"` | не в списке агента, грузится по точному имени |

Синтаксис у каждого свой, поэтому нужен маленький скрипт-штамповщик всех трёх флагов.
Скрипты внутри скиллов при этом работают нативно, без обёрток.

Риск Claude Code: баг-репорты в обе стороны — описание всё равно в контексте
([#31935](https://github.com/anthropics/claude-code/issues/31935)), либо скилл
пропадает целиком; плагинные скиллы флаг игнорируют
([#22345](https://github.com/anthropics/claude-code/issues/22345)). Проверять
через `/context` на своей версии.

OpenCode отдельно умеет `permission.skill` с deny-паттернами — но deny прячет скилл
полностью, для ручного вызова это не то.

### 2. CLI-загрузчик: openskills

`openskills read <name>` печатает `SKILL.md` и базовый каталог (от него резолвятся
пути к скриптам). Агент зовёт через shell → любой харнес с терминалом; харнес о
скилле не знает, контекст не тратится. `openskills sync` генерирует список скиллов
в AGENTS.md — это опционально.

### 3. Центральная библиотека + симлинки по проектам (скоуп)

- [skillcaddy](https://github.com/chenweil/skillcaddy) — ближе всего к задаче:
  одна папка AISkills, симлинки в `.agents/skills` / `.claude/skills` проекта;
  Claude Code, Codex, OpenCode, Pi.
- [skills-manager](https://github.com/jtianling/skills-manager),
  [sm](https://github.com/emanuelet/skill-manager), skillshare — та же идея.

Пути пользовательских скиллов Codex и OpenCode в источниках расходятся
(`~/.agents/skills` vs `~/.codex/skills`; `~/.config/opencode/skills` vs
`.opencode/skill`) — сверить с текущими версиями перед настройкой.

## Рекомендуемая комбинация

Симлинки (п. 3) для скоупа проекта + флаги ручного вызова (п. 1) для остального
содержимого библиотеки. openskills (п. 2) — если модели нужно доставать скилл
самостоятельно, без `/name`.

## Справка

Claude Code отводит списку скиллов примерно 1% контекстного окна и режет описания;
при переполнении отбрасываются описания реже вызываемых скиллов (вторичный источник).

## Не проверено

- Качество и поддержка skillcaddy и openskills — видел только README и сторонние
  описания, не код и не историю коммитов.
- Точная формулировка официальной документации Claude Code про
  `disable-model-invocation` — опора на цитаты и issues.

## Источники

- [Claude Code skills docs](https://code.claude.com/docs/en/skills.md)
- [Codex skills docs](https://developers.openai.com/codex/skills)
- [OpenCode skills docs](https://opencode.ai/docs/skills)
- [openskills docs](https://docsearch.algolia.com/mcp/docs/repo/numman-ali/openskills)
- [skillcaddy](https://github.com/chenweil/skillcaddy), [skills-manager](https://github.com/jtianling/skills-manager), [sm](https://github.com/emanuelet/skill-manager)
- [Skill listing budget](https://blogs.abhipanseriya.dev/blog/your-agent-spends-55000-tokens-before-it-reads-your-prompt)
