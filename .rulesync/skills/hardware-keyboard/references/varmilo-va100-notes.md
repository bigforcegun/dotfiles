# Varmilo VA100: клавиши и слои

Клавиши называем по заводским надписям, схема в инструкции на странице 9. Справа от пробела: Alt, Win, Fn, Ctrl.

## Устройство

- По кабелю `0x19F5:0x3303`, имя `V-VA100`; по Bluetooth `0x19F5:0x3246`, имя `V-VA100-1`.
- Настройка только по кабелю: канал VIA (usage page `0xFF60`, usage `0x61`) по Bluetooth не виден.
- 8 слоёв, матрица 6x21. Слои: 0 Win, 1 Win+Fn, 2 Mac, 3 Mac+Fn. Используем режим Win, слои Mac не трогали.
- Переключатель сзади справа: левое положение кабель, среднее Bluetooth, правое 2.4G.
- Громкость: Fn+F10 выключить звук, Fn+F11 тише, Fn+F12 громче.
- Fn+D на 5 секунд сбрасывает настройки.
- VIA JSON: https://cdn.shopify.com/s/files/1/0638/1420/5659/files/VA100json.zip?v=1727340892

## Что мы поменяли

Правый нижний ряд работает как на Razer: Menu, Fn, Alt, Ctrl. F13 над нампадом листает эффекты подсветки вперёд, Fn+F13 назад.

| Клавиша | Слой | Ряд, колонка | Завод | Сейчас |
|---|---|---|---|---|
| F13 | 0 | 0,20 | `KC_F13` | `QK_UNDERGLOW_MODE_NEXT` |
| F13 | 1 | 0,20 | `KC_TRANSPARENT` | `QK_UNDERGLOW_MODE_PREVIOUS` |
| правый Alt | 0 | 5,9 | `KC_RIGHT_ALT` | `KC_APPLICATION` |
| правый Win | 0 | 5,10 | `KC_RIGHT_GUI` | `MO(1)` |
| правый Win | 1 | 5,10 | `KC_TRANSPARENT` | `MO(1)` |
| Fn | 0 | 5,11 | `MO(1)` | `KC_RIGHT_ALT` |
| Fn | 1 | 5,11 | `MO(1)` | `KC_TRANSPARENT` |

Вернуть наши клавиши после сброса настроек, из папки `references`:

```bash
k() { vitaly -i 13059 keys -m varmilo-va100-via.json "$@" | tail -1; }
k -l 0 -p 5,10 -v 'MO(1)'
k -l 1 -p 5,10 -v 'MO(1)'
k -l 0 -p 5,9 -v KC_APPLICATION
k -l 0 -p 5,11 -v KC_RIGHT_ALT
k -l 1 -p 5,11 -v KC_TRANSPARENT
k -l 0 -p 0,20 -v QK_UNDERGLOW_MODE_NEXT
k -l 1 -p 0,20 -v QK_UNDERGLOW_MODE_PREVIOUS
```

Затем сохранить раскладку во временный `.vil` и сравнить поле `layout` с `varmilo-va100-current.vil`.

## vitaly

`brew install bskaplou/tap/vitaly`, https://github.com/bskaplou/vitaly. Клавиши, слои, макросы; подсветку этой клавиатуры он не видит.

- Всегда указывать `-i 13059`: без него команда идёт на все подключённые устройства.
- `keys`, `layers`, `save`, `load` требуют `-m varmilo-va100-via.json`.
- Прочитать клавишу: `vitaly -i 13059 keys -m <json> -l 0 -p 0,20`; записать: добавить `-v KC_F13`.
- Сохранить раскладку: `vitaly -i 13059 save -m <json> -f <vil>`. В `.vil` клавиши и макросы, подсветки в нём нет.
- `load` в клавиатуру мы не запускали, возвращаем клавиши командами выше.

## Ремап модификаторов в macOS

- Скопирован с Razer Pro Type Ultra (`5426-635-0`) в `com.apple.keyboard.modifiermapping.6645-12870-0` (Bluetooth) и `.6645-13059-0` (кабель), домен `defaults -currentHost -g`.
- Ctrl и Command поменяны местами с обеих сторон, Caps Lock работает как Control.
- Применяется при переподключении клавиатуры. В VIA эти клавиши не менять: ремапы сложатся.
