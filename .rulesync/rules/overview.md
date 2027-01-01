---
root: true
targets: ["*"]
description: "Project overview and general development guidelines"
globs: ["**/*"]
---

# Project Overview

## General Guidelines

@README.md

## Path Policy

Never hardcode the home directory (`/Users/<name>`, `/home/<name>`): use `$HOME` or the format's equivalent.
Define paths shared by several files once, in `.zshenv`.
If a format cannot expand variables, keep the absolute path and say so.
