"""C preprocessor runner and expression/struct parsers for Base Hispana headers."""
from __future__ import annotations

import re
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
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


def strip_includes(text: str) -> str:
    return re.sub(r"^\s*#include\s+.*$", "", text, flags=re.MULTILINE)


def run_cpp(source_text: str, extra_defs: str = "") -> str:
    """Runs `cpp -P -w` over C data header text with modern Gen 9 config macros."""
    cleaned = strip_includes(source_text)
    full = CPP_PREAMBLE + "\n" + extra_defs + "\n" + cleaned
    with tempfile.NamedTemporaryFile("w", suffix=".c", encoding="utf-8", delete=True) as tf:
        tf.write(full)
        tf.flush()
        proc = subprocess.run(
            ["cpp", "-P", "-w", "-nostdinc", tf.name],
            capture_output=True,
            text=True,
            check=False,
        )
        if proc.returncode != 0 and not proc.stdout:
            raise RuntimeError(f"cpp failed: {proc.stderr[:500]}")
        return proc.stdout


def extract_c_string(expr: str) -> str:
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


def _strip_outer_parens(s: str) -> str:
    s = s.strip()
    while s.startswith("(") and s.endswith(")"):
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
    return s


def _find_top_level_ternary(s: str) -> tuple[int, int]:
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
    if q_pos == -1:
        return -1, -1
    depth = 0
    nested_q = 0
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
                return q_pos, i
            nested_q -= 1
    return -1, -1


def eval_int(expr: str, default: int = 0) -> int:
    """Evaluates integer/ternary/arithmetic C expressions after cpp expansion."""
    e = expr.strip()
    if not e:
        return default
    safe = e.replace("&&", " and ").replace("||", " or ")
    safe = re.sub(r"\b(\d+)[uUlL]+\b", r"\1", safe)

    def eval_ternary(s: str) -> int | None:
        s = _strip_outer_parens(s)
        q_pos, c_pos = _find_top_level_ternary(s)
        if q_pos != -1 and c_pos != -1:
            cond_val = eval_ternary(s[:q_pos])
            if cond_val is None:
                return eval_ternary(s[q_pos + 1 : c_pos])
            return eval_ternary(s[q_pos + 1 : c_pos] if cond_val else s[c_pos + 1 :])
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


def eval_symbol_ternary(expr: str, prefix: str) -> str:
    """Evaluates C ternary choosing a constant like TYPE_FIGHTING / DAMAGE_CATEGORY_PHYSICAL."""
    s = expr.strip()
    m_dir = re.fullmatch(rf"({prefix}[A-Z0-9_]+)", s)
    if m_dir:
        return m_dir.group(1)
    s = _strip_outer_parens(s)
    q_pos, c_pos = _find_top_level_ternary(s)
    if q_pos != -1 and c_pos != -1:
        cond = eval_int(s[:q_pos], 1)
        branch = s[q_pos + 1 : c_pos] if cond else s[c_pos + 1 :]
        return eval_symbol_ternary(branch, prefix)
    m = re.search(rf"({prefix}[A-Z0-9_]+)", s)
    return m.group(1) if m else ""


def iter_designated_blocks(text: str, prefix: str) -> list[tuple[str, str]]:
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


def collect_shared_strings(text: str) -> dict[str, str]:
    """Collects `static const u8 sFooDesc[] = _(...);` shared string constants after cpp."""
    out: dict[str, str] = {}
    pat = re.compile(r"(?:static\s+)?const\s+u8\s+([A-Za-z0-9_]+)\[\]\s*=\s*(?:COMPOUND_STRING|_)\(([\s\S]*?)\)\s*;")
    for m in pat.finditer(text):
        out[m.group(1)] = extract_c_string(m.group(2))
    return out


def extract_field_expr(body: str, field: str) -> str:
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


def resolve_string_field(expr: str, shared: dict[str, str]) -> str:
    if not expr:
        return ""
    if '"' in expr:
        return extract_c_string(expr)
    ident = expr.strip()
    if ident in shared:
        return shared[ident]
    for tok in re.findall(r"\b[sg][A-Za-z0-9_]+\b", expr):
        if tok in shared:
            return shared[tok]
    return ""


def species_enabled_defs() -> str:
    p = REPO / "include/config/species_enabled.h"
    if not p.exists():
        return ""
    return strip_includes(p.read_text(encoding="utf-8", errors="ignore")) + "\n"
