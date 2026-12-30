# ~/.dotfiles

🏠 Personal macOS & Linux dotfiles, shell tools, and harness-agnostic coding-agent setup (MCP, rulesync).

## For Meatbags (User Env)

Interactive shell, terminal, system bootstrap, and background automation (macOS primary, Linux shared/legacy).

| Path | What lives here |
| --- | --- |
| `.zsh/`, `.zshrc`, `.zshenv`, `.zprofile` | Zsh setup (Antidote, history sync, interactive env) |
| `.tmux.conf`, `.tmux.conf.local` | Tmux setup & auto-theme hooks |
| `.config/` | App configs (Alacritty, ripgrep, mole, legacy Linux/i3) |
| `bin/` | Personal CLI scripts & wrappers |
| `Library/LaunchAgents/` | macOS background jobs (maintenance, sync, dark-mode hook) |
| `setup_*`, `packages/` | Symlink bootstrap scripts & package lists |

## For Clankers (Agent Env)

Harness-agnostic coding-agent layer: one declarative source of truth for rules, skills, commands, subagents, hooks, permissions, and MCP — generated across **OpenCode**, **Claude Code**, **Codex CLI**, **Antigravity CLI**, and **Oh My Pi (OMP)** instead of locking `$HOME` to a single client.

| Path | What lives here |
| --- | --- |
| `.rulesync-global/`, `.rulesync/` | Global & repo-local declarative agent configs (`rulesync`) |
| `Makefile`, `rulesync.jsonc` | Sync & generation entrypoints for all target harnesses |
| `.zshenv` vs `.zshrc` | Shell boundary separating non-interactive agent runs from human aliases |
| `.mcpproxy/`, `bin/mcpd`, `bin/mcpctx` | Local MCP proxy routing & tooling |
| `.config/paseo/` | Agent session orchestration & plugins |
| `.agents/`, `bin/dot-agents-ctl` | Repo-local context bank (start at `.agents/DOTFILES.md`) |

## Quick Entrypoints

```bash
git clone https://github.com/bigforcegun/dotfiles.git ~/.dotfiles

# macOS bootstrap
~/.dotfiles/setup_system_mac
~/.dotfiles/setup_user_mac

# Linux bootstrap
~/.dotfiles/setup_system
~/.dotfiles/setup_user

# Coding-agent configs (all target harnesses)
make install-agents-global-configs
make install-agents-configs
```
