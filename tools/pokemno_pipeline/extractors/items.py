"""Extractor for items catalog, medicine effects, Poké Ball multipliers, and held effects."""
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

BATTLE_STAT_BOOST_MAP: dict[str, tuple[str, int]] = {
    "ITEM_X_ATTACK": ("atk", 2),
    "ITEM_X_DEFENSE": ("def", 2),
    "ITEM_X_SP_ATK": ("spAtk", 2),
    "ITEM_X_SP_DEF": ("spDef", 2),
    "ITEM_X_SPEED": ("spd", 2),
    "ITEM_X_ACCURACY": ("acc", 2),
    "ITEM_DIRE_HIT": ("crit", 1),
    "ITEM_GUARD_SPEC": ("guard", 1),
}

PP_RESTORE_MAP: dict[str, tuple[int, bool]] = {
    "ITEM_ETHER": (10, False),
    "ITEM_MAX_ETHER": (99, False),
    "ITEM_ELIXIR": (10, True),
    "ITEM_MAX_ELIXIR": (99, True),
    "ITEM_LEPPA_BERRY": (10, False),
}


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
        secondary_expr = extract_field_expr(body, "secondaryId")
        secondary_id = eval_symbol_ternary(secondary_expr, "BALL_")
        hold_type = eval_symbol_ternary(secondary_expr, "TYPE_") if hold_eff in ("HOLD_EFFECT_TYPE_POWER", "HOLD_EFFECT_PLATE") else ""
        eff_sym = extract_field_expr(body, "effect").strip()
        icon_sym = extract_field_expr(body, "iconPic").strip()
        icon_pal_sym = extract_field_expr(body, "iconPalette").strip()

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
        pp_all = bool(eff_data.get("ppAll", False))
        if key in PP_RESTORE_MAP:
            pp_restore, pp_all = PP_RESTORE_MAP[key]

        battle_stat_boost, battle_stat_stages = BATTLE_STAT_BOOST_MAP.get(key, ("", 0))
        is_battle_stat = bool(battle_stat_boost)
        is_overworld_only = key in ("ITEM_RARE_CANDY", "ITEM_HP_UP", "ITEM_PROTEIN", "ITEM_IRON", "ITEM_CARBOS", "ITEM_CALCIUM", "ITEM_ZINC")

        is_tm_hm = pocket == "POCKET_TM_HM" or key.startswith("ITEM_TM") or key.startswith("ITEM_HM")
        is_rod = key in ("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD")
        is_bike = key in ("ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")
        is_repel = key in ("ITEM_REPEL", "ITEM_SUPER_REPEL", "ITEM_MAX_REPEL")
        is_medicine = bool(heal_hp > 0 or heal_full or heal_half or revive or cure_status or (pp_restore > 0 and pocket != "POCKET_BERRIES"))
        usable_in_battle = (not is_overworld_only) and (is_ball or is_battle_stat or (pp_restore > 0) or (is_medicine and battle_usage != ""))
        usable_overworld = is_medicine or is_evo_stone or is_tm_hm or is_rod or is_bike or is_repel
        equippable = (
            not is_ball
            and not is_battle_stat
            and pocket not in ("POCKET_KEY_ITEMS", "POCKET_TM_HM")
            and (hold_eff != "" or is_mega_stone or is_evo_stone or pocket == "POCKET_BERRIES")
        )
        category = (
            "ball" if is_ball
            else "tm" if is_tm_hm
            else "mega_stone" if is_mega_stone
            else "evo_stone" if is_evo_stone
            else "battle_stat" if is_battle_stat
            else "berries" if pocket == "POCKET_BERRIES"
            else "medicine" if is_medicine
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
            "ppAll": pp_all,
            "battleStatBoost": battle_stat_boost,
            "battleStatStages": battle_stat_stages,
            "holdEffect": hold_eff,
            "holdEffectParam": hold_param,
            "holdType": hold_type,
            "usableInBattle": usable_in_battle,
            "usableOverworld": usable_overworld,
            "equippable": equippable,
            "iconPic": icon_sym,
            "iconPalette": icon_pal_sym,
        }
    return out
