# Maid на macOS: что переносить на mise

[[2026-12-14-mise-migrate]]

Источник: paseo-сессия `7194d36e-a00f-4550-af89-0332d5d71c72` (2026-12-13). Здесь только
инвентарь связки Maid для миграции; сама сессия была про Maid, не про mise.

## Из чего состоит связка

| Кусок | Где | Как ставится сейчас |
|---|---|---|
| Ruby 3.4.13 + gem `maid 0.12.1` | `~/.rvm`, гемсет `ruby-3.4.13@maid` | rvm руками, вне репо |
| Обёртка для launchd | `~/.rvm/wrappers/maid/maid` | симлинк руками (`rvm alias create` делает только `default`) |
| Правила | `.maid/rules.rb` | `link .maid` в `setup_user_mac` |
| Скрипт запуска | `.maid/maid-run.sh` | лежит в `.maid`, вызывается из applet |
| Applet с Full Disk Access | `~/Applications/Maid.app` | `.maid/build-applet.sh` (osacompile + ad-hoc подпись, `com.bigforcegun.maid`) |
| LaunchAgent | `Library/LaunchAgents/com.bigforcegun.maid.plist` | `link` в `setup_user_mac`, затем `launchctl bootstrap` |
| Linux-запуск | `.config/systemd/user/maid.service`, `maid.timer` | `setup_user` |

Ничего из этого не закоммичено.

## Что важно при переносе

- Пересборка `Maid.app` сбрасывает Full Disk Access. Если applet хоть раз запустится без доступа, macOS добавит его в список FDA с **выключенным** переключателем. Шаг сборки в bootstrap должен быть идемпотентным и не пересобирать без нужды; FDA остаётся ручным шагом.
- `osacompile` на этой macOS не пишет `CFBundleIdentifier`: в сборке нужен `PlistBuddy Delete` + `Add`, а не `Set`. Тот же баг в `.config/mole/build-applet.sh`.
- plist ссылается на абсолютный путь обёртки rvm. Переезд Ruby на mise меняет этот путь.
- Linux-юниты Maid нужны, удалять их нельзя. `ExecStart` в `maid.service` указывает на несуществующий `ruby-2.7.2`.
