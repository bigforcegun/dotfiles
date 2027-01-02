---
name: harness-config
description: Configure this host's coding-agent harnesses
targets:
  - '*'
user-invocable: true
disable-model-invocation: false
---
# Конфиги харнесов

Правила, скиллы, хуки, права и MCP всех харнесов: `.rulesync-global/.rulesync/`.
Остальное:

| Харнес | Настройки | Модели и роли |
|---|---|---|
| Claude Code | `.rulesync-global/.rulesync/permissions.jsonc` → `claudecode` | там же, `env`; `rules/41-claude-subagent-models.md` |
| Codex | `~/.codex/config.toml`, в git его нет | там же |
| OpenCode | `.config/opencode/opencode.json` | `.config/opencode/oh-my-opencode-slim.json` |
| OMP | `.omp/agent/config.yml` + файл из `PI_CONFIG_FILES` | `modelRoles` |
| AGY | `.zshenv` | |
| Paseo | `~/.paseo/config.json` | `.config/paseo/profiles/PROFILES.md` |

- `~/.claude/settings.json` генерируется: правь источник, иначе правка пропадёт.
- В `~/.codex/config.toml` rulesync владеет только `[permissions.rulesync]`, остальное правь руками.

## Автокомпакция

Порог один на все харнесы: ~230K токенов. Если окно модели меньше, 85–90% окна.
Причина: длинный чат дорог, а выше 272K OpenAI берёт за ввод вдвое больше.

| Харнес | Ключ | Как получается 230K |
|---|---|---|
| Claude Code | `autoCompactWindow` | 263000: сжимает на ~33K раньше |
| Codex | `model_auto_compact_token_limit` | напрямую |
| OMP | `compaction.thresholdTokens` | напрямую |
| AGY | `AGY_CLI_AUTO_COMPACT_OVERRIDE` | напрямую |
| OpenCode | `limit.input` модели и `compaction.buffer` | 272000 − 15% |

Если в OpenCode появилась модель с окном больше 272K, добавь ей `limit.input: 272000`.
Для остальных моделей и харнесов ничего не меняй.

Если менял порог, покажи значение, которое читает харнес:
- OMP: `omp config get compaction.thresholdTokens`
- Claude Code: после генерации `autoCompactWindow` в `~/.claude/settings.json`
