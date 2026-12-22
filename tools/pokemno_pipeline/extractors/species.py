"""Extractor for species info (Gen 1-9), Mega evolutions, regional forms, and level-up learnsets."""
from __future__ import annotations

import re
from typing import Any

from ..parsers.cpp import (
    eval_int,
    eval_symbol_ternary,
    extract_c_string,
    extract_field_expr,
    iter_designated_blocks,
    run_cpp,
    species_enabled_defs,
)
from ..paths import REPO

SPECIES_HELPER_MACROS = """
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

LEGENDARY_FLAGS = (
    "isLegendary",
    "isSubLegendary",
    "isRestrictedLegendary",
    "isMythical",
    "isUltraBeast",
    "isParadox",
    "isFrontierBanned",
)
REGIONAL_TAGS = ("_ALOLA", "_GALAR", "_HISUI", "_PALDEA")
ALT_FORM_TAGS = ("_GMAX", "_ALOLA", "_GALAR", "_HISUI", "_PALDEA", "_TOTEM", "_CAP", "_THERIAN", "_PRIMAL")


def parse_mega_forms() -> dict[str, list[dict[str, str]]]:
    fc_path = REPO / "src/data/pokemon/form_change_tables.h"
    if not fc_path.exists():
        return {}
    text = run_cpp(fc_path.read_text(encoding="utf-8", errors="ignore"), extra_defs=species_enabled_defs())
    out: dict[str, list[dict[str, str]]] = {}
    pat = re.compile(r"static const struct FormChange\s+(s[A-Za-z0-9_]+FormChangeTable)\[\]\s*=\s*\{([\s\S]*?)\};")
    for m in pat.finditer(text):
        sym, body = m.group(1), m.group(2)
        entries = [
            {"formConst": em.group(1), "stoneItem": em.group(2)}
            for em in re.finditer(
                r"FORM_CHANGE_BATTLE_MEGA_EVOLUTION_ITEM\s*,\s*(SPECIES_[A-Z0-9_]+)\s*,\s*(ITEM_[A-Z0-9_]+)",
                body,
            )
        ]
        if entries:
            out[sym] = entries
    return out


def parse_level_up_learnsets() -> dict[str, list[dict[str, Any]]]:
    out: dict[str, list[dict[str, Any]]] = {}
    sp_defs = species_enabled_defs()
    for p in sorted((REPO / "src/data/pokemon/level_up_learnsets").glob("gen_*.h")):
        text = run_cpp(p.read_text(encoding="utf-8", errors="ignore"), extra_defs=sp_defs)
        for m in re.finditer(
            r"static const struct LevelUpMove\s+(s[A-Za-z0-9_]+LevelUpLearnset)\[\]\s*=\s*\{([\s\S]*?)\};",
            text,
        ):
            sym, body = m.group(1), m.group(2)
            moves = [
                {"level": int(mm.group(1)), "move": mm.group(2)}
                for mm in re.finditer(r"LEVEL_UP_MOVE\(\s*(\d+)\s*,\s*(MOVE_[A-Z0-9_]+)\s*\)", body)
            ]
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


def _parse_evolution_blocks(evo_expr: str) -> tuple[list[str], list[dict[str, Any]]]:
    evos: list[str] = []
    evo_details: list[dict[str, Any]] = []
    if not evo_expr:
        return evos, evo_details

    inner_e = evo_expr
    m_ev_call = re.search(r"EVOLUTION(?:_LIST)?\s*\(([\s\S]*)\)", evo_expr)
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
        method, param_raw, target_const, tail = em.group(1), em.group(2).strip(), em.group(3), em.group(4)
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
    return evos, evo_details


def _resolve_evolutions(
    sp: dict[str, Any],
    const_to_dex: dict[str, int],
    raw_const_to_dex: dict[str, int],
) -> list[dict[str, Any]]:
    resolved: list[dict[str, Any]] = []
    seen_keys: set[tuple[Any, ...]] = set()
    for ed in sp.get("evolutions", []):
        tgt_dex = const_to_dex.get(ed["targetConst"], 0) or raw_const_to_dex.get(ed["targetConst"], 0)
        if tgt_dex <= 0 or tgt_dex == sp["speciesId"]:
            continue
        item: dict[str, Any] = {
            "method": ed["method"],
            "targetConst": ed["targetConst"],
            "targetId": tgt_dex,
        }
        param = ed["param"]
        if ed["method"].startswith("EVO_LEVEL") and re.search(r"\d+", param):
            item["level"] = eval_int(param, 0)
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
        ekey = (
            item["method"],
            item["targetId"],
            item.get("level", 0),
            item.get("item", ""),
            item.get("gender", ""),
            item.get("timeOfDay", ""),
        )
        if ekey not in seen_keys:
            seen_keys.add(ekey)
            resolved.append(item)
    return resolved


def parse_species(
    mega_tables: dict[str, list[dict[str, str]]],
    learnsets: dict[str, list[dict[str, Any]]],
) -> list[dict[str, Any]]:
    nat_dex = _build_nat_dex_map()
    raw_species: dict[str, dict[str, Any]] = {}
    evolves_from: dict[str, str] = {}

    all_family_flags: set[str] = set()
    gen_texts: list[tuple[int, str]] = []
    for gen_num in range(1, 10):
        path = REPO / f"src/data/pokemon/species_info/gen_{gen_num}_families.h"
        if not path.exists():
            continue
        raw = path.read_text(encoding="utf-8", errors="ignore")
        all_family_flags.update(re.findall(r"\b(P_FAMILY_[A-Z0-9_]+)\b", raw))
        gen_texts.append((gen_num, raw))

    extra_defs = (
        species_enabled_defs()
        + "\n".join(f"#define {f} TRUE" for f in sorted(all_family_flags))
        + SPECIES_HELPER_MACROS
    )

    for gen_num, raw in gen_texts:
        text = run_cpp(raw, extra_defs=extra_defs)
        for sym, body in iter_designated_blocks(text, "SPECIES_"):
            nd_sym = eval_symbol_ternary(extract_field_expr(body, "natDexNum"), "NATIONAL_DEX_")
            dex_id = nat_dex.get(nd_sym, 0)
            if dex_id < 1 or dex_id > 1025:
                continue

            hp_e = extract_field_expr(body, "baseHP")
            atk_e = extract_field_expr(body, "baseAttack")
            def_e = extract_field_expr(body, "baseDefense")
            spd_e = extract_field_expr(body, "baseSpeed")
            spa_e = extract_field_expr(body, "baseSpAttack")
            spdf_e = extract_field_expr(body, "baseSpDefense")
            ty_e = extract_field_expr(body, "types")
            if not (hp_e and atk_e and def_e and spd_e and spa_e and spdf_e and ty_e):
                continue

            hp, atk, dfn = eval_int(hp_e, 50), eval_int(atk_e, 50), eval_int(def_e, 50)
            spd, spa, spdf = eval_int(spd_e, 50), eval_int(spa_e, 50), eval_int(spdf_e, 50)

            types_src = ty_e
            if "?" in types_src:
                q = types_src.find("?")
                c = types_src.find(":", q)
                types_src = types_src[q + 1 : c] if eval_int(types_src[:q], 1) else types_src[c + 1 :]
            types: list[str] = []
            for t in re.findall(r"TYPE_[A-Z_]+", types_src):
                if t not in types and t != "TYPE_NONE":
                    types.append(t)
            if not types:
                continue

            nm_e = extract_field_expr(body, "speciesName")
            name = extract_c_string(nm_e) if nm_e else sym.removeprefix("SPECIES_").title()

            ab_e = extract_field_expr(body, "abilities")
            abilities: list[str] = []
            if ab_e:
                for part in ab_e.strip().lstrip("{").rstrip("}").split(","):
                    ab = eval_symbol_ternary(part, "ABILITY_")
                    if ab and ab != "ABILITY_NONE" and ab not in abilities:
                        abilities.append(ab)

            evos, evo_details = _parse_evolution_blocks(extract_field_expr(body, "evolutions"))
            for target in evos:
                evolves_from.setdefault(target, sym)

            is_legend = any(eval_int(extract_field_expr(body, fl), 0) != 0 for fl in LEGENDARY_FLAGS)
            fc_m = re.search(r"(s[A-Za-z0-9_]+FormChangeTable)", extract_field_expr(body, "formChangeTable"))
            ls_m = re.search(r"(s[A-Za-z0-9_]+LevelUpLearnset)", extract_field_expr(body, "levelUpLearnset"))

            raw_species[sym] = {
                "constName": sym,
                "speciesId": dex_id,
                "generation": gen_num,
                "name": name,
                "types": types,
                "baseStats": {"hp": hp, "atk": atk, "def": dfn, "spAtk": spa, "spDef": spdf, "spd": spd},
                "bst": hp + atk + dfn + spa + spdf + spd,
                "catchRate": eval_int(extract_field_expr(body, "catchRate"), 45),
                "expYield": eval_int(extract_field_expr(body, "expYield"), 64),
                "growthRate": eval_symbol_ternary(extract_field_expr(body, "growthRate"), "GROWTH_") or "GROWTH_MEDIUM_FAST",
                "genderRatio": eval_int(extract_field_expr(body, "genderRatio"), 127),
                "evYield": {
                    "hp": eval_int(extract_field_expr(body, "evYield_HP"), 0),
                    "atk": eval_int(extract_field_expr(body, "evYield_Attack"), 0),
                    "def": eval_int(extract_field_expr(body, "evYield_Defense"), 0),
                    "spAtk": eval_int(extract_field_expr(body, "evYield_SpAttack"), 0),
                    "spDef": eval_int(extract_field_expr(body, "evYield_SpDefense"), 0),
                    "spd": eval_int(extract_field_expr(body, "evYield_Speed"), 0),
                },
                "abilities": abilities,
                "isLegendaryOrSpecial": is_legend,
                "isMega": sym.endswith("_MEGA") or "_MEGA_" in sym,
                "evolvesTo": evos,
                "evolutions": evo_details,
                "megaEvolutions": mega_tables.get(fc_m.group(1), []) if fc_m else [],
                "levelUpMoves": learnsets.get(ls_m.group(1), []) if ls_m else [],
            }

    base_by_dex: dict[int, dict[str, Any]] = {}
    mega_forms: dict[str, dict[str, Any]] = {}
    regional_forms_by_dex: dict[int, list[dict[str, Any]]] = {}

    def _rank_form(s_name: str) -> tuple[int, int, int]:
        alt = 1 if any(tag in s_name for tag in ALT_FORM_TAGS) else 0
        in_evo = 0 if s_name in evolves_from else 1
        return (alt, in_evo, len(s_name))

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
        if prev is None or _rank_form(sym) < _rank_form(prev["constName"]):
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
        sp["evolutions"] = _resolve_evolutions(sp, const_to_dex, raw_const_to_dex)

        resolved_megas = []
        for me in sp.get("megaEvolutions", []):
            mf = mega_forms.get(me["formConst"])
            if mf:
                suffix = " X" if me["formConst"].endswith("_MEGA_X") else " Y" if me["formConst"].endswith("_MEGA_Y") else ""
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
