"""Extractor for Gen 1-9 moves metadata, flags, and Spanish descriptions."""
from __future__ import annotations

import re
from typing import Any

from ..parsers.cpp import (
    collect_shared_strings,
    eval_int,
    eval_symbol_ternary,
    extract_field_expr,
    iter_designated_blocks,
    resolve_string_field,
    run_cpp,
)
from ..paths import REPO


def parse_moves() -> dict[str, dict[str, Any]]:
    raw = (REPO / "src/data/moves_info.h").read_text(encoding="utf-8", errors="ignore")
    text = run_cpp(raw)
    shared = collect_shared_strings(text)
    cat_map = {
        "DAMAGE_CATEGORY_PHYSICAL": "physical",
        "DAMAGE_CATEGORY_SPECIAL": "special",
        "DAMAGE_CATEGORY_STATUS": "status",
    }
    out: dict[str, dict[str, Any]] = {}
    for key, body in iter_designated_blocks(text, "MOVE_"):
        if key == "MOVE_NONE":
            continue
        nm = resolve_string_field(extract_field_expr(body, "name"), shared)
        mv_type = eval_symbol_ternary(extract_field_expr(body, "type"), "TYPE_")
        if not nm or not mv_type:
            continue
        desc = resolve_string_field(extract_field_expr(body, "description"), shared)
        cat_sym = eval_symbol_ternary(extract_field_expr(body, "category"), "DAMAGE_CATEGORY_")
        eff_sym = eval_symbol_ternary(extract_field_expr(body, "effect"), "EFFECT_") or "EFFECT_HIT"
        power = eval_int(extract_field_expr(body, "power"), 0)
        acc_expr = extract_field_expr(body, "accuracy")
        acc = eval_int(acc_expr, 100) if acc_expr else 100
        pp = max(1, eval_int(extract_field_expr(body, "pp"), 5))
        priority = eval_int(extract_field_expr(body, "priority"), 0)
        crit_stage = eval_int(extract_field_expr(body, "criticalHitStage"), 0)
        absorb_pct = eval_int(extract_field_expr(body, "absorbPercentage"), 0)
        recoil = eval_int(extract_field_expr(body, "recoil"), 0)
        strike_count = eval_int(extract_field_expr(body, "strikeCount"), 0)
        makes_contact = eval_int(extract_field_expr(body, "makesContact"), 0) != 0
        target = eval_symbol_ternary(extract_field_expr(body, "target"), "TARGET_") or "TARGET_SELECTED"

        nvs_sym = eval_symbol_ternary(extract_field_expr(body, "nonVolatileStatus"), "MOVE_EFFECT_")
        add_eff = ""
        add_chance = 0
        add_self = False
        add_m = re.search(r"\.moveEffect\s*=\s*(MOVE_EFFECT_[A-Z0-9_]+)[\s\S]*?(?:\.chance\s*=\s*([^,\n}]+))?", body)
        if add_m:
            add_eff = add_m.group(1)
            add_chance = eval_int(add_m.group(2), 100) if add_m.group(2) else 100
            snippet = body[add_m.start() : add_m.start() + 260]
            add_self = ".self = 1" in snippet or ".self = TRUE" in snippet

        out[key] = {
            "name": nm,
            "description": desc,
            "type": mv_type,
            "category": cat_map.get(cat_sym, "physical"),
            "effect": eff_sym,
            "power": power,
            "accuracy": acc,
            "pp": pp,
            "priority": priority,
            "critStage": crit_stage,
            "absorbPct": absorb_pct,
            "recoilPct": recoil,
            "strikeCount": strike_count,
            "makesContact": makes_contact,
            "target": target,
            "statusEffect": nvs_sym,
            "additionalEffect": add_eff,
            "additionalChance": add_chance,
            "additionalSelf": add_self,
        }
    return out
