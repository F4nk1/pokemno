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


def _extract_first_brace_block(expr: str) -> str:
    """Returns the contents of the first balanced `{ ... }` block inside `expr`."""
    start = expr.find("{")
    if start == -1:
        return ""
    depth = 0
    in_str = False
    i = start
    n = len(expr)
    while i < n:
        ch = expr[i]
        if in_str:
            if ch == "\\" and i + 1 < n:
                i += 2
                continue
            if ch == '"':
                in_str = False
        else:
            if ch == '"':
                in_str = True
            elif ch == "{":
                depth += 1
            elif ch == "}":
                depth -= 1
                if depth == 0:
                    return expr[start + 1 : i]
        i += 1
    return ""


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
        multi_hit = eval_int(extract_field_expr(body, "multiHit"), 0) != 0
        if multi_hit and eff_sym == "EFFECT_HIT":
            eff_sym = "EFFECT_MULTI_HIT"
        fixed_damage = 0
        arg_expr = extract_field_expr(body, "argument")
        if eff_sym == "EFFECT_FIXED_HP_DAMAGE" and arg_expr:
            fixed_damage = eval_int(extract_field_expr(arg_expr, "fixedDamage"), 0)
        makes_contact = eval_int(extract_field_expr(body, "makesContact"), 0) != 0
        is_powder = eval_int(extract_field_expr(body, "powderMove"), 0) != 0
        self_destruct = eval_int(extract_field_expr(body, "explosion"), 0) != 0 or eff_sym == "EFFECT_EXPLOSION"
        target = eval_symbol_ternary(extract_field_expr(body, "target"), "TARGET_") or "TARGET_SELECTED"

        nvs_sym = eval_symbol_ternary(extract_field_expr(body, "nonVolatileStatus"), "MOVE_EFFECT_")
        add_eff = ""
        add_chance = 0
        add_self = False
        add_expr = extract_field_expr(body, "additionalEffects")
        if add_expr:
            first_block = _extract_first_brace_block(add_expr)
            if first_block:
                add_eff = eval_symbol_ternary(extract_field_expr(first_block, "moveEffect"), "MOVE_EFFECT_")
                if add_eff:
                    chance_expr = extract_field_expr(first_block, "chance")
                    add_chance = eval_int(chance_expr, 100) if chance_expr else 100
                    self_expr = extract_field_expr(first_block, "self")
                    add_self = eval_int(self_expr, 0) != 0 if self_expr else False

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
            "multiHit": multi_hit,
            "fixedDamage": fixed_damage,
            "makesContact": makes_contact,
            "isPowder": is_powder,
            "selfDestruct": self_destruct,
            "target": target,
            "statusEffect": nvs_sym,
            "additionalEffect": add_eff,
            "additionalChance": add_chance,
            "additionalSelf": add_self,
        }
    return out
