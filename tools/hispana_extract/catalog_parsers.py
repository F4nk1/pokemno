"""Parsers for types, abilities, moves, items, natures, and experience curves."""
from __future__ import annotations

import re
from typing import Any

from .cpp_parser import (
    REPO,
    TYPE_CONST_ORDER,
    collect_shared_strings,
    eval_int,
    eval_symbol_ternary,
    extract_c_string,
    extract_field_expr,
    iter_designated_blocks,
    resolve_string_field,
    run_cpp,
)

BALL_MULT_MAP = {
    "BALL_POKE": 1.0,
    "BALL_GREAT": 1.5,
    "BALL_ULTRA": 2.0,
    "BALL_MASTER": 255.0,
    "BALL_SAFARI": 1.5,
    "BALL_NET": 3.5,
    "BALL_DIVE": 3.5,
    "BALL_NEST": 3.0,
    "BALL_REPEAT": 3.5,
    "BALL_TIMER": 4.0,
    "BALL_LUXURY": 1.0,
    "BALL_PREMIER": 1.0,
    "BALL_DUSK": 3.0,
    "BALL_HEAL": 1.0,
    "BALL_QUICK": 5.0,
    "BALL_CHERISH": 1.0,
    "BALL_FAST": 4.0,
    "BALL_LEVEL": 2.0,
    "BALL_LURE": 4.0,
    "BALL_HEAVY": 2.0,
    "BALL_LOVE": 2.0,
    "BALL_FRIEND": 1.0,
    "BALL_MOON": 4.0,
    "BALL_SPORT": 1.5,
    "BALL_DREAM": 4.0,
    "BALL_BEAST": 0.1,
}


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


def parse_item_effects() -> dict[str, dict[str, Any]]:
    """Extracts exact medicine heal/revive/status-cure/PP flags from src/data/pokemon/item_effects.h."""
    raw = (REPO / "src/data/pokemon/item_effects.h").read_text(encoding="utf-8", errors="ignore")
    text = run_cpp(raw)
    out: dict[str, dict[str, Any]] = {}
    pat = re.compile(r"const\s+u8\s+(gItemEffect_[A-Za-z0-9_]+)\s*\[\d*\]\s*=\s*\{([\s\S]*?)\};")
    for m in pat.finditer(text):
        sym, body = m.group(1), m.group(2)
        cure: list[str] = []
        if "ITEM3_STATUS_ALL" in body:
            cure = ["psn", "tox", "brn", "par", "slp", "frz"]
        else:
            if "ITEM3_POISON" in body:
                cure.extend(["psn", "tox"])
            if "ITEM3_BURN" in body:
                cure.append("brn")
            if "ITEM3_FREEZE" in body:
                cure.append("frz")
            if "ITEM3_SLEEP" in body:
                cure.append("slp")
            if "ITEM3_PARALYSIS" in body:
                cure.append("par")
        revive = "ITEM4_REVIVE" in body
        heal_hp_flag = "ITEM4_HEAL_HP" in body
        heal_full = "ITEM6_HEAL_HP_FULL" in body
        heal_half = "ITEM6_HEAL_HP_HALF" in body
        heal_hp = 0
        m6 = re.search(r"\[6\]\s*=\s*([^,\n}]+)", body)
        if m6 and heal_hp_flag and not heal_full and not heal_half:
            heal_hp = eval_int(m6.group(1), 0)
        pp_all = "ITEM4_HEAL_PP_ALL" in body
        pp_one = "ITEM4_HEAL_PP_ONE" in body
        pp_amt = 0
        if pp_all or pp_one:
            m_pp = re.search(r"\[8\]\s*=\s*([^,\n}]+)", body)
            if m_pp:
                pp_amt = 99 if "ITEM6_HEAL_PP_FULL" in m_pp.group(1) else eval_int(m_pp.group(1), 10)
        out[sym] = {
            "healHp": heal_hp,
            "healFull": heal_full,
            "healHalf": heal_half,
            "revive": revive,
            "cureStatus": cure,
            "ppRestore": pp_amt,
            "ppAll": pp_all,
        }
    return out


def parse_items() -> dict[str, dict[str, Any]]:
    raw = (REPO / "src/data/items.h").read_text(encoding="utf-8", errors="ignore")
    text = run_cpp(raw)
    shared = collect_shared_strings(text)
    effects = parse_item_effects()

    out: dict[str, dict[str, Any]] = {}
    for key, body in iter_designated_blocks(text, "ITEM_"):
        if key == "ITEM_NONE":
            continue
        nm = resolve_string_field(extract_field_expr(body, "name"), shared)
        if not nm:
            continue
        desc = resolve_string_field(extract_field_expr(body, "description"), shared)
        price = eval_int(extract_field_expr(body, "price"), 0)
        pocket = eval_symbol_ternary(extract_field_expr(body, "pocket"), "POCKET_") or "POCKET_ITEMS"
        hold_eff = eval_symbol_ternary(extract_field_expr(body, "holdEffect"), "HOLD_EFFECT_")
        hold_param = eval_int(extract_field_expr(body, "holdEffectParam"), 0)
        sort_type = eval_symbol_ternary(extract_field_expr(body, "sortType"), "ITEM_TYPE_")
        battle_usage = eval_symbol_ternary(extract_field_expr(body, "battleUsage"), "EFFECT_ITEM_")
        field_use = extract_field_expr(body, "fieldUseFunc")
        secondary_id = eval_symbol_ternary(extract_field_expr(body, "secondaryId"), "BALL_")
        eff_sym = extract_field_expr(body, "effect").strip()
        icon_sym = extract_field_expr(body, "iconPic").strip()

        is_ball = pocket == "POCKET_POKE_BALLS" or battle_usage == "EFFECT_ITEM_THROW_BALL"
        is_mega_stone = hold_eff == "HOLD_EFFECT_MEGA_STONE" or sort_type == "ITEM_TYPE_MEGA_STONE"
        is_evo_stone = (
            sort_type == "ITEM_TYPE_EVOLUTION_STONE"
            or "EvolutionStone" in field_use
            or eff_sym == "gItemEffect_EvoItem"
        )
        eff_data = effects.get(eff_sym, {})
        heal_hp = eff_data.get("healHp", 0)
        heal_full = bool(eff_data.get("healFull", False))
        heal_half = bool(eff_data.get("healHalf", False))
        revive = bool(eff_data.get("revive", False))
        cure_status = eff_data.get("cureStatus", [])
        pp_restore = eff_data.get("ppRestore", 0)

        is_tm_hm = pocket == "POCKET_TM_HM" or key.startswith("ITEM_TM") or key.startswith("ITEM_HM")
        is_rod = key in ("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD")
        is_bike = key in ("ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")
        is_medicine = bool(heal_hp > 0 or heal_full or heal_half or revive or cure_status or pp_restore > 0)
        usable_in_battle = is_ball or (is_medicine and battle_usage != "")
        usable_overworld = is_medicine or is_evo_stone or is_tm_hm or is_rod or is_bike
        equippable = (
            not is_ball
            and pocket not in ("POCKET_KEY_ITEMS", "POCKET_TM_HM")
            and (hold_eff != "" or is_mega_stone or is_evo_stone or pocket == "POCKET_BERRIES")
        )
        category = (
            "ball" if is_ball
            else "tm" if is_tm_hm
            else "mega_stone" if is_mega_stone
            else "evo_stone" if is_evo_stone
            else "medicine" if is_medicine
            else "berries" if pocket == "POCKET_BERRIES"
            else "held" if equippable
            else "key" if pocket == "POCKET_KEY_ITEMS"
            else "other"
        )

        out[key] = {
            "name": nm,
            "description": desc,
            "price": price,
            "pocket": pocket,
            "category": category,
            "isBall": is_ball,
            "ballId": secondary_id,
            "ballMult": BALL_MULT_MAP.get(secondary_id, 1.0) if is_ball else 0.0,
            "isMegaStone": is_mega_stone,
            "isEvoStone": is_evo_stone,
            "healHp": heal_hp,
            "healFull": heal_full,
            "healHalf": heal_half,
            "revive": revive,
            "cureStatus": cure_status,
            "ppRestore": pp_restore,
            "holdEffect": hold_eff,
            "holdEffectParam": hold_param,
            "usableInBattle": usable_in_battle,
            "usableOverworld": usable_overworld,
            "equippable": equippable,
            "iconPic": icon_sym,
        }
    return out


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
    """Computes exact 6 official experience tables directly matching src/data/pokemon/experience_tables.h."""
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
