"""Map script parsing, campaign BFS discovery, and map metadata inference helpers."""
from __future__ import annotations

import json
import re
from collections import deque
from pathlib import Path
from typing import Any

from ..paths import MB_LONG_GRASS, MB_TALL_GRASS, REPO


def _clean_script_text(raw: str) -> str:
    s = raw.replace("\\n", " ").replace("\\l", " ").replace("\\p", " ")
    s = s.replace("$", "").replace("{PLAYER}", "Entrenador").replace("{RIVAL}", "Rival")
    s = re.sub(r"\{[A-Z0-9_]+\}", "", s)
    return re.sub(r"\s+", " ", s).strip()


def parse_map_scripts(inc_path: Path) -> dict[str, Any]:
    result: dict[str, Any] = {
        "trainers": {},
        "shops": {},
        "itemBalls": {},
        "wildTraps": set(),
        "healers": set(),
        "dialogs": {},
        "diveWarp": None,
    }
    if not inc_path.exists():
        return result
    text = inc_path.read_text(encoding="utf-8", errors="ignore")

    strings: dict[str, str] = {}
    cur_str_lbl = ""
    cur_str_parts: list[str] = []
    for ln in text.splitlines():
        st = ln.strip()
        if re.match(r"^[A-Za-z0-9_]+:{1,2}$", st):
            if cur_str_lbl and cur_str_parts:
                strings[cur_str_lbl] = _clean_script_text("".join(cur_str_parts))
            cur_str_lbl = st.rstrip(":")
            cur_str_parts = []
        elif cur_str_lbl and st.startswith(".string"):
            m = re.search(r'"((?:[^"\\]|\\.)*)"', st)
            if m:
                cur_str_parts.append(m.group(1))
        elif cur_str_lbl and cur_str_parts and st and not st.startswith("@") and not st.startswith("//"):
            strings[cur_str_lbl] = _clean_script_text("".join(cur_str_parts))
            cur_str_lbl = ""
            cur_str_parts = []
    if cur_str_lbl and cur_str_parts:
        strings[cur_str_lbl] = _clean_script_text("".join(cur_str_parts))

    mart_lists: dict[str, list[str]] = {}
    for m in re.finditer(r"^([A-Za-z0-9_]+):{1,2}\s*\n([\s\S]*?)pokemartlistend", text, re.MULTILINE):
        lbl, body = m.group(1), m.group(2)
        items = re.findall(r"\.2byte\s+(ITEM_[A-Z0-9_]+)", body)
        if items:
            mart_lists[lbl] = items

    sections = re.split(r"^([A-Za-z0-9_]+):{1,2}\s*$", text, flags=re.MULTILINE)
    label_bodies: dict[str, str] = {}
    for i in range(1, len(sections) - 1, 2):
        label_bodies[sections[i]] = sections[i + 1]

    for lbl, body in label_bodies.items():
        expanded = body
        for jump_tgt in re.findall(r"(?:goto|call)\s+([A-Za-z0-9_]+)", body):
            if jump_tgt in label_bodies:
                expanded += "\n" + label_bodies[jump_tgt]

        if "Common_EventScript_PkmnCenterNurse" in expanded or "special HealPlayerParty" in expanded:
            result["healers"].add(lbl)

        pm_refs = re.findall(r"pokemart\s+([A-Za-z0-9_]+)", expanded)
        if pm_refs:
            best_items: list[str] = []
            for ref in pm_refs:
                cand = mart_lists.get(ref, [])
                if len(cand) >= len(best_items):
                    best_items = cand
            if best_items:
                result["shops"][lbl] = best_items

        if re.search(r"\bsetwildbattle\b", expanded):
            result["wildTraps"].add(lbl)

        fi = re.search(r"finditem\s+(ITEM_[A-Z0-9_]+)(?:\s*,\s*(\d+))?", expanded)
        if fi:
            result["itemBalls"][lbl] = {
                "itemId": fi.group(1),
                "quantity": int(fi.group(2)) if fi.group(2) else 1,
            }

        tb = re.search(r"trainerbattle_[a-z_]+\s+(TRAINER_[A-Z0-9_]+)(?:\s*,\s*([A-Za-z0-9_]+))?(?:\s*,\s*([A-Za-z0-9_]+))?", expanded)
        if tb:
            result["trainers"][lbl] = {
                "trainerId": tb.group(1),
                "intro": strings.get(tb.group(2) or "", "¡Acepto tu desafío Pokémon!"),
                "defeat": strings.get(tb.group(3) or "", "¡Qué gran combate!"),
            }

        mb = re.search(r"msgbox\s+([A-Za-z0-9_]+)", expanded)
        if mb and mb.group(1) in strings:
            result["dialogs"][lbl] = strings[mb.group(1)]

    dw = re.search(r"\bsetdivewarp\s+(MAP_[A-Z0-9_]+)\s*,\s*(\d+)\s*,\s*(\d+)", text)
    if dw:
        result["diveWarp"] = {
            "map": dw.group(1),
            "x": int(dw.group(2)),
            "y": int(dw.group(3)),
        }

    return result


def parse_global_item_ball_scripts() -> dict[str, dict[str, Any]]:
    out: dict[str, dict[str, Any]] = {}
    p = REPO / "data/scripts/item_ball_scripts.inc"
    if not p.exists():
        return out
    text = p.read_text(encoding="utf-8", errors="ignore")
    sections = re.split(r"^([A-Za-z0-9_]+):{1,2}\s*$", text, flags=re.MULTILINE)
    for i in range(1, len(sections) - 1, 2):
        lbl, body = sections[i], sections[i + 1]
        fi = re.search(r"finditem\s+(ITEM_[A-Z0-9_]+)(?:\s*,\s*(\d+))?", body)
        if fi:
            out[lbl] = {"itemId": fi.group(1), "quantity": int(fi.group(2)) if fi.group(2) else 1}
    return out


def infer_battle_env(map_type: str, battle_scene: str, behaviors: list[int], is_interior: bool) -> str:
    if is_interior:
        return "building"
    if map_type == "MAP_TYPE_UNDERGROUND":
        return "cave"
    if map_type == "MAP_TYPE_OCEAN_ROUTE":
        return "pond_water"
    if any(b == MB_LONG_GRASS for b in behaviors):
        return "long_grass"
    sand_cnt = sum(1 for b in behaviors if b in (6, 33))
    grass_cnt = sum(1 for b in behaviors if b == MB_TALL_GRASS)
    if sand_cnt > 40 and grass_cnt == 0:
        return "sand"
    return "tall_grass"


def infer_tier(enc: dict[str, Any] | None, trainer_levels: list[int], folder: str) -> int:
    avg_lv = 0.0
    if enc:
        lo, hi = int(enc.get("minLevel", 0)), int(enc.get("maxLevel", 0))
        if hi > 0:
            avg_lv = (lo + hi) / 2.0
    if avg_lv == 0.0 and trainer_levels:
        avg_lv = sum(trainer_levels) / len(trainer_levels)
    if avg_lv <= 0:
        if "VictoryRoad" in folder or "EverGrande" in folder:
            return 5
        return 0
    if avg_lv <= 8:
        return 1
    if avg_lv <= 16:
        return 2
    if avg_lv <= 26:
        return 3
    if avg_lv <= 36:
        return 4
    return 5


def format_interior_name(base_name: str, folder: str) -> str:
    low = folder.lower()
    if "pokemoncenter" in low:
        return f"Centro Pokémon · {base_name}"
    if low.endswith("_mart"):
        return f"Tienda · {base_name}"
    if "_gym" in low:
        return f"Gimnasio · {base_name}"
    if "pokemonleague" in low:
        return "Liga Pokémon"
    if "victoryroad" in low:
        return f"Calle Victoria ({folder.split('_')[-1]})"
    if "pokemonfanclub" in low:
        return f"Club de Fans · {base_name}"
    if "harbor" in low:
        return f"Puerto · {base_name}"
    if "oceanicmuseum" in low or "museum" in low:
        return f"Museo Oceánico · {base_name}"
    if "sternsshipyard" in low or "shipyard" in low:
        return f"Astilleros Babor · {base_name}"
    if "nameratershouse" in low:
        return f"Inspector de Motes · {base_name}"
    if "devoncorp" in low:
        return f"Devon S.A. · {base_name}"
    if "trainersschool" in low:
        return f"Escuela Entrenadores · {base_name}"
    if "bikeshop" in low:
        return f"Tienda de Bicis · {base_name}"
    if "gamecorner" in low:
        return f"Casino · {base_name}"
    if "departmentstore" in low:
        return f"Centro Comercial · {base_name}"
    if "spacecenter" in low:
        return f"Centro Espacial · {base_name}"
    if "weatherinstitute" in low:
        return "Instituto Meteorológico"
    if "brineyshouse" in low:
        return "Cabaña del Sr. Arenque"
    if "daycare" in low:
        return "Guardería Pokémon"
    if "flowershop" in low:
        return "Floristería Pitiminí"
    if "herbshop" in low:
        return f"Herbolario · {base_name}"
    if "move" in low and "deleter" in low:
        return f"Quita-Movimientos · {base_name}"
    if "house" in low or "cottage" in low:
        return f"Casa · {base_name}"
    if "hall" in low:
        return f"Salón · {base_name}"
    return base_name


def discover_scope_maps(
    scope: dict[str, Any],
    layout_by_id: dict[str, Any],
    ts_sym_to_dir: dict[str, str],
) -> list[dict[str, Any]]:
    maps_root = REPO / "data/maps"
    if scope.get("mode") != "hoenn_bfs":
        out = []
        for entry in scope["maps"]:
            folder = entry["folder"]
            mj = json.loads((maps_root / folder / "map.json").read_text(encoding="utf-8"))
            out.append({"spec": entry, "mj": mj, "folder": folder, "mapId": mj["id"]})
        return out

    excludes = scope.get("excludePatterns", [])

    def is_excluded(folder: str) -> bool:
        return any(pat in folder for pat in excludes)

    all_by_id: dict[str, tuple[str, dict[str, Any]]] = {}
    for mp in sorted(maps_root.glob("*/map.json")):
        folder = mp.parent.name
        if is_excluded(folder):
            continue
        mj = json.loads(mp.read_text(encoding="utf-8"))
        lay = layout_by_id.get(mj.get("layout", ""))
        if not lay:
            continue
        if lay.get("primary_tileset") not in ts_sym_to_dir or lay.get("secondary_tileset") not in ts_sym_to_dir:
            continue
        if not (REPO / lay["blockdata_filepath"]).exists():
            continue
        all_by_id[mj["id"]] = (folder, mj)

    seeds = list(scope.get("seedMaps", ["MAP_LITTLEROOT_TOWN"]))
    for fl in scope.get("ferryLinks", []):
        if fl.get("destMap") in all_by_id:
            seeds.append(fl["destMap"])

    visited: set[str] = set()
    q: deque[str] = deque()
    for s in seeds:
        if s in all_by_id and s not in visited:
            visited.add(s)
            q.append(s)

    while q:
        mid = q.popleft()
        _, mj = all_by_id[mid]
        for c in mj.get("connections") or []:
            tgt = c.get("map", "")
            if tgt in all_by_id and tgt not in visited:
                visited.add(tgt)
                q.append(tgt)
        for w in mj.get("warp_events") or []:
            tgt = w.get("dest_map", "")
            if tgt in all_by_id and tgt not in visited:
                visited.add(tgt)
                q.append(tgt)

    overrides = scope.get("nameOverrides", {})
    result = []
    for mid in sorted(visited):
        folder, mj = all_by_id[mid]
        spec: dict[str, Any] = {"folder": folder}
        if folder in overrides:
            spec["nameOverride"] = overrides[folder]
        result.append({"spec": spec, "mj": mj, "folder": folder, "mapId": mid})
    return result
