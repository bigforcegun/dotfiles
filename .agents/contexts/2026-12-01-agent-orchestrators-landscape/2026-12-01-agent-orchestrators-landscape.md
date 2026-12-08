---
updated: 2026-12-01
status: active
next: Пользователь вручную переносит список по категориям в Obsidian; дальше — при необходимости углубить выбранные инструменты.
---
# Agent orchestrators landscape

[[DOTFILES]]

## Purpose

Сравнение инструментов оркестрации coding-агентов на localhost (раздел «Локалхост» заметки 🔭 LLM Agents orchestration): функции, семейства, источники.

## Files

- [[2026-12-01-agent-orchestrators-comparison]] — сводная таблица функций 14 инструментов (Paseo, herdr, Orca, Superset/Paradev, Solo, Xirp, T3 Code, OpenChamber, bb, claude-squad, Cotal, OpenHands, symphony, ruflo), семейства, карточки, проверенное и непроверенное, источники.

## Семейства (кратко)

- **inside-harness**: ruflo, Cotal.
- **outside-terminal**: herdr, claude-squad, Solo, Xirp.
- **hybrid (терминал + чат)**: Orca, Superset/Paradev.
- **api-plugins**: Paseo (выбор пользователя), T3 Code, OpenChamber, bb, OpenHands, symphony.

Вторая ось — источник статуса: скрейпинг экрана, хуки в конфиге агента или протокол (OSC 7501, SDK/ACP).

## Load policy

Загружать перед выбором, заменой или пересмотром оркестратора агентов (сейчас используется Paseo), а также перед обновлением раздела «Локалхост» в Obsidian-заметке. Данные на 2026-12-01: инструменты ничего не запускали, всё взято из документации. Перед решением перепроверить версии.

## Related

- [[2026-07-19-coding-agent-session-manager]] — соседняя тема: браузер сессий, который сознательно не владеет рантаймом; там Orca упомянут как «runtime owner».
- [[2026-09-23-jev-decision-model]] — OpenChamber использует классификатор Jev для определения завершения хода.
