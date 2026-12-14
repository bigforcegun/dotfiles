---
updated: 2026-12-14
status: active
next: Решить ось сегментации токенов (по агенту / по профилю), затем пробная генерация MCP-конфигов rulesync в /tmp для проверки per-target headers (claudecode, codexcli, opencodev1, antigravity).
---
# mcpproxy mastering: аудит и токены клиентов

[[DOTFILES]]

## Purpose

Довести mcpproxy до настоящего аудита (каждый вызов атрибутирован клиентом) и закрыть доступ: каждому агенту свой токен, без токена не пускать (require_mcp_auth).

## Files

- [[2026-12-14-mcpproxy-audit-findings]] — что сделано с логами и audit_log, почему Caller пустой (по исходникам), механика клиентских токенов и rulesync, открытые вопросы.

## Load policy

Перед любыми правками читать [[2026-12-14-mcpproxy-audit-findings]]. Конфиг mcpproxy править только в `~/.dotfiles/.mcpproxy/mcp_config.json` с последующим `mcpd restart`; `~/.mcpproxy-data/` не трогать. `require_mcp_auth` не включать, пока все агенты не получили токены: иначе агенты без токена потеряют доступ.

## Related

- [[2026-06-21-mcp-stack]] — общий план стека mcpproxy, профилей и mcpd, поверх которого строятся аудит и токены.
- [[2026-06-21-dotfiles-access-audit]] — харденинг доступа к секретам и MCP-конфигам; закрытие mcpproxy токенами — его часть.
- [[2026-06-28-mcpd-envless-start]] — где и как хранить секреты, которые понадобятся для клиентских токенов.
