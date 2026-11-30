# Android-телефоны как IaC — research

Контекст: [[2026-12-01-android-fleet-iac]]. Ресёрч от 2026-11-30 — 2026-12-01.

## Рамки

**Проблема.** Есть N локальных Android-телефонов (для старта — 2 демо-устройства).
Хочется управлять ими как инфраструктурой: состояние описано в репозитории,
применяется повторяемо и идемпотентно по adb (USB или Wi-Fi), одинаково для всех
устройств — а не руками через настройки на каждом телефоне.

**Что входит в объём (демо):**

- debloat — удаление/отключение предустановленного мусора;
- базовые системные настройки;
- установка приложений;
- экран — удалённый просмотр/управление.

**Вне объёма демо:** телеметрия (позже отдельной ролью), аккаунты, логины и
внутренние настройки приложений.

**Желательное свойство.** Слой должен быть тем же, чем потом можно настраивать и
остальные машины. Сейчас сетап остальных машин в репо — bash-скрипты `setup_*` +
списки пакетов в `packages/` (mac, manjaro, ubuntu); IaC-инструмента
(Ansible/pyinfra/Nix) в репо нет — проверено по `git ls-files`.

## Что исследовали

### Готовый «Ansible для Android»

Зрелого универсального инструмента нет. Connection-плагина adb для Ansible не
найдено (веб-поиск; Galaxy отдельно не проверялся). Найденные проекты-ближайшие
(проверено через GitHub API 2026-11-30):

| Проект | Что делает | Состояние |
|---|---|---|
| [pschmitt/declaroid](https://github.com/pschmitt/declaroid) | Только приложения: YAML-список, источники Google Play (gplaydl, без аккаунта), F-Droid, IzzyOnDroid, GitHub releases, URL, локальный APK. `apply` с планом, установленное пропускает, `--enforce`, профили, генерация конфига с устройства. Установка через `nix run`. | 0★, push 2026-11-22. Интерактивный prompt `[y/N/m]`; non-interactive флаг в README не найден |
| [kleinbem/android-config](https://github.com/kleinbem/android-config) | Настройки: YAML-профиль на устройство (анимации, refresh rate, DNS, doze whitelist, debloat, AppOps), применяет Python-скрипт по adb. | 0★, push 2026-11-25; заточен под чужой парк, нужен форк |
| [lanbat/nixos PR #56](https://github.com/lanbat/nixos/pull/56) | Декларативный провижининг Android TV по adb на Nix, отчёт ok/changed/skipped/failed по ресурсу. | Влит 2026-09-22 в личный nixos-конфиг, не отдельный инструмент |
| [Sharma-IT/ADB-automation-tool](https://github.com/Sharma-IT/ADB-automation-tool), [cynegeirus/android-customization-script](https://github.com/cynegeirus/android-customization-script) | Bash-обёртки «команда на все устройства», массовая кастомизация (часть — с root). | Императивные скрипты, не IaC |

Телеметрии нет ни в одном из них.

### Почему ниша пустая

- Нет стабильного API конфигурации без MDM: ключи `settings` различаются по
  вендорам и версиям Android.
- Тихая установка из Google Play легально доступна только MDM; остальные идут
  через неофициальные клиенты (gplaydl).
- Без root недоступны аккаунты, логины, внутренние настройки приложений.
- Экономика: на ~10 устройств люди терпят руками, бизнес покупает MDM.

### MDM как альтернатива

MDM — это pull-модель (как Puppet): агент с правами device owner постоянно держит
устройство в политике, умеет тихую установку, ограничения, отчёты о состоянии.

- **Android Management API (Google)** — политика как JSON-ресурс
  `enterprises/{id}/policies/{name}`, можно держать в git и применять через API.
  Нужен Google Cloud-проект, enterprise-регистрация, Play Services.
- **Headwind MDM** — open source, self-hosted; конфиги в БД, правятся через веб-UI.
  REST API есть по памяти — не проверено.
- **Esper** — коммерческий, config-as-code, CLI/SDK, enrollment через adb.

Цена: device owner почти всегда требует factory reset (без аккаунтов на
устройстве); без reset — только work profile. Политика сильнее пользователя.
**Вывод:** для 2–10 личных телефонов MDM избыточен; оправдан для парка/киосков.

### Что делают люди на практике (по слоям)

| Слой | Чем закрывают |
|---|---|
| Доступ | `adb pair` / `adb connect` по Wi-Fi, цикл по серийникам |
| Приложения | Obtainium (экспорт/импорт), declaroid, F-Droid / Aurora |
| Debloat | UAD-ng (GUI; база `uad_lists.json` с пометками безопасности) |
| Настройки | Скрипты `settings put` / `cmd appops`, вендор-специфичные |
| Данные | Seedvault; Neo Backup / Swift Backup (root) |
| На устройстве | Tasker / Automate, Shizuku-приложения (Canta и т.п.) |
| Экран | scrcpy, окно на serial |
| Хардкор | Своя сборка LineageOS / GrapheneOS — immutable-подход вместо config management |

### Сравнение слоя оркестрации

| Вариант | Плюсы | Минусы |
|---|---|---|
| **Ansible** (выбран как рекомендация) | Inventory, роли, `--check`/`--diff`; тот же инструмент закроет mac/linux (brew/pacman/apt модули) | Для Android почти всё — `shell` с самодельным `changed_when` |
| pyinfra | Python, быстрее; свой коннектор (adb shell/push) возможен | Встроенные facts ждут нормальный Linux, на toybox часть сломается; коннектор писать самому |
| `setup_android` + YAML | В стиле текущего репо, минимум зависимостей | Идемпотентность и inventory самописные, не переносится на другие машины |
| Nix (declaroid, nix-on-droid) | Самый модный, декларативный | Nix в репо нет; nix-on-droid управляет только Termux, не Android |
| Ansible через Termux + sshd | Телефон — обычный ssh-хост | Без root только песочница Termux, системные настройки недоступны |

## Пример хомбрю-системы

Ansible на control-ноде; каждый телефон — host с `ansible_connection: local` и
переменной `adb_serial`; все задачи — `adb -s {{ adb_serial }} ...`.

```text
android/
  inventory.yml          # phone1/phone2: adb_serial (или mDNS-имя), vendor
  group_vars/all.yml     # общие android_settings, android_apps
  host_vars/phone1.yml   # вендор-специфичный debloat и settings
  roles/
    android_debloat/     # pm uninstall --user 0 <pkg>; откат: cmd package install-existing <pkg>
    android_settings/    # settings get → put только при отличии
    android_apps/        # pm path пусто → get_url APK + adb install (или declaroid для Play)
    android_facts/       # позже: dumpsys battery/meminfo/batterystats → facts
  bin/phones-screen      # scrcpy на каждый serial из `ansible-inventory --list`
```

**Inventory:**

```yaml
android:
  hosts:
    phone1: { adb_serial: "R5CX...", vendor: samsung }
    phone2: { adb_serial: "adb-XXXX._adb-tls-connect._tcp", vendor: pixel }
  vars:
    ansible_connection: local
```

**Настройки (идемпотентно):**

```yaml
- name: android settings
  shell: |
    cur=$(adb -s {{ adb_serial }} shell settings get {{ item.ns }} {{ item.key }})
    [ "$cur" = "{{ item.value }}" ] && exit 0
    adb -s {{ adb_serial }} shell settings put {{ item.ns }} {{ item.key }} {{ item.value }} && echo CHANGED
  register: r
  changed_when: "'CHANGED' in r.stdout"
  loop: "{{ android_settings }}"
```

Стартовый набор: `window_animation_scale` / `transition_animation_scale` /
`animator_duration_scale`, `screen_off_timeout`, `stay_on_while_plugged_in`,
`private_dns_mode` + `private_dns_specifier`; тёмная тема — `cmd uimode night yes`.

**Debloat (идемпотентно):** если `pm list packages <pkg>` содержит `package:<pkg>` —
`pm uninstall --user 0 <pkg>` (или `pm disable-user --user 0` для осторожных).
Списки — из базы UAD-ng, только пакеты с пометкой safe, по вендору в `host_vars`.

**Приложения:** `pm path <pkg>` пусто → скачать APK (`get_url`, F-Droid/GitHub) →
`adb install`. Google Play — через declaroid (проверить non-interactive режим).

**Экран:** не конфигурация, а пульт — скрипт `phones-screen` запускает
`scrcpy -s <serial> --window-title <host> --stay-awake` на каждый host.

**Доступ:** беспроводной adb меняет порт после перезагрузки → в inventory держать
serial или mDNS-имя, не `ip:port`; перед плейбуком — существующий `adb-wifi`
(при падении с null port: `adb kill-server` и повтор).

## Статус решения

- Ansible — **рекомендация агента, пользователем не утверждена.** Пользователь
  просил рассмотреть «Ansible или что помоднее» как общий слой; подход «под себя,
  можно не очень системно».
- Код не написан. Предлагаемое место — `~/.dotfiles/android/` (не утверждено).
- Допущения: телефоны **без root**, без MDM/device owner, без factory reset.

## Окружение control-ноды (macOS, проверено 2026-12-01 `command -v`)

| Инструмент | Есть |
|---|---|
| `ansible`, `ansible-playbook` | да, `/opt/homebrew/bin` |
| `adb` | да, `/opt/homebrew/bin` |
| `adb-wifi` | да, `/opt/homebrew/bin` (mDNS-подключение по Wi-Fi) |
| `scrcpy` | **нет** — `brew install scrcpy` |
| `pyinfra`, `fdroidcl`, `nix` | нет; без Nix declaroid через `nix run` не запустится |

Источник debloat-списков: `resources/assets/uad_lists.json` в
[universal-android-debloater-next-generation](https://github.com/Universal-Debloater-Alliance/universal-android-debloater-next-generation)
(путь проверен через GitHub API).

## Критерий готовности демо

- `ansible-playbook --check --diff` на обоих телефонах показывает план без ошибок;
- боевой прогон применяет debloat, settings, apps;
- повторный прогон даёт `changed=0` (идемпотентность);
- `phones-screen` открывает по окну scrcpy на каждый телефон.

## Открытые вопросы (нужны от пользователя до кода)

- Модели и версии Android двух демо-телефонов → debloat-списки и вендорные ключи.
- Желаемое состояние: какие приложения ставить (и откуда — F-Droid/GitHub/Play),
  какие настройки, насколько агрессивный debloat.
- Подключение: USB или Wi-Fi.
- Утвердить Ansible и место `~/.dotfiles/android/`.

## Открытые вопросы (проверить самому)

- declaroid: есть ли non-interactive режим, ставится ли без Nix.
- Headwind MDM REST API — покрытие для IaC не проверено.
- Galaxy на предмет adb connection plugin — не проверялся.
