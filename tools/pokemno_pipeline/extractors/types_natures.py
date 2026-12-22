"""Extractors for type effectiveness matrix, Spanish natures, and experience tables."""
from __future__ import annotations

import re
from typing import Any

from ..parsers.cpp import (
    TYPE_CONST_ORDER,
    eval_int,
    extract_c_string,
    extract_field_expr,
    iter_designated_blocks,
    run_cpp,
)
from ..paths import REPO


def parse_types() -> dict[str, Any]:
    raw = (REPO / "src/data/types_info.h").read_text(encoding="utf-8", errors="ignore")
    text = run_cpp(raw)
    matrix: dict[str, dict[str, float]] = {}
    tbl_m = re.search(r"gTypeEffectivenessTable[\s\S]*?=\s*\{([\s\S]*?)\n\};", text)
    if tbl_m:
        for line in tbl_m.group(1).splitlines():
            rm = re.match(r"\s*\[(TYPE_[A-Z_]+)\]\s*=\s*\{([^}]+)\}", line)
            if not rm:
                continue
            atk = rm.group(1)
            cells = [c.strip() for c in rm.group(2).split(",") if c.strip()]
            row: dict[str, float] = {}
            for idx, cell in enumerate(cells):
                if idx >= len(TYPE_CONST_ORDER):
                    break
                dfn = TYPE_CONST_ORDER[idx]
                xm = re.search(r"UQ_4_12\(([0-9.]+)\)", cell)
                if "?" in cell:
                    q = cell.find("?")
                    c = cell.find(":", q)
                    cond = eval_int(cell[:q], 1)
                    branch = cell[q + 1 : c] if cond else cell[c + 1 :]
                    xm = re.search(r"UQ_4_12\(([0-9.]+)\)", branch)
                val = float(xm.group(1)) if xm else 1.0
                if val != 1.0:
                    row[dfn] = val
            matrix[atk] = row

    names: dict[str, str] = {}
    for key, body in iter_designated_blocks(text, "TYPE_"):
        nm = extract_field_expr(body, "name")
        if nm:
            names[key] = extract_c_string(nm)
    return {"names": names, "chart": matrix}


def parse_natures() -> list[dict[str, Any]]:
    """Extracts all 25 authentic Spanish natures + statUp/statDown directly from src/pokemon.c."""
    raw = (REPO / "src/pokemon.c").read_text(encoding="utf-8", errors="ignore")
    m = re.search(r"const struct NatureInfo gNaturesInfo\[NUM_NATURES\]\s*=\s*\{([\s\S]*?)\n\};", raw)
    if not m:
        raise RuntimeError("Could not locate gNaturesInfo in src/pokemon.c")
    stat_map = {
        "STAT_ATK": "atk",
        "STAT_DEF": "def",
        "STAT_SPEED": "spd",
        "STAT_SPATK": "spAtk",
        "STAT_SPDEF": "spDef",
    }
    out: list[dict[str, Any]] = []
    for key, body in iter_designated_blocks(m.group(1), "NATURE_"):
        nm = extract_c_string(extract_field_expr(body, "name"))
        up = stat_map.get(extract_field_expr(body, "statUp").strip(), "")
        dn = stat_map.get(extract_field_expr(body, "statDown").strip(), "")
        out.append({
            "id": key,
            "name": nm,
            "statUp": "" if up == dn else up,
            "statDown": "" if up == dn else dn,
        })
    return out


def parse_experience_tables() -> dict[str, list[int]]:
    """Computes exact 6 official experience tables matching src/data/pokemon/experience_tables.h."""
    curves = {
        "GROWTH_MEDIUM_FAST": lambda n: n ** 3,
        "GROWTH_ERRATIC": lambda n: (
            ((100 - n) * (n ** 3)) // 50 if n <= 50
            else ((150 - n) * (n ** 3)) // 100 if n <= 68
            else (((1911 - 10 * n) // 3) * (n ** 3)) // 500 if n <= 98
            else ((160 - n) * (n ** 3)) // 100
        ),
        "GROWTH_FLUCTUATING": lambda n: (
            (((n + 1) // 3 + 24) * (n ** 3)) // 50 if n <= 15
            else ((n + 14) * (n ** 3)) // 50 if n <= 36
            else (((n // 2) + 32) * (n ** 3)) // 50
        ),
        "GROWTH_MEDIUM_SLOW": lambda n: max(0, (6 * (n ** 3)) // 5 - 15 * (n ** 2) + 100 * n - 140),
        "GROWTH_FAST": lambda n: (4 * (n ** 3)) // 5,
        "GROWTH_SLOW": lambda n: (5 * (n ** 3)) // 4,
    }
    return {k: [0, 0] + [fn(lv) for lv in range(2, 101)] for k, fn in curves.items()}
