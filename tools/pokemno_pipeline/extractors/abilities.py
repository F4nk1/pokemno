"""Extractor for Spanish ability names and descriptions."""
from __future__ import annotations

from ..parsers.cpp import (
    collect_shared_strings,
    extract_field_expr,
    iter_designated_blocks,
    resolve_string_field,
    run_cpp,
)
from ..paths import REPO


def parse_abilities() -> dict[str, dict[str, str]]:
    raw = (REPO / "src/data/abilities.h").read_text(encoding="utf-8", errors="ignore")
    text = run_cpp(raw)
    shared = collect_shared_strings(text)
    out: dict[str, dict[str, str]] = {}
    for key, body in iter_designated_blocks(text, "ABILITY_"):
        if key == "ABILITY_NONE":
            continue
        nm = resolve_string_field(extract_field_expr(body, "name"), shared) or key
        desc = resolve_string_field(extract_field_expr(body, "description"), shared)
        out[key] = {"name": nm, "description": desc}
    return out
