#!/usr/bin/env python3
"""Data-driven trainer compiler extracting ALL trainer parties, custom moves, held items,
abilities, natures, IVs/EVs, trainer class Spanish names & exact prize multipliers, and
Gym Leader badge assignments directly from vendor/Pokeemerald-Base-Hispana.
"""
from __future__ import annotations

import json
import re
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parent.parent
REPO = ROOT / "vendor/Pokeemerald-Base-Hispana"
OUT = ROOT / "backend/data/trainers_es.json"


def _load_lookups() -> tuple[dict[str, int], dict[str, int], dict[str, str], dict[str, str], dict[str, str], dict[str, str]]:
    species_data = json.loads((ROOT / "backend/data/species_es.json").read_text(encoding="utf-8"))
    moves_data = json.loads((ROOT / "backend/data/moves_es.json").read_text(encoding="utf-8"))
    items_data = json.loads((ROOT / "backend/data/items_es.json").read_text(encoding="utf-8"))
    abilities_data = json.loads((ROOT / "backend/data/abilities_es.json").read_text(encoding="utf-8"))
    natures_data = json.loads((ROOT / "backend/data/natures_es.json").read_text(encoding="utf-8"))

    name_to_sp: dict[str, int] = {}
    const_to_sp: dict[str, int] = {}
    for sp in species_data:
        name_to_sp[sp["name"].lower()] = sp["speciesId"]
        const_to_sp[sp["constName"]] = sp["speciesId"]
        # Also map English Showdown-style token from constName (SPECIES_MR_MIME -> mr mime)
        en = sp["constName"].removeprefix("SPECIES_").replace("_", " ").lower()
        name_to_sp.setdefault(en, sp["speciesId"])
        base = sp["constName"].removeprefix("SPECIES_").split("_")[0].lower()
        name_to_sp.setdefault(base, sp["speciesId"])

    move_lookup: dict[str, str] = {}
    for mid, m in moves_data.items():
        move_lookup[mid] = mid
        move_lookup[m["name"].lower()] = mid
        en = mid.removeprefix("MOVE_").replace("_", " ").lower()
        move_lookup.setdefault(en, mid)
        move_lookup.setdefault(en.replace(" ", ""), mid)

    item_lookup: dict[str, str] = {}
    for iid, it in items_data.items():
        item_lookup[iid] = iid
        item_lookup[it["name"].lower()] = iid
        en = iid.removeprefix("ITEM_").replace("_", " ").lower()
        item_lookup.setdefault(en, iid)

    ability_lookup: dict[str, str] = {}
    for aid, ab in abilities_data.items():
        ability_lookup[aid] = aid
        ability_lookup[ab["name"].lower()] = aid
        en = aid.removeprefix("ABILITY_").replace("_", " ").lower()
        ability_lookup.setdefault(en, aid)

    nature_lookup: dict[str, str] = {}
    for nat in natures_data:
        nature_lookup[nat["id"]] = nat["name"]
        nature_lookup[nat["name"].lower()] = nat["name"]
        en = nat["id"].removeprefix("NATURE_").lower()
        nature_lookup[en] = nat["name"]

    return name_to_sp, const_to_sp, move_lookup, item_lookup, ability_lookup, nature_lookup


def parse_trainer_classes() -> dict[str, tuple[str, int]]:
    """Extracts Spanish class names + exact prize money rate from src/battle_main.c."""
    text = (REPO / "src/battle_main.c").read_text(encoding="utf-8", errors="ignore")
    out: dict[str, tuple[str, int]] = {}
    pat = re.compile(r"\[(TRAINER_CLASS_[A-Z0-9_]+)\]\s*=\s*\{\s*_\(\"([^\"]+)\"\)(?:\s*,\s*(\d+))?")
    for m in pat.finditer(text):
        cls_const = m.group(1)
        name_es = m.group(2).title() if m.group(2).isupper() else m.group(2)
        rate = int(m.group(3)) if m.group(3) else 5
        key = cls_const.removeprefix("TRAINER_CLASS_").replace("_", " ").lower()
        out[cls_const] = (name_es, rate)
        out[key] = (name_es, rate)
        out[key.replace(" ", "")] = (name_es, rate)
    # Extra aliases from trainers.party Class header
    aliases = {
        "team aqua": "aqua grunt",
        "team magma": "magma grunt",
        "pkmn trainer 1": "rival",
        "pkmn trainer 2": "rival",
        "pkmn trainer 3": "rival",
        "school kid": "school kid",
        "bug catcher": "bug catcher",
        "aroma lady": "aroma lady",
        "battle girl": "battle girl",
        "black belt": "black belt",
    }
    for alias, target in aliases.items():
        if target in out and alias not in out:
            out[alias] = out[target]
    return out


def parse_gym_badges_from_scripts(leader_ids: set[str]) -> dict[str, tuple[str, str, int]]:
    """Dynamically detects Gym Leader TRAINER_* -> (badgeId, badgeNameEs, order) from Gym scripts.inc."""
    badge_names = {
        "FLAG_BADGE01_GET": ("BADGE_STONE", "Medalla Piedra", 1),
        "FLAG_BADGE02_GET": ("BADGE_KNUCKLE", "Medalla Puño", 2),
        "FLAG_BADGE03_GET": ("BADGE_DYNAMO", "Medalla Dinamo", 3),
        "FLAG_BADGE04_GET": ("BADGE_HEAT", "Medalla Calor", 4),
        "FLAG_BADGE05_GET": ("BADGE_BALANCE", "Medalla Equilibrio", 5),
        "FLAG_BADGE06_GET": ("BADGE_FEATHER", "Medalla Pluma", 6),
        "FLAG_BADGE07_GET": ("BADGE_MIND", "Medalla Mente", 7),
        "FLAG_BADGE08_GET": ("BADGE_RAIN", "Medalla Lluvia", 8),
    }
    out: dict[str, tuple[str, str, int]] = {}
    for scripts_path in sorted((REPO / "data/maps").glob("*_Gym*/scripts.inc")):
        if "_Frlg" in scripts_path.parent.name:
            continue
        text = scripts_path.read_text(encoding="utf-8", errors="ignore")
        bm = re.search(r"setflag\s+(FLAG_BADGE0[1-8]_GET)", text)
        if not bm:
            continue
        badge_info = badge_names.get(bm.group(1))
        if not badge_info:
            continue
        for m in re.finditer(r"trainerbattle_[a-z_]+\s+(TRAINER_[A-Z0-9_]+)\b", text):
            tid = m.group(1)
            if tid in leader_ids:
                out[tid] = badge_info
                break
    return out


def _parse_stat_line(line: str, default_val: int) -> dict[str, int]:
    st = {"hp": default_val, "atk": default_val, "def": default_val, "spAtk": default_val, "spDef": default_val, "spd": default_val}
    key_map = {"hp": "hp", "atk": "atk", "def": "def", "spa": "spAtk", "spd": "spDef", "spe": "spd"}
    for part in line.split("/"):
        m = re.match(r"\s*(\d+)\s+([A-Za-z]+)", part.strip())
        if m and m.group(2).lower() in key_map:
            st[key_map[m.group(2).lower()]] = int(m.group(1))
    return st


def parse_trainers_party() -> dict[str, dict[str, Any]]:
    name_to_sp, const_to_sp, move_lookup, item_lookup, ability_lookup, nature_lookup = _load_lookups()
    classes = parse_trainer_classes()

    text = (REPO / "src/data/trainers.party").read_text(encoding="utf-8", errors="ignore")
    # Remove C comments /* ... */
    text = re.sub(r"/\*[\s\S]*?\*/", "", text)

    leader_ids = set(re.findall(r"===\s+(TRAINER_[A-Z0-9_]+)\s+===\s*\nName:[^\n]*\nClass:\s*Leader\b", text))
    gym_badges = parse_gym_badges_from_scripts(leader_ids)
    # Authentic Spanish Gym Leader names from Hoenn localization
    leader_names_es = {
        "ROXANNE": "Petra",
        "BRAWLY": "Marcial",
        "WATTSON": "Erico",
        "FLANNERY": "Candela",
        "NORMAN": "Norman",
        "WINONA": "Alana",
        "TATE&LIZA": "Vito y Leti",
        "JUAN": "Galano",
    }

    def resolve_species_id(raw: str) -> int:
        s = raw.strip()
        if "(" in s and ")" in s:
            s = re.search(r"\(([^)]+)\)", s).group(1).strip()
        if s in const_to_sp:
            return const_to_sp[s]
        key = re.sub(r"[-']", " ", s).lower().strip()
        if key in name_to_sp:
            return name_to_sp[key]
        const = "SPECIES_" + re.sub(r"[^A-Z0-9]+", "_", s.upper()).strip("_")
        if const in const_to_sp:
            return const_to_sp[const]
        base = re.split(r"[\s\-_]+", key)[0]
        if base in name_to_sp:
            return name_to_sp[base]
        return 0

    def resolve_token(raw: str, table: dict[str, str]) -> str:
        s = raw.strip()
        if s in table:
            return table[s]
        low = re.sub(r"[-']", " ", s).lower().strip()
        if low in table:
            return table[low]
        compact = re.sub(r"[^a-z0-9]+", "", low)
        return table.get(compact, "")

    out: dict[str, dict[str, Any]] = {}
    blocks = re.split(r"^===\s+(TRAINER_[A-Z0-9_]+)\s+===\s*$", text, flags=re.MULTILINE)
    for i in range(1, len(blocks) - 1, 2):
        tid = blocks[i].strip()
        body = blocks[i + 1].strip()
        if not body or tid == "TRAINER_NONE":
            continue
        sections = [sec.strip() for sec in re.split(r"\n\s*\n", body) if sec.strip()]
        if not sections:
            continue
        meta: dict[str, str] = {}
        for line in sections[0].splitlines():
            if ":" in line:
                k, v = line.split(":", 1)
                meta[k.strip()] = v.strip()
        name = meta.get("Name", tid.removeprefix("TRAINER_").title())
        if name.upper() in leader_names_es:
            name = leader_names_es[name.upper()]
        elif name.isupper() and len(name) > 1:
            name = name.title()
        cls_raw = meta.get("Class", "Trainer")
        cls_key = re.sub(r"[^a-z0-9 ]+", "", cls_raw.lower()).strip()
        cls_es, prize_rate = classes.get(cls_key, classes.get(cls_key.replace(" ", ""), (cls_raw, 5)))
        badge_id, badge_name, badge_order = gym_badges.get(tid, ("", "", 0))
        is_leader = badge_order > 0 or cls_key == "leader"

        trainer_items: list[str] = []
        if "Items" in meta:
            for it_raw in meta["Items"].split("/"):
                iid = resolve_token(it_raw, item_lookup)
                if iid:
                    trainer_items.append(iid)

        party: list[dict[str, Any]] = []
        for psec in sections[1:]:
            plines = [ln.strip() for ln in psec.splitlines() if ln.strip()]
            if not plines:
                continue
            head = plines[0]
            held_item = ""
            if "@" in head:
                head, item_part = head.split("@", 1)
                held_item = resolve_token(item_part, item_lookup)
            head = re.sub(r"\s*\([MF]\)\s*$", "", head).strip()
            species_id = resolve_species_id(head)
            if species_id <= 0:
                continue
            level = 5
            ability = ""
            nature = ""
            shiny = False
            ivs: dict[str, int] | None = None
            evs: dict[str, int] | None = None
            moves: list[str] = []
            for ln in plines[1:]:
                if ln.startswith("Level:"):
                    lv_s = ln.split(":", 1)[1].strip()
                    if lv_s.isdigit():
                        level = int(lv_s)
                elif ln.startswith("Ability:"):
                    ability = resolve_token(ln.split(":", 1)[1], ability_lookup)
                elif ln.startswith("Nature:"):
                    nature = resolve_token(ln.split(":", 1)[1], nature_lookup)
                elif ln.startswith("Shiny:"):
                    shiny = ln.split(":", 1)[1].strip().lower() == "yes"
                elif ln.startswith("IVs:"):
                    ivs = _parse_stat_line(ln.split(":", 1)[1], 31)
                elif ln.startswith("EVs:"):
                    evs = _parse_stat_line(ln.split(":", 1)[1], 0)
                elif ln.startswith("- "):
                    mid = resolve_token(ln[2:], move_lookup)
                    if mid:
                        moves.append(mid)
            mon_entry: dict[str, Any] = {"speciesId": species_id, "level": level}
            if held_item:
                mon_entry["heldItemId"] = held_item
            if ability:
                mon_entry["abilityId"] = ability
            if nature:
                mon_entry["nature"] = nature
            if shiny:
                mon_entry["isShiny"] = True
            if ivs:
                mon_entry["ivs"] = ivs
            if evs:
                mon_entry["evs"] = evs
            if moves:
                mon_entry["moves"] = moves[:4]
            party.append(mon_entry)

        if not party:
            continue
        max_lv = max(p["level"] for p in party)
        # Official Emerald formula: 4 * prize_rate * max_level
        reward = 4 * prize_rate * max_lv
        out[tid] = {
            "trainerId": tid,
            "name": name,
            "className": cls_es,
            "isGymLeader": is_leader,
            "badgeId": badge_id,
            "badgeName": badge_name,
            "badgeOrder": badge_order,
            "rewardMoney": reward,
            "items": trainer_items,
            "party": party,
        }
    return out


def main() -> None:
    trainers = parse_trainers_party()
    OUT.write_text(json.dumps(trainers, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    leaders = [(t["badgeOrder"], tid, t["name"], t["badgeName"], max(p["level"] for p in t["party"])) for tid, t in trainers.items() if t["badgeOrder"] > 0]
    leaders.sort()
    print(f"Extracted {len(trainers)} trainers -> {OUT}")
    print(f"  Detected {len(leaders)} Gym Leaders: {leaders}")


if __name__ == "__main__":
    main()
