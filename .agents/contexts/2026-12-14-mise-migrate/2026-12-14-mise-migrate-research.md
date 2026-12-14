# mise bootstrap и [dotfiles]: справка по документации

[[2026-12-14-mise-migrate]]

Собрано 2026-12-14 по официальной документации. Локальная версия mise не проверялась,
ничего не запускалось.

## Прогон `mise bootstrap`

- Применяется только по `mise bootstrap` или `mise bootstrap <part> apply`. Алиас `bs`.
- Фазы по порядку (основные): accounts → plugins → files(pre-packages) → packages → files → ssh → services → firewall → compose → repos → dotfiles → mise-shell-activate → macos-defaults → launchd agents/daemons → systemd → user (login shell) → tools → settings → services(requires_tools) → `[tasks.bootstrap]` → hook `final`.
- Не транзакционный: упавший шаг не откатывает предыдущие.
- Флаги: `--dry-run`, `plan --detailed-exitcode` (0/2/1), `--only/--skip`, `--update`, `--upgrade`, `--force-dotfiles`, `--prune-dotfiles`, `--skip-dirty`, `--self-update`, `status --missing`.
- `--dry-run` рендерит `[bootstrap.files]`-шаблоны → `exec()` в них выполняется.
- Хуки `[bootstrap.hooks]`: pre/post-packages, -repos, -dotfiles, -defaults, -user, -tools, `final`.

## `[bootstrap.packages]`

- `"manager:pkg"`: brew, brew-cask, mas, macports, nix, apt, dnf, pacman, aur, apk, zypper, flatpak, snap, winget, scoop, choco, macos-app.
- Фильтры `os = [...]`, `env = "..."`; без префикса — первый доступный менеджер, `names = { apt = ..., dnf = ... }`.
- `latest` = любая установленная; апгрейд отдельно (`packages upgrade`). У brew пинов нет.
- Удаление строки ничего не удаляет; `state = "absent"` работает не у всех (brew — нет). `packages prune` (brew) сносит необъявленное. `packages import` — снять текущие brew-формулы.
- sudo для apt/dnf/pacman/…; `--yes` пароль не даёт.

## `[bootstrap.repos]`

- Поля: `url`, `ref`, `depth`, `filter`, `submodules`, `optional`.
- Без `ref` — обычный прогон не пуллит (только `--update`); с веткой — fast-forward каждый apply.
- Грязный репо / чужой origin / непустая не-git папка → падает весь прогон (`--skip-dirty`). Клоны никогда не удаляются.

## `[dotfiles]` (`mise dot …`)

| mode | результат | обратный поток |
|---|---|---|
| `symlink` (default) | симлинк в `dotfiles.root` (`~/.dotfiles/<путь от $HOME>`) | да |
| `symlink-each` | реальные каталоги + симлинк на файл | да |
| `copy` | файл, перезаписывается каждый apply | только `mise dot add` |
| `template` | Tera: `env`, `vars`, `exec()`, `secret()` | нет |
| `fnox` | секретный файл, 0600 | — |
| `absent` | удалить файл везде | — |
| `line` / `block` / `merge` | частичное владение строкой/блоком/ключами | — |
| `track` | ничего не деплоит, версии в `~/.local/state/mise/history/repo.git` | — |

- `track` (с 2026.9.2): watcher `[bootstrap.services.mise-history]` `builtin = "history-watch"` (LaunchAgent), sync через `mise dot origin set <url> --sync sync`, конфликты — пауза без маркеров, `rollback`/`undo`, `encrypt = true`. Только из глобального конфига. Origin — только приватный.
- Удаление записи из конфига не удаляет задеплоенное: сначала `mise dot unapply`.

## `--adopt` / `--from`

- `--adopt` репо глобального конфига mise → клон в `~/.config/mise`; setup-репо (есть `.mise-history/format.toml`) → восстановление файлов + bootstrap. Расхождения → пауза до изменений.
- Обычный dotfiles-репо без `.mise-history` → `--from <url>` (клон в `$MISE_DATA_DIR/bootstrap-repo`, глобальный конфиг не заменяется).

## Не подтверждено

- С какой версии сам `bootstrap`; метка experimental не найдена.
- Не прочитаны `dotfiles/sync.html`, `bootstrap/pull.html`, страница launchd-агентов (точные поля `[bootstrap.macos.launchd.agents]`).

Источники: <https://mise.jdx.dev/bootstrap.html>, <https://mise.jdx.dev/cli/bootstrap.html>,
<https://mise.jdx.dev/bootstrap/packages/>, <https://mise.jdx.dev/bootstrap/repos.html>,
<https://mise.jdx.dev/bootstrap/from-repository.html>, <https://mise.jdx.dev/bootstrap/setup.html>,
<https://mise.jdx.dev/dotfiles.html>, <https://mise.jdx.dev/dotfiles/managed.html>,
<https://mise.jdx.dev/dotfiles/edits.html>, <https://mise.jdx.dev/dotfiles/history.html>,
<https://jdx.dev/posts/2026-09-07-dotfiles-that-save-themselves/>
