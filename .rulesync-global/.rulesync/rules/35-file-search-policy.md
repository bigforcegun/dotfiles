---
root: true
targets:
  - '*'
globs:
  - '**/*'
---

# File Search Policy

- `semble` — поиск по смыслу: где реализовано поведение, как устроен механизм.
- `rg` — поиск по точной строке, все вхождения, имена файлов.

```bash
semble search "calculate output token rate" -k 5 --max-snippet-lines 10 --format text
semble search "deny package installs" --content all   # по умолчанию только код; ещё есть docs, config
rg -n -F 'literal.string('                            # -F: без regex
rg --files -g '*pulse*'                               # поиск по имени файла
rg --no-ignore 'pattern' path/                        # включая файлы из .gitignore, только по узкому пути
```

`semble` возвращает лучшие совпадения, а не все. Вывод «больше нигде нет» делай только по `rg`.
