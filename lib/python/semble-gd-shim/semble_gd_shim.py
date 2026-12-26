"""Fallback Tree-sitter grammar loader for Semble via tree-sitter-language-pack."""

from __future__ import annotations

import functools


def install() -> bool:
    """Wrap semble_grammars.loader.get_language with tree-sitter-language-pack fallback."""
    try:
        import semble_grammars
        import semble_grammars.loader as _loader
        from semble_grammars.exceptions import LanguageNotFoundError
    except Exception:
        return False

    orig_get_language = getattr(_loader, "get_language", None)
    if not callable(orig_get_language):
        return False
    if getattr(orig_get_language, "_semble_gd_shim_installed", False):
        return True

    @functools.lru_cache(maxsize=None)
    def _get_language_with_fallback(name: str):
        try:
            return orig_get_language(name)
        except LanguageNotFoundError as orig_err:
            try:
                import tree_sitter_language_pack as _tslp

                return _tslp.get_language(name)
            except Exception:
                raise orig_err

    _get_language_with_fallback._semble_gd_shim_installed = True  # type: ignore[attr-defined]
    _loader.get_language = _get_language_with_fallback
    semble_grammars.get_language = _get_language_with_fallback
    return True


install()
