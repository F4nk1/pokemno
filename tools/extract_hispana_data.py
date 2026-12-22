#!/usr/bin/env python3
"""Data-driven compiler extracting 100% authentic Spanish Pokémon Gen 1–9 + Mega + Hoenn data
directly from vendor/Pokeemerald-Base-Hispana into backend/data/*.json using the real C
preprocessor (`cpp -P`) so ZERO species, ZERO moves, ZERO ternaries, and ZERO shared strings
are dropped.
"""
from __future__ import annotations

import json
import re
import subprocess
import tempfile
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parent.parent
REPO = ROOT / "vendor/Pokeemerald-Base-Hispana"
OUT = ROOT / "backend/data"

TYPE_CONST_ORDER = [
    "TYPE_NONE", "TYPE_NORMAL", "TYPE_FIGHTING", "TYPE_FLYING", "TYPE_POISON",
    "TYPE_GROUND", "TYPE_ROCK", "TYPE_BUG", "TYPE_GHOST", "TYPE_STEEL",
    "TYPE_MYSTERY", "TYPE_FIRE", "TYPE_WATER", "TYPE_GRASS", "TYPE_ELECTRIC",
    "TYPE_PSYCHIC", "TYPE_ICE", "TYPE_DRAGON", "TYPE_DARK", "TYPE_FAIRY", "TYPE_STELLAR",
]

# Modern Gen 9 configuration preamble for `cpp -P` so all conditional stats/types/prices/effects evaluate cleanly.
CPP_PREAMBLE = """
#define GEN_1 1
#define GEN_2 2
#define GEN_3 3
#define GEN_4 4
#define GEN_5 5
#define GEN_6 6
#define GEN_7 7
#define GEN_8 8
#define GEN_9 9
#define GEN_LATEST GEN_9

#define TRUE 1
#define FALSE 0
#define NULL 0

#define P_GEN_4_POKEMON TRUE
#define P_GEN_5_POKEMON TRUE
#define P_GEN_6_POKEMON TRUE
#define P_GEN_7_POKEMON TRUE
#define P_GEN_8_POKEMON TRUE
#define P_GEN_9_POKEMON TRUE
#define P_MEGA_EVOLUTIONS TRUE
#define P_PRIMAL_REVERSIONS TRUE
#define P_ALOLAN_FORMS TRUE
#define P_GALARIAN_FORMS TRUE
#define P_HISUIAN_FORMS TRUE
#define P_PALDEAN_FORMS TRUE
#define P_NEW_EVOS_REGIONAL_FORMS TRUE
#define P_UPDATED_TYPES GEN_9
#define P_UPDATED_STATS GEN_9
#define P_UPDATED_ABILITIES GEN_9
#define P_UPDATED_EGG_GROUPS GEN_9
#define P_UPDATED_FRIENDSHIP GEN_9
#define P_UPDATED_EXP_YIELDS GEN_9
#define P_UPDATED_CATCH_RATES GEN_9
#define P_UPDATED_EV_YIELDS GEN_9
#define P_FOOTPRINTS FALSE
#define P_GENDER_DIFFERENCES FALSE
#define P_CUSTOM_GENDER_DIFF_ICONS FALSE
#define P_CRIES_ENABLED FALSE
#define P_SUMMARY_SCREEN_EXPAND_FRIENDLY FALSE
#define P_FAMILY_BULBASAUR TRUE
#define P_FAMILY_CHARMANDER TRUE
#define P_FAMILY_SQUIRTLE TRUE

#define B_UPDATED_TYPE_MATCHUPS GEN_9
#define B_UPDATED_MOVE_TYPES GEN_9
#define B_UPDATED_MOVE_DATA GEN_9
#define B_UPDATED_MOVE_FLAGS GEN_9
#define B_UPDATED_MOVE_CATEGORIES GEN_9
#define B_PHYSICAL_SPECIAL_SPLIT GEN_9
#define B_CRIT_CHANCE GEN_9
#define B_CRIT_MULTIPLIER GEN_9
#define B_BINDING_TURNS GEN_9
#define B_SKIP_RECHARGE GEN_9
#define B_X_ITEMS_BUFF GEN_9
#define B_WEATHER_TURNS GEN_9
#define B_STATUS_EFFECTS GEN_9
#define B_PARALYSIS_SPEED GEN_9
#define B_BURN_DAMAGE GEN_9
#define B_CONFUSION_SELF_DMG_CHANCE GEN_9
#define B_SLEEP_TURNS GEN_9
#define B_RECOIL_IF_MISS_DMG GEN_9
#define B_DEFOG_EFFECT_CLEARING GEN_9
#define B_SOUND_SUBSTITUTE GEN_9
#define B_EXPANDED_MOVE_DATA TRUE

#define I_PRICE GEN_9
#define I_HEALTH_RECOVERY GEN_9
#define I_SELL_VALUE_FRACTION GEN_9
#define I_GEM_BOOST_POWER GEN_9
#define I_TYPE_BOOST_POWER GEN_9
#define I_POWER_ITEM_BOOST GEN_9
#define I_USE_EVO_HELD_ITEMS_FROM_BAG TRUE
#define I_SITRUS_BERRY_HEAL GEN_9
#define I_ORAN_BERRY_HEAL GEN_9

#define OW_POKEMON_OBJECT_EVENTS FALSE
#define OW_GFX_COMPRESS FALSE
#define TUTORIAL_ICONOS_DE_TIPOS FALSE
#define IS_FRLG FALSE

#define MON_TYPES(t1, ...) MON_TYPES_LIST(t1, ##__VA_ARGS__)
#define MON_EGG_GROUPS(...) MON_EGG_GROUPS_LIST(__VA_ARGS__)
#define EVOLUTION(...) EVOLUTION_LIST(__VA_ARGS__)
#define CONDITIONS(...) CONDITIONS_LIST(__VA_ARGS__)
#define PERCENT_FEMALE(p) (((p) * 255) / 100)
#define MON_MALE 0
#define MON_FEMALE 254
#define MON_GENDERLESS 255
#define ITEM_NAME(s) COMPOUND_STRING(s)
#define ITEM_PLURAL_NAME(s) COMPOUND_STRING(s)
#define COMPOUND_STRING_SIZE_LIMIT(s, n) COMPOUND_STRING(s)
#define min(a, b) ((a) < (b) ? (a) : (b))
#define max(a, b) ((a) > (b) ? (a) : (b))
"""


def _strip_includes(text: str) -> str:
    return re.sub(r"^\s*#include\s+.*$", "", text, flags=re.MULTILINE)


def run_cpp(source_text: str, extra_defs: str = "") -> str:
    """Runs `cpp -P -w` over C data header text with modern Gen 9 config macros."""
    cleaned = _strip_includes(source_text)
    full = CPP_PREAMBLE + "\n" + extra_defs + "\n" + cleaned
    with tempfile.NamedTemporaryFile("w", suffix=".c", encoding="utf-8", delete=True) as tf:
        tf.write(full)
        tf.flush()
        proc = subprocess.run(
            ["cpp", "-P", "-w", "-traditional-cpp" if False else "-nostdinc", tf.name],
            capture_output=True,
            text=True,
            check=False,
        )
        if proc.returncode != 0 and not proc.stdout:
            raise RuntimeError(f"cpp failed: {proc.stderr[:500]}")
        return proc.stdout


def _extract_c_string(expr: str) -> str:
    parts = re.findall(r'"((?:[^"\\]|\\.)*)"', expr)
    if not parts:
        return ""
    s = "".join(parts)
    s = (
        s.replace("\\n", " ")
        .replace("\\p", " ")
        .replace("\\l", " ")
        .replace('\\"', '"')
        .replace("\\\\", "\\")
    )
    return re.sub(r"\s+", " ", s).strip()


def _eval_int(expr: str, default: int = 0) -> int:
    """Evaluates integer/ternary/arithmetic C expressions after cpp expansion."""
    e = expr.strip()
    if not e:
        return default
    # Handle C ternary `cond ? a : b` recursively
    # Replace C operators with Python equivalents after verifying safe tokens
    safe = e
    safe = safe.replace("&&", " and ").replace("||", " or ")
    # Remove C integer suffixes like 100u, 20L
    safe = re.sub(r"\b(\d+)[uUlL]+\b", r"\1", safe)

    def eval_ternary(s: str) -> int | None:
        s = s.strip()
        while s.startswith("(") and s.endswith(")"):
            # check matching parens
            depth = 0
            balanced = True
            for i, ch in enumerate(s):
                if ch == "(":
                    depth += 1
                elif ch == ")":
                    depth -= 1
                    if depth == 0 and i < len(s) - 1:
                        balanced = False
                        break
            if balanced:
                s = s[1:-1].strip()
            else:
                break
        # Find top-level '?' and matching ':'
        depth = 0
        q_pos = -1
        for i, ch in enumerate(s):
            if ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
            elif ch == "?" and depth == 0:
                q_pos = i
                break
        if q_pos != -1:
            depth = 0
            nested_q = 0
            c_pos = -1
            for i in range(q_pos + 1, len(s)):
                ch = s[i]
                if ch == "(":
                    depth += 1
                elif ch == ")":
                    depth -= 1
                elif ch == "?" and depth == 0:
                    nested_q += 1
                elif ch == ":" and depth == 0:
                    if nested_q == 0:
                        c_pos = i
                        break
                    nested_q -= 1
            if c_pos != -1:
                cond_val = eval_ternary(s[:q_pos])
                if cond_val is None:
                    return eval_ternary(s[q_pos + 1 : c_pos])
                return eval_ternary(s[q_pos + 1 : c_pos] if cond_val else s[c_pos + 1 :])
        # Only allow pure numeric/comparison/arithmetic python expression
        if re.fullmatch(r"[\d\s+\-*/%()<>!=&|^~andor]+", s):
            try:
                py_expr = s.replace("/", "//")
                val = eval(py_expr, {"__builtins__": {}}, {})
                return int(val)
            except Exception:
                pass
        return None

    res = eval_ternary(safe)
    if res is not None:
        return res
    m = re.search(r"-?\d+", e)
    return int(m.group(0)) if m else default


def _eval_symbol_ternary(expr: str, prefix: str) -> str:
    """Evaluates C ternary choosing a constant like TYPE_FIGHTING / DAMAGE_CATEGORY_PHYSICAL."""
    s = expr.strip()
    # Direct match first
    m_dir = re.fullmatch(rf"({prefix}[A-Z0-9_]+)", s)
    if m_dir:
        return m_dir.group(1)
    # Strip outer parens
    while s.startswith("(") and s.endswith(")"):
        depth = 0
        ok = True
        for i, ch in enumerate(s):
            if ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
                if depth == 0 and i < len(s) - 1:
                    ok = False
                    break
        if ok:
            s = s[1:-1].strip()
        else:
            break
    # Top-level ternary
    depth = 0
    q_pos = -1
    for i, ch in enumerate(s):
        if ch == "(":
            depth += 1
        elif ch == ")":
            depth -= 1
        elif ch == "?" and depth == 0:
            q_pos = i
            break
    if q_pos != -1:
        depth = 0
        nested_q = 0
        c_pos = -1
        for i in range(q_pos + 1, len(s)):
            ch = s[i]
            if ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
            elif ch == "?" and depth == 0:
                nested_q += 1
            elif ch == ":" and depth == 0:
                if nested_q == 0:
                    c_pos = i
                    break
                nested_q -= 1
        if c_pos != -1:
            cond = _eval_int(s[:q_pos], 1)
            branch = s[q_pos + 1 : c_pos] if cond else s[c_pos + 1 :]
            return _eval_symbol_ternary(branch, prefix)
    m = re.search(rf"({prefix}[A-Z0-9_]+)", s)
    return m.group(1) if m else ""


def _iter_designated_blocks(text: str, prefix: str) -> list[tuple[str, str]]:
    """Parses `[PREFIX_FOO] = { ... }` blocks accurately using brace depth (ignoring strings)."""
    out: list[tuple[str, str]] = []
    pat = re.compile(rf"\[({prefix}[A-Z0-9_]+)\]\s*=\s*\{{")
    pos = 0
    n = len(text)
    while True:
        m = pat.search(text, pos)
        if not m:
            break
        key = m.group(1)
        start = m.end()
        depth = 1
        i = start
        in_str = False
        while i < n and depth > 0:
            ch = text[i]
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
            i += 1
        out.append((key, text[start : i - 1]))
        pos = i
    return out


def _collect_shared_strings(text: str) -> dict[str, str]:
    """Collects `static const u8 sFooDesc[] = _(...);` shared string constants after cpp."""
    out: dict[str, str] = {}
    pat = re.compile(r"(?:static\s+)?const\s+u8\s+([A-Za-z0-9_]+)\[\]\s*=\s*(?:COMPOUND_STRING|_)\(([\s\S]*?)\)\s*;")
    for m in pat.finditer(text):
        out[m.group(1)] = _extract_c_string(m.group(2))
    return out


def _extract_field_expr(body: str, field: str) -> str:
    """Extracts the full RHS expression of `.field = ...` up to the top-level comma."""
    m = re.search(rf"\.{re.escape(field)}\s*=\s*", body)
    if not m:
        return ""
    i = m.end()
    n = len(body)
    depth_p = 0
    depth_b = 0
    in_str = False
    while i < n:
        ch = body[i]
        if in_str:
            if ch == "\\" and i + 1 < n:
                i += 2
                continue
            if ch == '"':
                in_str = False
        else:
            if ch == '"':
                in_str = True
            elif ch == "(":
                depth_p += 1
            elif ch == ")":
                depth_p -= 1
            elif ch == "{":
                depth_b += 1
            elif ch == "}":
                if depth_b == 0:
                    break
                depth_b -= 1
            elif ch == "," and depth_p == 0 and depth_b == 0:
                break
        i += 1
    return body[m.end() : i].strip()


def _resolve_string_field(expr: str, shared: dict[str, str]) -> str:
    if not expr:
        return ""
    if '"' in expr:
        return _extract_c_string(expr)
    ident = expr.strip()
    if ident in shared:
        return shared[ident]
    # Handle ternary pointing to shared strings
    for tok in re.findall(r"\b[sg][A-Za-z0-9_]+\b", expr):
        if tok in shared:
            return shared[tok]
    return ""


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
                # Evaluate ternary UQ_4_12(x)
                xm = re.search(r"UQ_4_12\(([0-9.]+)\)", cell)
                if "?" in cell:
                    q = cell.find("?")
                    c = cell.find(":", q)
                    cond = _eval_int(cell[:q], 1)
                    branch = cell[q + 1 : c] if cond else cell[c + 1 :]
                    xm = re.search(r"UQ_4_12\(([0-9.]+)\)", branch)
                val = float(xm.group(1)) if xm else 1.0
                if val != 1.0:
                    row[dfn] = val
            matrix[atk] = row

    names: dict[str, str] = {}
    for key, body in _iter_designated_blocks(text, "TYPE_"):
        nm = _extract_field_expr(body, "name")
        if nm:
            names[key] = _extract_c_string(nm)
    return {"names": names, "chart": matrix}


def parse_abilities() -> dict[str, dict[str, str]]:
    raw = (REPO / "src/data/abilities.h").read_text(encoding="utf-8", errors="ignore")
    text = run_cpp(raw)
    shared = _collect_shared_strings(text)
    out: dict[str, dict[str, str]] = {}
    for key, body in _iter_designated_blocks(text, "ABILITY_"):
        if key == "ABILITY_NONE":
            continue
        nm = _resolve_string_field(_extract_field_expr(body, "name"), shared) or key
        desc = _resolve_string_field(_extract_field_expr(body, "description"), shared)
        out[key] = {"name": nm, "description": desc}
    return out


def parse_moves() -> dict[str, dict[str, Any]]:
    raw = (REPO / "src/data/moves_info.h").read_text(encoding="utf-8", errors="ignore")
    text = run_cpp(raw)
    shared = _collect_shared_strings(text)
    cat_map = {
        "DAMAGE_CATEGORY_PHYSICAL": "physical",
        "DAMAGE_CATEGORY_SPECIAL": "special",
        "DAMAGE_CATEGORY_STATUS": "status",
    }
    out: dict[str, dict[str, Any]] = {}
    for key, body in _iter_designated_blocks(text, "MOVE_"):
        if key == "MOVE_NONE":
            continue
        nm = _resolve_string_field(_extract_field_expr(body, "name"), shared)
        mv_type = _eval_symbol_ternary(_extract_field_expr(body, "type"), "TYPE_")
        if not nm or not mv_type:
            continue
        desc = _resolve_string_field(_extract_field_expr(body, "description"), shared)
        cat_sym = _eval_symbol_ternary(_extract_field_expr(body, "category"), "DAMAGE_CATEGORY_")
        eff_sym = _eval_symbol_ternary(_extract_field_expr(body, "effect"), "EFFECT_") or "EFFECT_HIT"
        power = _eval_int(_extract_field_expr(body, "power"), 0)
        acc_expr = _extract_field_expr(body, "accuracy")
        acc = _eval_int(acc_expr, 100) if acc_expr else 100
        pp = max(1, _eval_int(_extract_field_expr(body, "pp"), 5))
        priority = _eval_int(_extract_field_expr(body, "priority"), 0)
        crit_stage = _eval_int(_extract_field_expr(body, "criticalHitStage"), 0)
        absorb_pct = _eval_int(_extract_field_expr(body, "absorbPercentage"), 0)
        recoil = _eval_int(_extract_field_expr(body, "recoil"), 0)
        strike_count = _eval_int(_extract_field_expr(body, "strikeCount"), 0)
        makes_contact = _eval_int(_extract_field_expr(body, "makesContact"), 0) != 0
        target = _eval_symbol_ternary(_extract_field_expr(body, "target"), "TARGET_") or "TARGET_SELECTED"

        nvs_sym = _eval_symbol_ternary(_extract_field_expr(body, "nonVolatileStatus"), "MOVE_EFFECT_")
        add_eff = ""
        add_chance = 0
        add_self = False
        add_m = re.search(r"\.moveEffect\s*=\s*(MOVE_EFFECT_[A-Z0-9_]+)[\s\S]*?(?:\.chance\s*=\s*([^,\n}]+))?", body)
        if add_m:
            add_eff = add_m.group(1)
            add_chance = _eval_int(add_m.group(2), 100) if add_m.group(2) else 100
            add_self = ".self = 1" in body[add_m.start() : add_m.start() + 260] or ".self = TRUE" in body[add_m.start() : add_m.start() + 260]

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
            heal_hp = _eval_int(m6.group(1), 0)
        pp_all = "ITEM4_HEAL_PP_ALL" in body
        pp_one = "ITEM4_HEAL_PP_ONE" in body
        pp_amt = 0
        if pp_all or pp_one:
            m_pp = re.search(r"\[8\]\s*=\s*([^,\n}]+)", body)
            if m_pp:
                pp_amt = 99 if "ITEM6_HEAL_PP_FULL" in m_pp.group(1) else _eval_int(m_pp.group(1), 10)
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
    shared = _collect_shared_strings(text)
    effects = parse_item_effects()

    ball_mult_map = {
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

    out: dict[str, dict[str, Any]] = {}
    for key, body in _iter_designated_blocks(text, "ITEM_"):
        if key == "ITEM_NONE":
            continue
        nm = _resolve_string_field(_extract_field_expr(body, "name"), shared)
        if not nm:
            continue
        desc = _resolve_string_field(_extract_field_expr(body, "description"), shared)
        price = _eval_int(_extract_field_expr(body, "price"), 0)
        pocket = _eval_symbol_ternary(_extract_field_expr(body, "pocket"), "POCKET_") or "POCKET_ITEMS"
        hold_eff = _eval_symbol_ternary(_extract_field_expr(body, "holdEffect"), "HOLD_EFFECT_")
        hold_param = _eval_int(_extract_field_expr(body, "holdEffectParam"), 0)
        sort_type = _eval_symbol_ternary(_extract_field_expr(body, "sortType"), "ITEM_TYPE_")
        battle_usage = _eval_symbol_ternary(_extract_field_expr(body, "battleUsage"), "EFFECT_ITEM_")
        field_use = _extract_field_expr(body, "fieldUseFunc")
        secondary_id = _eval_symbol_ternary(_extract_field_expr(body, "secondaryId"), "BALL_")
        eff_sym = _extract_field_expr(body, "effect").strip()
        icon_sym = _extract_field_expr(body, "iconPic").strip()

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
            "ballMult": ball_mult_map.get(secondary_id, 1.0) if is_ball else 0.0,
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
    for key, body in _iter_designated_blocks(m.group(1), "NATURE_"):
        nm = _extract_c_string(_extract_field_expr(body, "name"))
        up = stat_map.get(_extract_field_expr(body, "statUp").strip(), "")
        dn = stat_map.get(_extract_field_expr(body, "statDown").strip(), "")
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
    out: dict[str, list[int]] = {}
    for k, fn in curves.items():
        tbl = [0, 0] + [fn(lv) for lv in range(2, 101)]
        out[k] = tbl
    return out


def _species_enabled_defs() -> str:
    p = REPO / "include/config/species_enabled.h"
    if not p.exists():
        return ""
    return _strip_includes(p.read_text(encoding="utf-8", errors="ignore")) + "\n"


def parse_mega_forms() -> dict[str, list[dict[str, str]]]:
    fc_path = REPO / "src/data/pokemon/form_change_tables.h"
    if not fc_path.exists():
        return {}
    text = run_cpp(fc_path.read_text(encoding="utf-8", errors="ignore"), extra_defs=_species_enabled_defs())
    out: dict[str, list[dict[str, str]]] = {}
    pat = re.compile(r"static const struct FormChange\s+(s[A-Za-z0-9_]+FormChangeTable)\[\]\s*=\s*\{([\s\S]*?)\};")
    for m in pat.finditer(text):
        sym, body = m.group(1), m.group(2)
        entries = []
        for em in re.finditer(
            r"FORM_CHANGE_BATTLE_MEGA_EVOLUTION_ITEM\s*,\s*(SPECIES_[A-Z0-9_]+)\s*,\s*(ITEM_[A-Z0-9_]+)",
            body,
        ):
            entries.append({"formConst": em.group(1), "stoneItem": em.group(2)})
        if entries:
            out[sym] = entries
    return out


def parse_level_up_learnsets() -> dict[str, list[dict[str, Any]]]:
    out: dict[str, list[dict[str, Any]]] = {}
    sp_defs = _species_enabled_defs()
    for p in sorted((REPO / "src/data/pokemon/level_up_learnsets").glob("gen_*.h")):
        text = run_cpp(p.read_text(encoding="utf-8", errors="ignore"), extra_defs=sp_defs)
        for m in re.finditer(
            r"static const struct LevelUpMove\s+(s[A-Za-z0-9_]+LevelUpLearnset)\[\]\s*=\s*\{([\s\S]*?)\};",
            text,
        ):
            sym, body = m.group(1), m.group(2)
            moves = []
            for mm in re.finditer(r"LEVEL_UP_MOVE\(\s*(\d+)\s*,\s*(MOVE_[A-Z0-9_]+)\s*\)", body):
                moves.append({"level": int(mm.group(1)), "move": mm.group(2)})
            if moves:
                out[sym] = moves
    return out


def _build_nat_dex_map() -> dict[str, int]:
    pokedex_text = (REPO / "include/constants/pokedex.h").read_text(encoding="utf-8", errors="ignore")
    nat_dex: dict[str, int] = {}
    cur = 0
    in_enum = False
    for raw in pokedex_text.splitlines():
        s = raw.strip().split("//")[0].strip().rstrip(",")
        if s.startswith("enum") and not in_enum:
            in_enum = True
            continue
        if not in_enum:
            continue
        if s.startswith("};"):
            break
        if not s.startswith("NATIONAL_DEX_"):
            continue
        if "=" in s:
            k, v = [x.strip() for x in s.split("=", 1)]
            if not v.isdigit():
                continue
            cur = int(v)
            nat_dex[k] = cur
        else:
            nat_dex[s] = cur
        cur += 1
    return nat_dex


def parse_species(
    mega_tables: dict[str, list[dict[str, str]]],
    learnsets: dict[str, list[dict[str, Any]]],
) -> list[dict[str, Any]]:
    nat_dex = _build_nat_dex_map()
    raw_species: dict[str, dict[str, Any]] = {}
    evolves_from: dict[str, str] = {}

    # Shared helper macros from species_info.h (like DEFAULT, FAMILY flags)
    # Also scan all #ifdef P_FAMILY_* across gen_1..gen_9 and enable them all in cpp!
    all_family_flags: set[str] = set()
    gen_texts: list[tuple[int, str]] = []
    for gen_num in range(1, 10):
        path = REPO / f"src/data/pokemon/species_info/gen_{gen_num}_families.h"
        if not path.exists():
            continue
        raw = path.read_text(encoding="utf-8", errors="ignore")
        all_family_flags.update(re.findall(r"\b(P_FAMILY_[A-Z0-9_]+)\b", raw))
        gen_texts.append((gen_num, raw))

    extra_defs = _species_enabled_defs() + "\n".join(f"#define {f} TRUE" for f in sorted(all_family_flags))
    extra_defs += """
#define DEFAULT(val, ...) __VA_OPT__(__VA_ARGS__)
#define DEFAULT_2(val, ...)
#define OVERWORLD(...)
#define OVERWORLD_FEMALE(...)
#define OVERWORLD_PAL(...)
#define OVERWORLD_PAL_FEMALE(...)
#define FOOTPRINT(x)
#define SHADOW(...)
#define NO_SHADOW
#define ANIM_FRAMES(...) 0
"""

    for gen_num, raw in gen_texts:
        text = run_cpp(raw, extra_defs=extra_defs)
        for sym, body in _iter_designated_blocks(text, "SPECIES_"):
            nd_sym = _eval_symbol_ternary(_extract_field_expr(body, "natDexNum"), "NATIONAL_DEX_")
            dex_id = nat_dex.get(nd_sym, 0)
            if dex_id < 1 or dex_id > 1025:
                continue

            hp_e = _extract_field_expr(body, "baseHP")
            atk_e = _extract_field_expr(body, "baseAttack")
            def_e = _extract_field_expr(body, "baseDefense")
            spd_e = _extract_field_expr(body, "baseSpeed")
            spa_e = _extract_field_expr(body, "baseSpAttack")
            spdf_e = _extract_field_expr(body, "baseSpDefense")
            ty_e = _extract_field_expr(body, "types")
            if not (hp_e and atk_e and def_e and spd_e and spa_e and spdf_e and ty_e):
                continue

            hp = _eval_int(hp_e, 50)
            atk = _eval_int(atk_e, 50)
            dfn = _eval_int(def_e, 50)
            spd = _eval_int(spd_e, 50)
            spa = _eval_int(spa_e, 50)
            spdf = _eval_int(spdf_e, 50)

            # Evaluate types (may contain ternary MON_TYPES_LIST(...))
            types_src = ty_e
            if "?" in types_src:
                q = types_src.find("?")
                c = types_src.find(":", q)
                cond = _eval_int(types_src[:q], 1)
                types_src = types_src[q + 1 : c] if cond else types_src[c + 1 :]
            types = []
            for t in re.findall(r"TYPE_[A-Z_]+", types_src):
                if t not in types and t != "TYPE_NONE":
                    types.append(t)
            if not types:
                continue

            nm_e = _extract_field_expr(body, "speciesName")
            name = _extract_c_string(nm_e) if nm_e else sym.removeprefix("SPECIES_").title()

            ab_e = _extract_field_expr(body, "abilities")
            abilities_raw = []
            if ab_e:
                inner = ab_e.strip().lstrip("{").rstrip("}")
                for part in inner.split(","):
                    ab = _eval_symbol_ternary(part, "ABILITY_")
                    if ab and ab != "ABILITY_NONE":
                        abilities_raw.append(ab)
            # Deduplicate preserving order
            abilities: list[str] = []
            for a in abilities_raw:
                if a not in abilities:
                    abilities.append(a)

            growth_rate = _eval_symbol_ternary(_extract_field_expr(body, "growthRate"), "GROWTH_") or "GROWTH_MEDIUM_FAST"
            gender_ratio = _eval_int(_extract_field_expr(body, "genderRatio"), 127)
            ev_yield = {
                "hp": _eval_int(_extract_field_expr(body, "evYield_HP"), 0),
                "atk": _eval_int(_extract_field_expr(body, "evYield_Attack"), 0),
                "def": _eval_int(_extract_field_expr(body, "evYield_Defense"), 0),
                "spAtk": _eval_int(_extract_field_expr(body, "evYield_SpAttack"), 0),
                "spDef": _eval_int(_extract_field_expr(body, "evYield_SpDefense"), 0),
                "spd": _eval_int(_extract_field_expr(body, "evYield_Speed"), 0),
            }

            evos: list[str] = []
            evo_details: list[dict[str, Any]] = []
            evo_e = _extract_field_expr(body, "evolutions")
            if evo_e:
                # Split balanced top-level `{ ... }` blocks inside EVOLUTION(...)
                inner_e = evo_e
                m_ev_call = re.search(r"EVOLUTION(?:_LIST)?\s*\(([\s\S]*)\)", evo_e)
                if m_ev_call:
                    inner_e = m_ev_call.group(1)
                blocks: list[str] = []
                depth, start_b = 0, -1
                for idx_c, ch_c in enumerate(inner_e):
                    if ch_c == "{":
                        if depth == 0:
                            start_b = idx_c
                        depth += 1
                    elif ch_c == "}":
                        depth -= 1
                        if depth == 0 and start_b >= 0:
                            blocks.append(inner_e[start_b : idx_c + 1])
                            start_b = -1
                for blk in blocks:
                    em = re.match(r"\{\s*(EVO_[A-Z0-9_]+)\s*,\s*([^,{}]+)\s*,\s*(SPECIES_[A-Z0-9_]+)([\s\S]*)\}", blk)
                    if not em:
                        continue
                    method = em.group(1)
                    param_raw = em.group(2).strip()
                    target_const = em.group(3)
                    tail = em.group(4)
                    conds: dict[str, Any] = {}
                    m_gen = re.search(r"IF_GENDER\s*,\s*([A-Za-z0-9_]+)", tail)
                    if m_gen:
                        gv = m_gen.group(1)
                        if gv in ("MON_FEMALE", "254"):
                            conds["gender"] = "female"
                        elif gv in ("MON_MALE", "0"):
                            conds["gender"] = "male"
                    if "IF_MIN_FRIENDSHIP" in tail:
                        conds["minFriendship"] = 160
                    if "IF_TIME" in tail:
                        if "TIME_NIGHT" in tail or "IF_TIME, 3" in tail or "IF_TIME, 0" in tail:
                            conds["timeOfDay"] = "night"
                        else:
                            conds["timeOfDay"] = "day"
                    m_km = re.search(r"IF_KNOWS_MOVE\s*,\s*(MOVE_[A-Z0-9_]+)", tail)
                    if m_km:
                        conds["move"] = m_km.group(1)
                    m_hi = re.search(r"IF_HOLD_ITEM\s*,\s*(ITEM_[A-Z0-9_]+)", tail)
                    if m_hi:
                        conds["heldItem"] = m_hi.group(1)
                    evo_details.append({"method": method, "param": param_raw, "targetConst": target_const, "conds": conds})
                    if target_const not in evos:
                        evos.append(target_const)
                for target in evos:
                    evolves_from.setdefault(target, sym)

            is_legend = any(
                _eval_int(_extract_field_expr(body, fl), 0) != 0
                for fl in (
                    "isLegendary",
                    "isSubLegendary",
                    "isRestrictedLegendary",
                    "isMythical",
                    "isUltraBeast",
                    "isParadox",
                    "isFrontierBanned",
                )
            )
            is_mega = sym.endswith("_MEGA") or "_MEGA_" in sym

            fc_m = re.search(r"(s[A-Za-z0-9_]+FormChangeTable)", _extract_field_expr(body, "formChangeTable"))
            ls_m = re.search(r"(s[A-Za-z0-9_]+LevelUpLearnset)", _extract_field_expr(body, "levelUpLearnset"))

            raw_species[sym] = {
                "constName": sym,
                "speciesId": dex_id,
                "generation": gen_num,
                "name": name,
                "types": types,
                "baseStats": {"hp": hp, "atk": atk, "def": dfn, "spAtk": spa, "spDef": spdf, "spd": spd},
                "bst": hp + atk + dfn + spa + spdf + spd,
                "catchRate": _eval_int(_extract_field_expr(body, "catchRate"), 45),
                "expYield": _eval_int(_extract_field_expr(body, "expYield"), 64),
                "growthRate": growth_rate,
                "genderRatio": gender_ratio,
                "evYield": ev_yield,
                "abilities": abilities,
                "isLegendaryOrSpecial": is_legend,
                "isMega": is_mega,
                "evolvesTo": evos,
                "evolutions": evo_details,
                "megaEvolutions": mega_tables.get(fc_m.group(1), []) if fc_m else [],
                "levelUpMoves": learnsets.get(ls_m.group(1), []) if ls_m else [],
            }

    # Deduplicate to 1 canonical base entry per National Dex + keep Mega & Regional forms
    base_by_dex: dict[int, dict[str, Any]] = {}
    mega_forms: dict[str, dict[str, Any]] = {}
    regional_forms_by_dex: dict[int, list[dict[str, Any]]] = {}
    REGIONAL_TAGS = ("_ALOLA", "_GALAR", "_HISUI", "_PALDEA")
    for sym, sp in raw_species.items():
        if sp["isMega"]:
            mega_forms[sym] = sp
            continue
        dex = sp["speciesId"]
        if any(sym.endswith(tag) for tag in REGIONAL_TAGS):
            regional_forms_by_dex.setdefault(dex, []).append({
                "formConst": sym,
                "name": sp["name"],
                "types": sp["types"],
                "baseStats": sp["baseStats"],
                "bst": sp["bst"],
                "abilities": sp["abilities"],
            })
        prev = base_by_dex.get(dex)
        if prev is None:
            base_by_dex[dex] = sp
        else:
            def rank(s_name: str) -> tuple[int, int, int]:
                alt = 1 if any(tag in s_name for tag in ("_GMAX", "_ALOLA", "_GALAR", "_HISUI", "_PALDEA", "_TOTEM", "_CAP", "_THERIAN", "_PRIMAL")) else 0
                in_evo = 0 if s_name in evolves_from else 1
                return (alt, in_evo, len(s_name))

            if rank(sym) < rank(prev["constName"]):
                base_by_dex[dex] = sp

    const_to_dex = {sp["constName"]: dex for dex, sp in base_by_dex.items()}
    raw_const_to_dex = {sym: sp["speciesId"] for sym, sp in raw_species.items() if not sp["isMega"]}
    dex_evolves_from: dict[int, int] = {}
    for child_sym, parent_sym in evolves_from.items():
        c_dex = raw_const_to_dex.get(child_sym, 0)
        p_dex = raw_const_to_dex.get(parent_sym, 0)
        if c_dex > 0 and p_dex > 0 and c_dex != p_dex:
            dex_evolves_from.setdefault(c_dex, p_dex)

    for sp in base_by_dex.values():
        stage = 0
        root_dex = sp["speciesId"]
        seen_dex = {root_dex}
        while root_dex in dex_evolves_from and dex_evolves_from[root_dex] not in seen_dex:
            parent_dex = dex_evolves_from[root_dex]
            seen_dex.add(parent_dex)
            root_dex = parent_dex
            stage += 1
        sp["stage"] = min(stage, 2)
        sp["familyRootId"] = root_dex

        resolved_evos = []
        seen_evo_key = set()
        for ed in sp.get("evolutions", []):
            tgt_dex = const_to_dex.get(ed["targetConst"], 0) or raw_const_to_dex.get(ed["targetConst"], 0)
            if tgt_dex > 0 and tgt_dex != sp["speciesId"]:
                item: dict[str, Any] = {
                    "method": ed["method"],
                    "targetConst": ed["targetConst"],
                    "targetId": tgt_dex,
                }
                param = ed["param"]
                if ed["method"].startswith("EVO_LEVEL") and re.search(r"\d+", param):
                    item["level"] = _eval_int(param, 0)
                elif "ITEM_" in param:
                    m_it = re.search(r"(ITEM_[A-Z0-9_]+)", param)
                    if m_it:
                        item["item"] = m_it.group(1)
                elif "MOVE_" in param:
                    m_mv = re.search(r"(MOVE_[A-Z0-9_]+)", param)
                    if m_mv:
                        item["move"] = m_mv.group(1)
                conds = ed.get("conds") or {}
                if conds.get("gender"):
                    item["gender"] = conds["gender"]
                if conds.get("minFriendship"):
                    item["minFriendship"] = conds["minFriendship"]
                if conds.get("timeOfDay"):
                    item["timeOfDay"] = conds["timeOfDay"]
                if conds.get("move") and not item.get("move"):
                    item["move"] = conds["move"]
                if conds.get("heldItem"):
                    item["heldItem"] = conds["heldItem"]
                ekey = (item["method"], item["targetId"], item.get("level", 0), item.get("item", ""), item.get("gender", ""), item.get("timeOfDay", ""))
                if ekey not in seen_evo_key:
                    seen_evo_key.add(ekey)
                    resolved_evos.append(item)
        sp["evolutions"] = resolved_evos

        resolved_megas = []
        for me in sp.get("megaEvolutions", []):
            mf = mega_forms.get(me["formConst"])
            if mf:
                suffix = ""
                if me["formConst"].endswith("_MEGA_X"):
                    suffix = " X"
                elif me["formConst"].endswith("_MEGA_Y"):
                    suffix = " Y"
                resolved_megas.append({
                    "formConst": mf["constName"],
                    "name": f"Mega-{mf['name']}{suffix}",
                    "stoneItem": me["stoneItem"],
                    "types": mf["types"],
                    "baseStats": mf["baseStats"],
                    "bst": mf["bst"],
                    "abilities": mf["abilities"],
                })
        sp["megaEvolutions"] = resolved_megas
        sp["regionalForms"] = regional_forms_by_dex.get(sp["speciesId"], [])

    return [base_by_dex[d] for d in sorted(base_by_dex.keys())]


def parse_teachable_learnsets(species_data: list[dict[str, Any]], items_data: dict[str, Any], moves_data: dict[str, Any]) -> dict[str, Any]:
    """Extracts TM/HM -> MOVE_* mappings from include/constants/tms_hms.h and per-species
    teachable move sets from src/data/pokemon/all_learnables.json."""
    tms_h = (REPO / "include/constants/tms_hms.h").read_text(encoding="utf-8", errors="ignore")
    tms_map: dict[str, str] = {}

    def extract_macro_list(macro_name: str) -> list[str]:
        m = re.search(rf"#define\s+{macro_name}\(F\)\s*([\s\S]*?)(?:\n\s*\n|#define|#endif)", tms_h)
        if not m:
            return []
        return re.findall(r"F\(\s*([A-Z0-9_]+)\s*\)", m.group(1))

    tm_moves = extract_macro_list("FOREACH_TM")
    hm_moves = extract_macro_list("FOREACH_HM")
    for idx, mv_suffix in enumerate(tm_moves, start=1):
        mv_const = f"MOVE_{mv_suffix}"
        if mv_const not in moves_data:
            continue
        for key in (f"ITEM_TM{idx:02d}", f"ITEM_TM_{mv_suffix}"):
            if key in items_data:
                tms_map[key] = mv_const
    for idx, mv_suffix in enumerate(hm_moves, start=1):
        mv_const = f"MOVE_{mv_suffix}"
        if mv_const not in moves_data:
            continue
        for key in (f"ITEM_HM{idx:02d}", f"ITEM_HM_{mv_suffix}"):
            if key in items_data:
                tms_map[key] = mv_const

    for iid in items_data:
        if iid in tms_map:
            continue
        if iid.startswith("ITEM_TM_"):
            cand = "MOVE_" + iid.removeprefix("ITEM_TM_")
            if cand in moves_data:
                tms_map[iid] = cand
        elif iid.startswith("ITEM_HM_"):
            cand = "MOVE_" + iid.removeprefix("ITEM_HM_")
            if cand in moves_data:
                tms_map[iid] = cand

    all_learn_path = REPO / "src/data/pokemon/all_learnables.json"
    species_learn: dict[str, list[str]] = {}
    if all_learn_path.exists():
        raw_al = json.loads(all_learn_path.read_text(encoding="utf-8"))
        for sp in species_data:
            suffix = sp["constName"].removeprefix("SPECIES_")
            mvs = raw_al.get(suffix) or raw_al.get(suffix.split("_")[0]) or []
            filtered = [m for m in mvs if m in moves_data]
            if filtered:
                species_learn[str(sp["speciesId"])] = filtered
    return {"tms": tms_map, "species": species_learn}


def parse_wild_encounters(species_data: list[dict[str, Any]]) -> dict[str, Any]:
    """Extracts canonical Hoenn wild encounters (land, water, fishing, rock smash) per map."""
    const_to_dex = {sp["constName"]: sp["speciesId"] for sp in species_data}
    prefix_to_dex = {}
    for sp in species_data:
        base = sp["constName"].split("_")[1] if "_" in sp["constName"] else sp["constName"]
        prefix_to_dex.setdefault("SPECIES_" + base, sp["speciesId"])

    def resolve_sp(const: str) -> int:
        if const in const_to_dex:
            return const_to_dex[const]
        parts = const.split("_")
        for k in range(len(parts), 1, -1):
            cand = "_".join(parts[:k])
            if cand in const_to_dex:
                return const_to_dex[cand]
        return prefix_to_dex.get(const, 0)

    wild_json = json.loads((REPO / "src/data/wild_encounters.json").read_text(encoding="utf-8"))
    land_weights = [20, 20, 10, 10, 10, 10, 5, 5, 4, 4, 1, 1]
    water_weights = [60, 30, 5, 4, 1]
    fish_weights = [70, 30, 60, 20, 20, 40, 40, 15, 4, 1]
    rock_weights = [60, 30, 5, 4, 1]

    def parse_slots(mons_list: list[dict[str, Any]], weights: list[int]) -> list[dict[str, Any]]:
        slots = []
        for idx, mon in enumerate(mons_list):
            sp_id = resolve_sp(mon.get("species", ""))
            if sp_id <= 0:
                continue
            mn = int(mon.get("min_level", 5))
            mx = int(mon.get("max_level", mn))
            slots.append({
                "speciesId": sp_id,
                "minLevel": mn,
                "maxLevel": mx,
                "weight": weights[idx] if idx < len(weights) else 1,
            })
        return slots

    out: dict[str, Any] = {}
    for grp in wild_json.get("wild_encounter_groups", []):
        for e in grp.get("encounters", []):
            mid = e.get("map")
            if not mid:
                continue
            entry = out.setdefault(mid, {
                "encounterRate": 0, "minLevel": 2, "maxLevel": 5,
                "landMons": [], "waterMons": [], "fishingMons": [], "rockSmashMons": [],
            })
            if "land_mons" in e:
                lm = e["land_mons"]
                slots = parse_slots(lm.get("mons", []), land_weights)
                if slots:
                    levels = [lv for s in slots for lv in (s["minLevel"], s["maxLevel"])]
                    entry["encounterRate"] = int(lm.get("encounter_rate", 20))
                    entry["minLevel"] = min(levels)
                    entry["maxLevel"] = max(levels)
                    entry["landMons"] = slots
            if "water_mons" in e:
                slots = parse_slots(e["water_mons"].get("mons", []), water_weights)
                if slots:
                    entry["waterMons"] = slots
            if "fishing_mons" in e:
                slots = parse_slots(e["fishing_mons"].get("mons", []), fish_weights)
                if slots:
                    entry["fishingMons"] = slots
            if "rock_smash_mons" in e:
                slots = parse_slots(e["rock_smash_mons"].get("mons", []), rock_weights)
                if slots:
                    entry["rockSmashMons"] = slots
    return out


def main() -> None:
    if not REPO.exists():
        raise SystemExit(f"Missing Base Hispana repo at {REPO}")
    OUT.mkdir(parents=True, exist_ok=True)

    types_data = parse_types()
    abilities_data = parse_abilities()
    moves_data = parse_moves()
    items_data = parse_items()
    natures_data = parse_natures()
    exp_tables = parse_experience_tables()
    mega_tables = parse_mega_forms()
    learnsets = parse_level_up_learnsets()
    species_data = parse_species(mega_tables, learnsets)
    wild_data = parse_wild_encounters(species_data)
    teachable_data = parse_teachable_learnsets(species_data, items_data, moves_data)

    def write_pretty(filename: str, payload: Any) -> None:
        (OUT / filename).write_text(
            json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )

    write_pretty("types_es.json", types_data)
    write_pretty("abilities_es.json", abilities_data)
    write_pretty("moves_es.json", moves_data)
    write_pretty("items_es.json", items_data)
    write_pretty("natures_es.json", natures_data)
    write_pretty("experience_tables.json", exp_tables)
    write_pretty("species_es.json", species_data)
    write_pretty("wild_encounters_es.json", wild_data)
    write_pretty("teachable_learnsets.json", teachable_data)

    mega_count = sum(1 for s in species_data if s["megaEvolutions"])
    reg_count = sum(len(s.get("regionalForms", [])) for s in species_data)
    gen9_count = sum(1 for s in species_data if s["generation"] == 9)
    empty_desc = sum(1 for m in moves_data.values() if not m["description"])
    print(
        f"Compiled from Pokeemerald-Base-Hispana (cpp -P):\n"
        f"  types={len(types_data['names'])}, abilities={len(abilities_data)}, "
        f"moves={len(moves_data)} (empty_desc={empty_desc}), items={len(items_data)}\n"
        f"  natures={len(natures_data)}, exp_curves={len(exp_tables)}, wild_maps={len(wild_data)}\n"
        f"  teachable_tms={len(teachable_data['tms'])}, teachable_species={len(teachable_data['species'])}\n"
        f"  species={len(species_data)}/1025 (gen9={gen9_count}, withMegas={mega_count}, regionalForms={reg_count})"
    )


if __name__ == "__main__":
    main()
