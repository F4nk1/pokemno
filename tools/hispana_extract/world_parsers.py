"""Parsers for teachable TM/HM learnsets and canonical Hoenn wild encounter tables."""
from __future__ import annotations

import json
import re
from typing import Any

from .cpp_parser import REPO


def parse_teachable_learnsets(
    species_data: list[dict[str, Any]],
    items_data: dict[str, Any],
    moves_data: dict[str, Any],
) -> dict[str, Any]:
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
    prefix_to_dex: dict[str, int] = {}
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
