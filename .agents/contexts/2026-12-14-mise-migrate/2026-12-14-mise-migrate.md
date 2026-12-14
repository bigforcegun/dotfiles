---
updated: 2026-12-14
status: active
next: Проверить локальную версию mise и поддержку bootstrap, launchd-секции и gem-бэкенда; затем описать связку Maid в mise как первый перенос.
---

# mise migrate

[[DOTFILES]]

## Purpose

Перевести установку машины из dotfiles (setup_user_mac, ручные link, rvm, launchd-агенты, applet-обёртки) на mise bootstrap + [dotfiles]. Первый кандидат — связка Maid.

## Files

- [[2026-12-14-mise-migrate-maid-session]] — инвентарь связки Maid (Ruby, обёртка, applet, LaunchAgent, systemd) и подводные камни её переноса на mise.
- [[2026-12-14-mise-migrate-research]] — справка по `mise bootstrap`, `[bootstrap.packages]`, `[bootstrap.repos]`, режимам `[dotfiles]`, `--adopt`/`--from` (по документации, не проверено локально).

## Маппинг Maid → mise (гипотеза, не проверена)

| Сейчас | Кандидат в mise | Под вопросом |
|---|---|---|
| rvm + `ruby-3.4.13@maid` + ручная `~/.rvm/wrappers/maid` | `[tools] ruby = "3.4.13"` + gem maid через `gem:`-бэкенд | наличие `gem:`-бэкенда и путь бинаря для plist |
| `link .maid` в `setup_user_mac` | `[dotfiles] "~/.maid" = { source = ".maid" }` | — |
| `Library/LaunchAgents/com.bigforcegun.maid.plist` + `link` | `[bootstrap.macos.launchd.agents]` или `[dotfiles]` symlink | точные поля секции не прочитаны |
| `.maid/build-applet.sh` → `~/Applications/Maid.app` | `[bootstrap.hooks]` / `[tasks.bootstrap]` | идемпотентность; пересборка сбрасывает FDA |
| Full Disk Access для `Maid.app` | вне mise, руками | — |
| `maid.service`/`maid.timer` (Linux) | `[bootstrap.linux.systemd.units]` с `os` | Linux отложен пользователем |

## Load policy

Загружать при работе над переносом установки машины на mise. Linux-юниты Maid не удалять.

## Related

- [[2026-06-27-domovoi-dotfiles-caretaker]] — агент-смотритель dotfiles: пути установки софта и дрейф Linux/macOS; mise bootstrap меняет то, что он будет сторожить.
