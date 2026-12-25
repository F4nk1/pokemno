"""Hoenn map compiler: tile layers, collision grids, warps, events, NPCs, and ferries."""
from __future__ import annotations

import base64
import hashlib
import json
import re
import struct
from pathlib import Path
from typing import Any

from PIL import Image

from ..parsers.scripts import (
    discover_scope_maps,
    format_interior_name,
    infer_battle_env,
    infer_tier,
    parse_global_item_ball_scripts,
    parse_map_scripts,
)
from ..parsers.tilesets import (
    build_object_event_gfx_registry,
    build_region_map_names,
    build_tileset_symbol_to_dir,
    load_indexed_tiles,
    load_tileset_pair,
    render_metatile,
)
from ..paths import (
    BACKEND_DATA,
    ELEVATION_SURF,
    HM_OBSTACLE_GFX,
    NUM_TILES_IN_PRIMARY,
    MB_LONG_GRASS,
    MB_LONG_GRASS_SOUTH_EDGE,
    MB_SHALLOW_WATER,
    MB_TALL_GRASS,
    PACK,
    REPO,
    SCOPE_PATH,
    STORY_EVENTS_PATH,
    STORY_HIDDEN_FLAGS,
    WATER_SURF_BEHAVIORS,
)


# pokeemerald IsMapTypeOutdoors().
OUTDOOR_MAP_TYPES = ("MAP_TYPE_TOWN", "MAP_TYPE_CITY", "MAP_TYPE_ROUTE", "MAP_TYPE_OCEAN_ROUTE")

# Weather that vanilla maps start with via scripts/coord events rather than map.json.
WEATHER_OVERRIDES: dict[str, str] = {
    "MAP_ROUTE111": "WEATHER_SANDSTORM",
    "MAP_ROUTE113": "WEATHER_VOLCANIC_ASH",
    "MAP_ROUTE119": "WEATHER_ROUTE119_CYCLE",
    "MAP_ROUTE120": "WEATHER_SUNNY_CLOUDS",
    "MAP_ROUTE123": "WEATHER_ROUTE123_CYCLE",
}

# Primary & secondary tileset animations (exact tile offsets from src/tileset_anims.c).
# Each entry: (tile_offset, anim_rel_path_under_data_tilesets, frame_sequence, tile_count[, filename_pattern]).
# For secondary tilesets, tile_offset is added to NUM_TILES_IN_PRIMARY.
AnimSpec = tuple[int, str, tuple[int, ...], int] | tuple[int, str, tuple[int, ...], int, str]

# Authentic GBA Emerald tileset animation cadence (seconds per frame, 60fps reference).
SECONDARY_ANIM_FRAME_SEC: dict[str, float] = {
    "secondary/mauville_gym": 0.06,
    "secondary/bike_shop": 0.09,
    "secondary/sootopolis_gym": 0.15,
    "secondary/elite_four": 0.16,
    "secondary/dewford": 0.20,
    "secondary/rustboro": 0.20,
    "secondary/mauville": 0.20,
    "secondary/ever_grande": 0.20,
}

PRIMARY_ANIM_FRAME_SEC: dict[str, float] = {
    "primary/building": 0.16,
    "primary/general": 0.26,
}


def _wave_specs(
    base_tile: int,
    rel_dir: str,
    seq: tuple[int, ...],
    slots: int = 8,
    tiles_per_slot: int = 4,
) -> list[AnimSpec]:
    """Reproduces pokeemerald VDests phase-shifted wave animations (Mauville/EverGrande/Rustboro)."""
    n = len(seq)
    out: list[AnimSpec] = []
    for k in range(slots):
        shifted = tuple(seq[(i - k) % n] for i in range(n))
        out.append((base_tile + k * tiles_per_slot, rel_dir, shifted, tiles_per_slot))
    return out


PRIMARY_ANIMS: dict[str, list[AnimSpec]] = {
    "primary/general": [
        (508, "primary/general/anim/flower", (0, 1, 0, 2), 4),
        (432, "primary/general/anim/water", (0, 1, 2, 3, 4, 5, 6, 7), 30),
        (464, "primary/general/anim/sand_water_edge", (0, 1, 2, 3, 4, 5, 6, 0), 10),
        (480, "primary/general/anim/land_water_edge", (0, 1, 2, 3), 10),
        (496, "primary/general/anim/waterfall", (0, 1, 2, 3), 6),
    ],
    "primary/building": [
        (496, "primary/building/anim/tv_turned_on", (0, 1), 4),
    ],
}

SECONDARY_ANIMS: dict[str, list[AnimSpec]] = {
    "secondary/cave": [(416, "secondary/cave/anim/lava", (0, 1, 2, 3), 4)],
    "secondary/lavaridge": [
        (160, "secondary/cave/anim/lava", (0, 1, 2, 3), 4),
        (288, "secondary/lavaridge/anim/steam", (0, 1, 2, 3), 4),
        (292, "secondary/lavaridge/anim/steam", (2, 3, 0, 1), 4),
    ],
    "secondary/dewford": [(170, "secondary/dewford/anim/flag", (0, 1, 2, 3), 6)],
    "secondary/slateport": [(224, "secondary/slateport/anim/balloons", (0, 1, 2, 3), 4)],
    "secondary/mauville": (
        _wave_specs(96, "secondary/mauville/anim/flower_1", (0, 1, 2, 3, 3, 3, 2, 1))
        + _wave_specs(128, "secondary/mauville/anim/flower_2", (0, 1, 2, 3, 3, 3, 2, 1))
    ),
    "secondary/rustboro": [
        (448, "secondary/rustboro/anim/fountain", (0, 1, 0, 1), 4),
        *_wave_specs(128, "secondary/rustboro/anim/windy_water", (0, 1, 2, 3, 4, 5, 6, 7)),
    ],
    "secondary/ever_grande": _wave_specs(
        224, "secondary/ever_grande/anim/flowers", (0, 1, 2, 3, 4, 5, 6, 7)
    ),
    "secondary/pacifidlog": [
        (464, "secondary/pacifidlog/anim/log_bridges", (0, 1, 2, 1), 30),
        (496, "secondary/pacifidlog/anim/water_currents", (0, 1, 2, 3, 4, 5, 6, 7), 8),
    ],
    "secondary/underwater": [(496, "secondary/underwater/anim/seaweed", (0, 1, 2, 3), 4)],
    "secondary/sootopolis": [
        (240, "secondary/sootopolis/anim/stormy_water", (0, 1, 2, 3, 4, 5, 6, 7), 48, "{n}_kyogre.png"),
        (288, "secondary/sootopolis/anim/stormy_water", (0, 1, 2, 3, 4, 5, 6, 7), 48, "{n}_groudon.png"),
    ],
    "secondary/sootopolis_gym": [
        (496, "secondary/sootopolis_gym/anim/side_waterfall", (0, 1, 2, 1), 12),
        (464, "secondary/sootopolis_gym/anim/front_waterfall", (0, 1, 2, 1), 20),
    ],
    "secondary/mauville_gym": [(144, "secondary/mauville_gym/anim/electric_gates", (0, 1), 16)],
    "secondary/bike_shop": [(496, "secondary/bike_shop/anim/blinking_lights", (0, 1), 9)],
    "secondary/elite_four": [
        (504, "secondary/elite_four/anim/wall_lights", (0, 1, 2, 3), 1),
        (480, "secondary/elite_four/anim/floor_light", (0, 1), 4),
    ],
    "secondary/battle_frontier_outside_west": [
        (218, "secondary/battle_frontier_outside_west/anim/flag", (0, 1, 2, 3), 6)
    ],
    "secondary/battle_frontier_outside_east": [
        (218, "secondary/battle_frontier_outside_east/anim/flag", (0, 1, 2, 3), 6)
    ],
    "secondary/battle_pyramid": [
        (151, "secondary/battle_pyramid/anim/torch", (0, 1, 2, 1), 8),
        (135, "secondary/battle_pyramid/anim/statue_shadow", (0, 1, 2, 1), 8),
    ],
}


def build_tileset_anim_patches(
    tileset_rel: str,
    is_secondary: bool,
) -> tuple[dict[int, int], list[dict[int, list[int]]]] | None:
    """Returns (tile_id -> seq_len, [8 frame patches mapping tile_id -> pixels])."""
    specs = (SECONDARY_ANIMS if is_secondary else PRIMARY_ANIMS).get(tileset_rel)
    if not specs:
        return None
    base = REPO / "data/tilesets"
    tile_periods: dict[int, int] = {}
    patches: list[dict[int, list[int]]] = [{} for _ in range(8)]
    cache: dict[Path, list[list[int]]] = {}
    offset = NUM_TILES_IN_PRIMARY if is_secondary else 0
    for spec in specs:
        start, rel, seq, count = spec[0], spec[1], spec[2], spec[3]
        pattern = spec[4] if len(spec) >= 5 else "{n}.png"
        d = base / rel
        if not all((d / pattern.format(n=n)).exists() for n in set(seq)):
            continue
        first = offset + start
        seq_len = len(seq)
        for tid in range(first, first + count):
            tile_periods[tid] = max(tile_periods.get(tid, 1), seq_len)
        for fi in range(8):
            png = d / pattern.format(n=seq[fi % seq_len])
            tiles = cache.get(png)
            if tiles is None:
                tiles = cache[png] = load_indexed_tiles(png)
            for i, blob in enumerate(tiles[:count]):
                patches[fi][first + i] = blob
    return (tile_periods, patches) if tile_periods else None


def _export_animated_frames(
    map_dir: Path,
    ground: Image.Image,
    overhead: Image.Image,
    base_bg: tuple[int, int, int, int],
    w: int,
    h: int,
    raw: bytes,
    ts: dict[str, Any],
    primary_anim: tuple[dict[int, int], list[dict[int, list[int]]]] | None,
    secondary_anim: tuple[dict[int, int], list[dict[int, list[int]]]] | None,
) -> None:
    """Exports ground_f0..f{N-1} (and overhead_f1..f{N-1} if upper metatile layers animate)."""
    tile_periods: dict[int, int] = {}
    if primary_anim:
        tile_periods.update(primary_anim[0])
    if secondary_anim:
        tile_periods.update(secondary_anim[0])
    if not tile_periods:
        return

    anim_positions: list[tuple[int, int, int]] = []
    max_period = 1
    for y in range(h):
        for x in range(w):
            mt_id = struct.unpack_from("<H", raw, (y * w + x) * 2)[0] & 0x03FF
            if mt_id < len(ts["metatiles"]):
                hit_period = 0
                for tv in ts["metatiles"][mt_id]:
                    p = tile_periods.get(tv & 0x03FF, 0)
                    if p > hit_period:
                        hit_period = p
                if hit_period > 0:
                    anim_positions.append((x, y, mt_id))
                    if hit_period > max_period:
                        max_period = hit_period
    if not anim_positions:
        return

    total_frames = 8 if max_period > 4 else 4
    # Limpia posibles frames sobrantes de compilaciones anteriores (ej. si un mapa baja de 8 a 4).
    for stale in range(total_frames, 8):
        for prefix in ("ground_f", "overhead_f"):
            p = map_dir / f"{prefix}{stale}.png"
            if p.exists():
                p.unlink()

    orig_tiles = list(ts["tiles"])
    orig_cache = ts["mt_cache"]
    overhead_changed = False
    rendered_overheads: list[Image.Image] = []

    for fi in range(total_frames):
        patched = list(orig_tiles)
        if primary_anim:
            for tid, blob in primary_anim[1][fi].items():
                if tid < len(patched):
                    patched[tid] = blob
        if secondary_anim:
            for tid, blob in secondary_anim[1][fi].items():
                if tid < len(patched):
                    patched[tid] = blob
        ts["tiles"] = patched
        ts["mt_cache"] = {}

        ag = ground.copy()
        ao = overhead.copy()
        for ax, ay, amt in anim_positions:
            box = (ax * 16, ay * 16, ax * 16 + 16, ay * 16 + 16)
            ag.paste(base_bg, box)
            ao.paste((0, 0, 0, 0), box)
            render_metatile(ag, ao, ax * 16, ay * 16, amt, ts)

        if fi == 0:
            ag.save(map_dir / "ground.png")
            base_overhead_bytes = ao.tobytes()
            rendered_overheads.append(ao)
        else:
            ag.save(map_dir / f"ground_f{fi}.png")
            if ao.tobytes() != base_overhead_bytes:
                overhead_changed = True
            rendered_overheads.append(ao)

    if overhead_changed:
        rendered_overheads[0].save(map_dir / "overhead.png")
        for fi in range(1, total_frames):
            rendered_overheads[fi].save(map_dir / f"overhead_f{fi}.png")
    else:
        for fi in range(1, 8):
            p = map_dir / f"overhead_f{fi}.png"
            if p.exists():
                p.unlink()

    ts["tiles"] = orig_tiles
    ts["mt_cache"] = orig_cache

def _extract_warps_and_fly_spot(
    map_id: str,
    mj: dict[str, Any],
    w: int,
    h: int,
    is_interior: bool,
    behaviors: list[int],
    allowed_maps: set[str],
    mj_by_map_id: dict[str, dict[str, Any]],
) -> tuple[list[dict[str, Any]], dict[str, int] | None]:
    warps: list[dict[str, Any]] = []
    fly_spot: dict[str, int] | None = {"x": 10, "y": 9} if map_id == "MAP_LITTLEROOT_TOWN" else None
    for we in mj.get("warp_events") or []:
        dest = we.get("dest_map", "")
        if dest not in allowed_maps:
            continue
        dmj = mj_by_map_id[dest]
        dw_idx = int(we.get("dest_warp_id", 0))
        dw_list = dmj.get("warp_events") or []
        dest_x, dest_y = 6, 6
        if 0 <= dw_idx < len(dw_list):
            dest_x = int(dw_list[dw_idx]["x"])
            dest_y = int(dw_list[dw_idx]["y"])
        wx, wy = int(we["x"]), int(we["y"])
        beh = behaviors[wy * w + wx] if (0 <= wx < w and 0 <= wy < h) else 0
        warps.append({
            "x": wx,
            "y": wy,
            "behavior": beh,
            "destMap": dest,
            "destX": dest_x,
            "destY": dest_y,
        })
        if not is_interior and "POKEMON_CENTER" in dest and fly_spot is None:
            fly_spot = {"x": wx, "y": min(h - 1, wy + 1)}
    return warps, fly_spot


def _extract_bg_events(
    map_id: str,
    mj: dict[str, Any],
    parsed_scripts: dict[str, Any],
    items_db: dict[str, Any],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    signs: list[dict[str, Any]] = []
    hidden_items: list[dict[str, Any]] = []
    for idx_bg, bge in enumerate(mj.get("bg_events") or []):
        btype = bge.get("type", "")
        if btype == "sign":
            txt = parsed_scripts["dialogs"].get(bge.get("script", ""), "")
            if txt:
                signs.append({"x": int(bge["x"]), "y": int(bge["y"]), "text": txt})
        elif btype == "hidden_item":
            hid_item = bge.get("item", "")
            if hid_item in items_db:
                hid_flag = bge.get("flag", "") or f"FLAG_HIDDEN_{map_id}_{bge['x']}_{bge['y']}_{idx_bg}"
                hidden_items.append({
                    "x": int(bge["x"]),
                    "y": int(bge["y"]),
                    "itemId": hid_item,
                    "flagKey": hid_flag,
                })
    return signs, hidden_items


def _extract_npcs(
    map_id: str,
    folder: str,
    mj: dict[str, Any],
    scope: dict[str, Any],
    allowed_maps: set[str],
    parsed_scripts: dict[str, Any],
    global_item_balls: dict[str, dict[str, Any]],
    gfx_registry: dict[str, dict[str, Any]],
    trainers_db: dict[str, Any],
    items_db: dict[str, Any],
    used_npcs_gfx: dict[str, dict[str, Any]],
) -> tuple[list[dict[str, Any]], list[int]]:
    npcs: list[dict[str, Any]] = []
    trainer_levels: list[int] = []

    for idx_o, obj in enumerate(mj.get("object_events") or []):
        gfx = obj.get("graphics_id", "")
        flag = obj.get("flag", "0")
        if flag in STORY_HIDDEN_FLAGS or gfx.startswith("OBJ_EVENT_GFX_VAR_") or gfx not in gfx_registry:
            continue
        gfx_info = gfx_registry[gfx]
        used_npcs_gfx[gfx] = gfx_info

        script = obj.get("script", "")
        mov = obj.get("movement_type", "MOVEMENT_TYPE_FACE_DOWN")
        facing = "up" if "UP" in mov else "left" if "LEFT" in mov else "right" if "RIGHT" in mov else "down"

        action = "dialog"
        role_name = "Aldeano"
        dialog = parsed_scripts["dialogs"].get(script, "¡Bienvenido a Hoenn!")
        trainer_id = ""
        sight_range = 0
        shop_items: list[str] = []
        item_id = ""
        item_qty = 0
        hm_req = ""
        flag_key = flag if flag not in ("0", "") else ""

        if map_id == "MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM" and (
            obj.get("local_id") == "LOCALID_CHAMPIONS_ROOM_WALLACE" or gfx == "OBJ_EVENT_GFX_WALLACE"
        ):
            action = "trainer"
            trainer_id = "TRAINER_WALLACE"
            tr_def = trainers_db.get(trainer_id)
            if tr_def:
                role_name = f"{tr_def['className']} Plubio"
                for pm in tr_def.get("party", []):
                    trainer_levels.append(int(pm.get("level", 55)))
            else:
                role_name = "Campeón Plubio"
            dialog = (
                parsed_scripts["dialogs"].get("EverGrandeCity_ChampionsRoom_EventScript_Wallace")
                or "PLUBIO: Has llegado hasta la cima de la Liga Pokémon. ¿Quién baila con más elegancia con sus Pokémon en Hoenn? ¡Llegó la hora de saberlo!"
            )
        elif map_id == "MAP_MAGMA_HIDEOUT_4F" and gfx == "OBJ_EVENT_GFX_GROUDON_ASLEEP":
            role_name = "Groudon"
            dialog = "Groudon duerme profundamente en el corazón del volcán..."
        elif map_id == "MAP_SKY_PILLAR_TOP" and gfx == "OBJ_EVENT_GFX_RAYQUAZA_STILL":
            role_name = "Rayquaza"
            dialog = "¡Gyaaaas! ¡Rayquaza contempla los cielos desde la cima del Pilar Celeste!"
        elif script == "LittlerootTown_ProfessorBirchsLab_EventScript_Birch":
            action = "starter"
            role_name = "Prof. Abedul"
            dialog = "Elige uno de estos 3 Pokémon para iniciar tu aventura por Hoenn."
        elif script in parsed_scripts["healers"] or "Nurse" in script or gfx == "OBJ_EVENT_GFX_NURSE":
            action = "heal"
            role_name = "Enfermera Joy"
            dialog = "¡Bienvenido al Centro Pokémon! Hemos curado por completo a tu equipo."
        elif script in parsed_scripts["shops"] or ("_Mart" in folder and gfx == "OBJ_EVENT_GFX_MART_EMPLOYEE"):
            action = "shop"
            role_name = "Dependiente"
            dialog = "¡Bienvenido! ¿En qué puedo ayudarte?"
            shop_items = parsed_scripts["shops"].get(script, ["ITEM_POKE_BALL", "ITEM_POTION", "ITEM_ANTIDOTE"])
        elif gfx in HM_OBSTACLE_GFX:
            hm_req, role_name = HM_OBSTACLE_GFX[gfx]
            action = "obstacle"
            if not flag_key:
                flag_key = f"OBS_{hm_req.upper()}_{map_id}_{obj['x']}_{obj['y']}"
            dialog = ""
        elif gfx == "OBJ_EVENT_GFX_ITEM_BALL":
            if (
                script in parsed_scripts.get("wildTraps", set())
                or "Voltorb" in script
                or "Electrode" in script
            ):
                continue
            ib = parsed_scripts["itemBalls"].get(script) or global_item_balls.get(script)
            if not ib and script == "Common_EventScript_FindItem":
                cand_item = str(obj.get("trainer_sight_or_berry_tree_id", ""))
                if cand_item.startswith("ITEM_") and cand_item in items_db:
                    qty_raw = int(obj.get("movement_range_x", 0) or 0)
                    ib = {"itemId": cand_item, "quantity": qty_raw if qty_raw > 0 else 1}
            if not ib:
                continue
            action = "item_ball"
            role_name = "Objeto"
            item_id = ib["itemId"]
            item_qty = ib["quantity"]
            if not flag_key:
                flag_key = f"ITEM_BALL_{map_id}_{obj['x']}_{obj['y']}"
            dialog = ""
        elif script in parsed_scripts["trainers"]:
            tr_meta = parsed_scripts["trainers"][script]
            trainer_id = tr_meta["trainerId"]
            tr_def = trainers_db.get(trainer_id)
            action = "trainer"
            if tr_def:
                role_name = f"{tr_def['className']} {tr_def['name']}"
                for pm in tr_def.get("party", []):
                    trainer_levels.append(int(pm.get("level", 5)))
            else:
                role_name = "Entrenador"
            dialog = tr_meta["intro"]
            if obj.get("trainer_type") != "TRAINER_TYPE_NONE":
                sr = str(obj.get("trainer_sight_or_berry_tree_id", "0"))
                if sr.isdigit():
                    sight_range = int(sr)

        npc_entry: dict[str, Any] = {
            "id": obj.get("local_id") or f"NPC_{idx_o}",
            "sprite": gfx_info["sprite"],
            "name": role_name,
            "x": int(obj["x"]),
            "y": int(obj["y"]),
            "facing": facing,
            "movementType": mov,
            "movementRangeX": int(obj.get("movement_range_x", 0) or 0),
            "movementRangeY": int(obj.get("movement_range_y", 0) or 0),
            "action": action,
            "dialog": dialog,
        }
        if trainer_id:
            npc_entry["trainerId"] = trainer_id
            npc_entry["sightRange"] = sight_range
        if shop_items:
            npc_entry["shopItems"] = shop_items
        if item_id:
            npc_entry["itemId"] = item_id
            npc_entry["quantity"] = item_qty
            npc_entry["flagKey"] = flag_key
        if hm_req:
            npc_entry["hmRequired"] = hm_req
            npc_entry["flagKey"] = flag_key
        npcs.append(npc_entry)

    for fl in scope.get("ferryLinks", []):
        if fl["mapId"] != map_id or fl["destMap"] not in allowed_maps:
            continue
        gfx = fl["gfx"]
        gfx_info = gfx_registry.get(gfx, {"relPng": "people/sailor.png", "sprite": "sailor", "frameWidth": 16, "frameHeight": 32})
        used_npcs_gfx[gfx] = gfx_info
        npcs.append({
            "id": fl["id"],
            "sprite": gfx_info["sprite"],
            "name": fl["name"],
            "x": int(fl["x"]),
            "y": int(fl["y"]),
            "facing": fl["facing"],
            "movementType": "MOVEMENT_TYPE_FACE_DOWN",
            "action": "ferry",
            "dialog": f"{fl['destMap']}:{fl['destX']}:{fl['destY']}:{fl.get('vessel', 'boat')}:{fl.get('destLabel', '')}",
        })

    return npcs, trainer_levels

def _load_door_registry(ts_sym_to_dir: dict[str, str]) -> dict[tuple[str, int], dict[str, Any]]:
    """Parsea src/field_door.c e include/constants/metatile_labels.h (rama Hoenn !IS_FRLG)."""
    door_c = REPO / "src/field_door.c"
    labels_h = REPO / "include/constants/metatile_labels.h"
    if not door_c.exists() or not labels_h.exists():
        return {}

    metatile_vals: dict[str, int] = {}
    for m in re.finditer(r"#define\s+(METATILE_\w+)\s+(0x[0-9A-Fa-f]+|\d+)", labels_h.read_text(encoding="utf-8", errors="ignore")):
        metatile_vals[m.group(1)] = int(m.group(2), 0)

    src = door_c.read_text(encoding="utf-8", errors="ignore")
    tiles_map: dict[str, str] = {}
    for m in re.finditer(r'static\s+const\s+u8\s+(sDoorAnimTiles_\w+)\[\]\s*=\s*INCBIN_U8\("([^"]+)"\)', src):
        tiles_map[m.group(1)] = m.group(2).replace(".4bpp", ".png")

    pals_map: dict[str, list[int]] = {}
    for m in re.finditer(r"static\s+const\s+u8\s+(sDoorAnimPalettes_\w+)\[\]\s*=\s*\{([^}]+)\}", src):
        pals_map[m.group(1)] = [int(x.strip(), 0) for x in m.group(2).split(",") if x.strip()]

    tbl_match = re.search(r"sDoorAnimGraphicsTable\[\]\s*=\s*\{(.*?)\n\};", src, re.S)
    if not tbl_match:
        return {}
    tbl_body = tbl_match.group(1)
    # Quedarnos solo con el bloque #if !IS_FRLG (antes de #else)
    if "#else" in tbl_body:
        tbl_body = tbl_body.split("#else", 1)[0]

    sound_map = {
        "DOOR_SOUND_NORMAL": "normal",
        "DOOR_SOUND_SLIDING": "sliding",
        "DOOR_SOUND_ARENA": "arena",
    }
    registry: dict[tuple[str, int], dict[str, Any]] = {}
    entry_re = re.compile(
        r"\{\s*(METATILE_\w+)\s*,\s*&(gTileset_\w+)\s*,\s*(DOOR_SOUND_\w+)\s*,\s*(\d+)\s*,\s*(sDoorAnimTiles_\w+)\s*,\s*(sDoorAnimPalettes_\w+)\s*\}"
    )
    for m in entry_re.finditer(tbl_body):
        mt_name, ts_sym, snd, size_s, tiles_sym, pal_sym = m.groups()
        mt_id = metatile_vals.get(mt_name)
        ts_dir = ts_sym_to_dir.get(ts_sym)
        png_rel = tiles_map.get(tiles_sym)
        pals = pals_map.get(pal_sym)
        if mt_id is None or not ts_dir or not png_rel or not pals or len(pals) < 8:
            continue
        png_path = REPO / png_rel
        if not png_path.exists():
            continue
        registry[(ts_dir, mt_id)] = {
            "slug": Path(png_rel).stem,
            "pngPath": png_path,
            "size": int(size_s),
            "sound": sound_map.get(snd, "normal"),
            "palettes": pals[:8],
        }
    return registry


def _export_door_strip(
    door_def: dict[str, Any],
    ts: dict[str, Any],
    doors_dir: Path,
    exported_cache: dict[tuple[str, tuple[tuple[int, int, int], ...]], str],
) -> str:
    """Exporta tira horizontal de 3 frames RGBA (48x32 o 96x32) usando las paletas reales del tileset."""
    pals = ts["palettes"]
    pal_indices = door_def["palettes"]
    # Firma única por paleta efectiva para deduplicar PNGs idénticos entre mapas
    pal_sig = tuple(
        c
        for pi in pal_indices
        for c in (pals[pi] if pi < len(pals) else pals[0])
    )
    cache_key = (door_def["slug"], pal_sig)
    if cache_key in exported_cache:
        return exported_cache[cache_key]

    size = door_def["size"]
    frame_w = 16 * size
    frame_h = 32
    tiles_per_frame = 8 * size
    raw_tiles = load_indexed_tiles(door_def["pngPath"])
    strip = Image.new("RGBA", (frame_w * 3, frame_h), (0, 0, 0, 0))
    px = strip.load()

    def blit_8x8(tile_pixels: list[int], pal_idx: int, ox: int, oy: int) -> None:
        pal = pals[pal_idx] if pal_idx < len(pals) else pals[0]
        for i, ci in enumerate(tile_pixels):
            if ci == 0:
                continue
            r, g, b = pal[ci] if ci < len(pal) else (0, 0, 0)
            px[ox + (i & 7), oy + (i >> 3)] = (r, g, b, 255)

    for fi in range(3):
        base_t = fi * tiles_per_frame
        fx = fi * frame_w
        if base_t + tiles_per_frame > len(raw_tiles):
            break
        # Mismo layout que DrawCurrentDoorAnimFrame en src/field_door.c
        blocks = (
            [(0, 0, 0, 0), (4, 0, 16, 4)]
            if size == 1
            else [(0, 0, 0, 0), (4, 0, 16, 4), (8, 16, 0, 0), (12, 16, 16, 4)]
        )
        for t_off, bx, by, p_off in blocks:
            for sub in range(4):
                sx = (sub & 1) * 8
                sy = (sub >> 1) * 8
                blit_8x8(raw_tiles[base_t + t_off + sub], pal_indices[p_off + sub], fx + bx + sx, by + sy)

    doors_dir.mkdir(parents=True, exist_ok=True)
    # Nombre determinista independiente del orden de mapas
    if any(k[0] == door_def["slug"] for k in exported_cache):
        pal_hash = hashlib.md5(repr(pal_sig).encode("ascii")).hexdigest()[:6]
        sprite_key = f"{door_def['slug']}_{pal_hash}"
    else:
        sprite_key = door_def["slug"]
    strip.save(doors_dir / f"{sprite_key}.png")
    exported_cache[cache_key] = sprite_key
    return sprite_key


def _can_transition_elevation(e1: int, e2: int) -> bool:
    return e1 == e2 or e1 in (0, 15) or e2 in (0, 15)


_DIR_DELTAS: dict[str, tuple[int, int]] = {
    "UP": (0, -1),
    "DOWN": (0, 1),
    "LEFT": (-1, 0),
    "RIGHT": (1, 0),
}

_STATIC_NPC_ACTIONS = {"heal", "shop", "ferry", "item_ball", "obstacle", "starter", "static_encounter", "story_event"}


def _apply_story_events(
    map_id: str,
    npcs: list[dict[str, Any]],
    story_by_map: dict[str, list[dict[str, Any]]],
    gfx_registry: dict[str, dict[str, Any]],
    used_npcs_gfx: dict[str, dict[str, Any]],
) -> None:
    """Applies declarative static_encounter overlays from tools/story_events.json onto map NPCs."""
    entries = story_by_map.get(map_id)
    if not entries:
        return
    for ev in entries:
        spec = ev.get("staticEncounter") or {}
        defeated_flag = str(spec.get("defeatedFlag", ""))
        npc_id = str(ev.get("npcId", ""))
        gfx = str(ev.get("gfx", ""))
        if gfx and gfx in gfx_registry:
            used_npcs_gfx[gfx] = gfx_registry[gfx]
            sprite_name = gfx_registry[gfx]["sprite"]
        else:
            sprite_name = str(ev.get("sprite", ""))

        target: dict[str, Any] | None = None
        if npc_id:
            for n in npcs:
                if n.get("id") == npc_id:
                    target = n
                    break
        if target is None and sprite_name:
            ex, ey = int(ev.get("x", -1)), int(ev.get("y", -1))
            for n in npcs:
                if n.get("sprite") == sprite_name and int(n.get("x", -99)) == ex and int(n.get("y", -99)) == ey:
                    target = n
                    break

        if target is None:
            target = {
                "id": npc_id or f"STATIC_{map_id}_{len(npcs)}",
                "sprite": sprite_name,
                "name": str(ev.get("name", "Pokémon")),
                "x": int(ev.get("x", 0)),
                "y": int(ev.get("y", 0)),
                "facing": str(ev.get("facing", "down")),
                "movementType": "MOVEMENT_TYPE_FACE_DOWN",
                "movementRangeX": 0,
                "movementRangeY": 0,
                "action": "static_encounter",
                "dialog": str(spec.get("introDialog", "")),
            }
            npcs.append(target)
        else:
            if sprite_name:
                target["sprite"] = sprite_name
            if ev.get("name"):
                target["name"] = str(ev["name"])
            if ev.get("facing"):
                target["facing"] = str(ev["facing"])
            target["action"] = "static_encounter"
            target["dialog"] = str(spec.get("introDialog", target.get("dialog", "")))

        if defeated_flag:
            target["flagKey"] = defeated_flag
        if ev.get("showIf"):
            target["showIf"] = ev["showIf"]
        target["staticEncounter"] = spec


def _apply_story_npc_links(
    map_id: str,
    npcs: list[dict[str, Any]],
    links_by_map: dict[str, list[dict[str, Any]]],
) -> None:
    """Binds declarative story_event links from tools/story_events.json onto existing map NPCs."""
    links = links_by_map.get(map_id)
    if not links:
        return
    for lnk in links:
        npc_id = str(lnk.get("npcId", ""))
        event_id = str(lnk.get("eventId", ""))
        if not npc_id or not event_id:
            continue
        for n in npcs:
            if n.get("id") == npc_id:
                n["action"] = "story_event"
                n["storyEventId"] = event_id
                n.pop("trainerId", None)
                n.pop("sightRange", None)
                if lnk.get("name"):
                    n["name"] = str(lnk["name"])
                if lnk.get("dialog"):
                    n["dialog"] = str(lnk["dialog"])
                break


def _apply_warp_gates(
    map_id: str,
    warps: list[dict[str, Any]],
    npcs: list[dict[str, Any]],
    warp_gates_by_map: dict[str, list[dict[str, Any]]],
) -> None:
    """Applies declarative warpGates from story_events.json plus Petalburg Gym forward door gates."""
    for wg in warp_gates_by_map.get(map_id, []):
        dest_map = str(wg.get("destMap", ""))
        has_xy = "x" in wg and "y" in wg
        gx = int(wg.get("x", -1))
        gy = int(wg.get("y", -1))
        gate = wg.get("gate")
        msg = str(wg.get("lockedMessage", ""))
        for wp in warps:
            if dest_map and wp.get("destMap") != dest_map:
                continue
            if has_xy and (int(wp["x"]) != gx or int(wp["y"]) != gy):
                continue
            if gate:
                wp["gate"] = gate
            if msg:
                wp["lockedMessage"] = msg

    if map_id == "MAP_PETALBURG_CITY_GYM":
        # Lock only forward doors (destY < srcY) in rooms that have a room trainer;
        # always keep entrance doors and backward/exit warps unlocked to avoid soft-locks.
        room_trainers = [
            (int(n["y"]), str(n["trainerId"]), str(n.get("name", "el entrenador")))
            for n in npcs
            if n.get("action") == "trainer" and n.get("trainerId")
        ]
        for wp in warps:
            if wp.get("destMap") != "MAP_PETALBURG_CITY_GYM":
                continue
            src_y = int(wp["y"])
            dest_y = int(wp["destY"])
            if dest_y >= src_y:
                continue
            for ty, tid, tname in room_trainers:
                if 0 <= ty - src_y <= 4:
                    wp["gate"] = {"requireFlags": [f"trainer:{tid}"]}
                    wp["lockedMessage"] = f"La puerta está cerrada. Derrota primero a {tname} en esta sala."
                    break


def _stable_npc_hash(map_id: str, npc_id: str, x: int, y: int) -> int:
    digest = hashlib.md5(f"{map_id}:{npc_id}:{x}:{y}".encode("utf-8")).digest()
    return int.from_bytes(digest[:4], "little")


def _assign_npc_patrols(
    map_id: str,
    w: int,
    h: int,
    walkable: list[int],
    tall_grass: list[int],
    elevations: list[int],
    warps: list[dict[str, Any]],
    signs: list[dict[str, Any]],
    hidden_items: list[dict[str, Any]],
    fly_spot: dict[str, int] | None,
    npcs: list[dict[str, Any]],
) -> None:
    """Computes collision-safe, non-overlapping closed patrol loops shared by server & client."""
    reserved: set[tuple[int, int]] = set()
    for wp in warps:
        reserved.add((int(wp["x"]), int(wp["y"])))
        # Keep tile directly below exterior doors clear so players never exit onto a patrolling NPC.
        reserved.add((int(wp["x"]), int(wp["y"]) + 1))
    for sg in signs:
        reserved.add((int(sg["x"]), int(sg["y"])))
    for hi in hidden_items:
        reserved.add((int(hi["x"]), int(hi["y"])))
    if fly_spot is not None:
        reserved.add((int(fly_spot["x"]), int(fly_spot["y"])))
    for npc in npcs:
        reserved.add((int(npc["x"]), int(npc["y"])))

    for npc in npcs:
        if npc.get("action") in _STATIC_NPC_ACTIONS:
            continue
        mov = str(npc.get("movementType", ""))
        hx, hy = int(npc["x"]), int(npc["y"])
        if not (0 <= hx < w and 0 <= hy < h):
            continue
        rx = min(max(int(npc.get("movementRangeX", 0)), 0), 8)
        ry = min(max(int(npc.get("movementRangeY", 0)), 0), 8)
        is_wander = mov.startswith("MOVEMENT_TYPE_WANDER_")
        is_walk_axis = mov in (
            "MOVEMENT_TYPE_WALK_UP_AND_DOWN",
            "MOVEMENT_TYPE_WALK_DOWN_AND_UP",
            "MOVEMENT_TYPE_WALK_LEFT_AND_RIGHT",
            "MOVEMENT_TYPE_WALK_RIGHT_AND_LEFT",
        )
        is_walk_seq = mov.startswith("MOVEMENT_TYPE_WALK_SEQUENCE_")
        if not (is_wander or is_walk_axis or is_walk_seq):
            continue

        spawn_in_grass = tall_grass[hy * w + hx] == 1
        min_x, max_x = max(0, hx - rx), min(w - 1, hx + rx)
        min_y, max_y = max(0, hy - ry), min(h - 1, hy + ry)

        def can_step(fx: int, fy: int, tx: int, ty: int, own_visited: set[tuple[int, int]]) -> bool:
            if not (min_x <= tx <= max_x and min_y <= ty <= max_y):
                return False
            idx = ty * w + tx
            if walkable[idx] != 1:
                return False
            if not spawn_in_grass and tall_grass[idx] == 1:
                return False
            if not _can_transition_elevation(elevations[fy * w + fx], elevations[idx]):
                return False
            if (tx, ty) in reserved and (tx, ty) != (hx, hy) and (tx, ty) not in own_visited:
                return False
            return True

        def walk_line(sx: int, sy: int, dx: int, dy: int, limit: int, own: set[tuple[int, int]]) -> list[tuple[int, int]]:
            pts: list[tuple[int, int]] = []
            cx, cy = sx, sy
            for _ in range(limit):
                nx, ny = cx + dx, cy + dy
                if not can_step(cx, cy, nx, ny, own):
                    break
                pts.append((nx, ny))
                own.add((nx, ny))
                cx, cy = nx, ny
            return pts

        path: list[tuple[int, int]] = []
        own: set[tuple[int, int]] = {(hx, hy)}
        h_val = _stable_npc_hash(map_id, str(npc["id"]), hx, hy)

        if is_walk_seq:
            parts = mov.removeprefix("MOVEMENT_TYPE_WALK_SEQUENCE_").split("_")
            if len(parts) == 4 and all(p in _DIR_DELTAS for p in parts):
                # Trace exact closed loop (rectangle when all 4 sides clear).
                seq_pts: list[tuple[int, int]] = [(hx, hy)]
                cx, cy = hx, hy
                for p in parts:
                    dx, dy = _DIR_DELTAS[p]
                    leg = rx if dx != 0 else ry
                    if leg <= 0:
                        leg = 1
                    for _ in range(leg):
                        nx, ny = cx + dx, cy + dy
                        if not can_step(cx, cy, nx, ny, own):
                            break
                        if (nx, ny) == (hx, hy) and len(seq_pts) >= 4:
                            cx, cy = nx, ny
                            break
                        seq_pts.append((nx, ny))
                        own.add((nx, ny))
                        cx, cy = nx, ny
                # Ensure closed loop (last tile adjacent to first).
                if len(seq_pts) >= 2 and abs(seq_pts[-1][0] - hx) + abs(seq_pts[-1][1] - hy) == 1:
                    path = seq_pts
                elif len(seq_pts) >= 2:
                    # Backtrack cleanly to form a valid closed back-and-forth path.
                    path = seq_pts + list(reversed(seq_pts[1:-1]))
        elif mov in ("MOVEMENT_TYPE_WALK_UP_AND_DOWN", "MOVEMENT_TYPE_WALK_DOWN_AND_UP", "MOVEMENT_TYPE_WANDER_UP_AND_DOWN"):
            if mov == "MOVEMENT_TYPE_WANDER_UP_AND_DOWN":
                up_pts = walk_line(hx, hy, 0, -1, max(ry, 0), own)
                dn_pts = walk_line(hx, hy, 0, 1, max(ry, 0), own)
                chain = [(hx, hy)] + up_pts + list(reversed(up_pts[:-1]))
                if up_pts:
                    chain.append((hx, hy))
                if dn_pts:
                    if not up_pts:
                        chain = [(hx, hy)]
                    chain += dn_pts + list(reversed(dn_pts[:-1]))
                if len(chain) >= 2 and chain[-1] == (hx, hy):
                    chain.pop()
                path = chain
            else:
                dy = -1 if mov == "MOVEMENT_TYPE_WALK_UP_AND_DOWN" else 1
                leg = walk_line(hx, hy, 0, dy, ry, own)
                if leg:
                    path = [(hx, hy)] + leg + list(reversed(leg[:-1]))
        elif mov in ("MOVEMENT_TYPE_WALK_LEFT_AND_RIGHT", "MOVEMENT_TYPE_WALK_RIGHT_AND_LEFT", "MOVEMENT_TYPE_WANDER_LEFT_AND_RIGHT"):
            if mov == "MOVEMENT_TYPE_WANDER_LEFT_AND_RIGHT":
                lt_pts = walk_line(hx, hy, -1, 0, max(rx, 0), own)
                rt_pts = walk_line(hx, hy, 1, 0, max(rx, 0), own)
                chain = [(hx, hy)] + lt_pts + list(reversed(lt_pts[:-1]))
                if lt_pts:
                    chain.append((hx, hy))
                if rt_pts:
                    if not lt_pts:
                        chain = [(hx, hy)]
                    chain += rt_pts + list(reversed(rt_pts[:-1]))
                if len(chain) >= 2 and chain[-1] == (hx, hy):
                    chain.pop()
                path = chain
            else:
                dx = -1 if mov == "MOVEMENT_TYPE_WALK_LEFT_AND_RIGHT" else 1
                leg = walk_line(hx, hy, dx, 0, rx, own)
                if leg:
                    path = [(hx, hy)] + leg + list(reversed(leg[:-1]))
        elif mov == "MOVEMENT_TYPE_WANDER_AROUND":
            # Build a compact natural-looking closed walk around (hx, hy) inside [rx, ry].
            dirs_order = [(0, 1), (1, 0), (0, -1), (-1, 0)]
            rot = h_val % 4
            dirs_order = dirs_order[rot:] + dirs_order[:rot]
            # First try a 2x2 or 3x2 closed loop if space allows.
            found_loop: list[tuple[int, int]] = []
            for d1x, d1y in dirs_order:
                for d2x, d2y in dirs_order:
                    if d1x * d2x + d1y * d2y != 0:
                        continue
                    p1 = (hx + d1x, hy + d1y)
                    p2 = (p1[0] + d2x, p1[1] + d2y)
                    p3 = (hx + d2x, hy + d2y)
                    if (
                        can_step(hx, hy, p1[0], p1[1], own)
                        and can_step(p1[0], p1[1], p2[0], p2[1], own)
                        and can_step(p2[0], p2[1], p3[0], p3[1], own)
                        and can_step(p3[0], p3[1], hx, hy, own)
                    ):
                        found_loop = [(hx, hy), p1, p2, p3]
                        break
                if found_loop:
                    break
            if found_loop:
                path = found_loop
            else:
                # Fallback: out-and-back excursions along up to 2 valid orthogonal arms.
                arms: list[list[tuple[int, int]]] = []
                for dx, dy in dirs_order:
                    lim = min(2, rx if dx != 0 else ry)
                    if lim <= 0:
                        continue
                    arm = walk_line(hx, hy, dx, dy, lim, own)
                    if arm:
                        arms.append(arm)
                    if len(arms) >= 2:
                        break
                if arms:
                    chain = []
                    for arm in arms:
                        chain.append((hx, hy))
                        chain.extend(arm)
                        chain.extend(reversed(arm[:-1]))
                    path = chain

        # Validate closed loop integrity (every consecutive step is orthogonal distance 1).
        if len(path) >= 2:
            valid_loop = all(
                abs(path[i][0] - path[(i + 1) % len(path)][0]) + abs(path[i][1] - path[(i + 1) % len(path)][1]) == 1
                for i in range(len(path))
            )
            if valid_loop:
                npc["patrolPath"] = [[px, py] for px, py in path]
                npc["patrolStepMs"] = 267
                npc["patrolPauseMs"] = (1400 + (h_val % 11) * 140) if is_wander else 0
                npc["patrolPhaseMs"] = (h_val * 37) % 3600
                for pt in path:
                    reserved.add(pt)

def export_world() -> tuple[dict[str, Any], dict[str, Any], dict[str, dict[str, Any]]]:
    scope = json.loads(SCOPE_PATH.read_text(encoding="utf-8"))
    story_by_map: dict[str, list[dict[str, Any]]] = {}
    links_by_map: dict[str, list[dict[str, Any]]] = {}
    triggers_by_map: dict[str, list[dict[str, Any]]] = {}
    warp_gates_by_map: dict[str, list[dict[str, Any]]] = {}
    if STORY_EVENTS_PATH.exists():
        story_cfg = json.loads(STORY_EVENTS_PATH.read_text(encoding="utf-8"))
        for ev in story_cfg.get("staticEncounters", []):
            mid = ev.get("mapId", "")
            if mid:
                story_by_map.setdefault(mid, []).append(ev)
        for lnk in story_cfg.get("storyNpcLinks", []):
            mid = lnk.get("mapId", "")
            if mid:
                links_by_map.setdefault(mid, []).append(lnk)
        for trig in story_cfg.get("triggers", []):
            mid = trig.get("mapId", "")
            if mid:
                triggers_by_map.setdefault(mid, []).append({
                    "id": str(trig["id"]),
                    "x": int(trig["x"]),
                    "y": int(trig["y"]),
                    "w": max(1, int(trig.get("w", 1))),
                    "h": max(1, int(trig.get("h", 1))),
                    "eventId": str(trig["eventId"]),
                })
        for wg in story_cfg.get("warpGates", []):
            mid = wg.get("mapId", "")
            if mid:
                warp_gates_by_map.setdefault(mid, []).append(wg)
    layouts_json = json.loads((REPO / "data/layouts/layouts.json").read_text(encoding="utf-8"))
    layout_by_id = {l["id"]: l for l in layouts_json.get("layouts", [])}
    ts_sym_to_dir = build_tileset_symbol_to_dir()
    door_registry = _load_door_registry(ts_sym_to_dir)
    doors_dir = PACK / "sprites" / "doors"
    exported_doors_cache: dict[tuple[str, tuple[tuple[int, int, int], ...]], str] = {}
    mapsec_names = build_region_map_names()
    mapsec_coords: dict[str, tuple[int, int]] = {}
    rms_path = REPO / "src/data/region_map/region_map_sections.json"
    if rms_path.exists():
        rms_data = json.loads(rms_path.read_text(encoding="utf-8"))
        for sec in rms_data.get("map_sections", []):
            if "id" in sec and "x" in sec and "y" in sec:
                mapsec_coords[sec["id"]] = (int(sec["x"]), int(sec["y"]))
    gfx_registry = build_object_event_gfx_registry()
    global_item_balls = parse_global_item_ball_scripts()
    wild_enc = json.loads((BACKEND_DATA / "wild_encounters_es.json").read_text(encoding="utf-8"))
    trainers_db = json.loads((BACKEND_DATA / "trainers_es.json").read_text(encoding="utf-8"))
    items_db = json.loads((BACKEND_DATA / "items_es.json").read_text(encoding="utf-8"))

    scope_maps = discover_scope_maps(scope, layout_by_id, ts_sym_to_dir)
    mj_by_map_id: dict[str, dict[str, Any]] = {it["mapId"]: it["mj"] for it in scope_maps}
    allowed_maps = set(mj_by_map_id.keys())
    required_badges_cfg: dict[str, int] = scope.get("requiredBadgesByMap", {})

    ts_cache: dict[tuple[str, str], dict[str, Any]] = {}
    used_npcs_gfx: dict[str, dict[str, Any]] = {}
    server_maps: dict[str, Any] = {}
    client_maps: dict[str, Any] = {}

    primary_anim_cache: dict[str, tuple[dict[int, int], list[dict[int, list[int]]]] | None] = {}
    secondary_anim_cache: dict[str, tuple[dict[int, int], list[dict[int, list[int]]]] | None] = {}

    for item in scope_maps:
        spec, mj, folder, map_id = item["spec"], item["mj"], item["folder"], item["mapId"]
        layout = layout_by_id[mj["layout"]]
        w, h = int(layout["width"]), int(layout["height"])
        primary_rel = ts_sym_to_dir[layout["primary_tileset"]]
        secondary_rel = ts_sym_to_dir[layout["secondary_tileset"]]
        key = (primary_rel, secondary_rel)
        if key not in ts_cache:
            ts_cache[key] = load_tileset_pair(*key)
        ts = ts_cache[key]

        map_type = mj.get("map_type", "MAP_TYPE_TOWN")
        # Parity with pokeemerald IsMapTypeOutdoors: everything else counts as interior.
        is_interior = map_type not in OUTDOOR_MAP_TYPES
        # Legacy building-only flag: keeps battle env, fly spots, and backdrop color unchanged.
        is_building = map_type in ("MAP_TYPE_INDOOR", "MAP_TYPE_SECRET_BASE")
        weather = WEATHER_OVERRIDES.get(map_id, mj.get("weather", "WEATHER_NONE"))
        p0 = ts["palettes"][0][0] if ts["palettes"] else (12, 16, 22)
        base_bg = (p0[0], p0[1], p0[2], 255) if not is_building else (12, 16, 22, 255)
        ground = Image.new("RGBA", (w * 16, h * 16), base_bg)
        overhead = Image.new("RGBA", (w * 16, h * 16), (0, 0, 0, 0))

        raw = (REPO / layout["blockdata_filepath"]).read_bytes()
        walkable: list[int] = []
        tall_grass: list[int] = []
        behaviors: list[int] = []
        elevations: list[int] = []
        has_water = False

        for y in range(h):
            for x in range(w):
                cell = struct.unpack_from("<H", raw, (y * w + x) * 2)[0]
                mt_id = cell & 0x03FF
                collision = (cell >> 10) & 0x03
                elevation = (cell >> 12) & 0x0F
                behavior, _ = render_metatile(ground, overhead, x * 16, y * 16, mt_id, ts)
                is_surf_water = (behavior in WATER_SURF_BEHAVIORS) or (elevation == ELEVATION_SURF and behavior != MB_SHALLOW_WATER)
                if is_surf_water:
                    has_water = True
                walkable.append(1 if (collision == 0 and not is_surf_water) else 0)
                tall_grass.append(1 if behavior in (MB_TALL_GRASS, MB_LONG_GRASS, MB_LONG_GRASS_SOUTH_EDGE) else 0)
                behaviors.append(behavior)
                elevations.append(elevation)

        for ox, oy in scope.get("walkableOverrides", {}).get(map_id, []):
            if 0 <= ox < w and 0 <= oy < h:
                walkable[oy * w + ox] = 1

        border_path = REPO / layout["border_filepath"]
        border_g = Image.new("RGBA", (32, 32), (16, 20, 26, 255))
        border_o = Image.new("RGBA", (32, 32), (0, 0, 0, 0))
        if border_path.exists():
            braw = border_path.read_bytes()
            for bi in range(min(4, len(braw) // 2)):
                mt_id = struct.unpack_from("<H", braw, bi * 2)[0] & 0x03FF
                render_metatile(border_g, border_o, (bi % 2) * 16, (bi // 2) * 16, mt_id, ts)
            border_g = Image.alpha_composite(border_g, border_o)

        map_dir = PACK / "maps" / map_id
        map_dir.mkdir(parents=True, exist_ok=True)
        ground.save(map_dir / "ground.png")
        overhead.save(map_dir / "overhead.png")
        border_g.save(map_dir / "border.png")

        if primary_rel not in primary_anim_cache:
            primary_anim_cache[primary_rel] = build_tileset_anim_patches(primary_rel, is_secondary=False)
        if secondary_rel not in secondary_anim_cache:
            secondary_anim_cache[secondary_rel] = build_tileset_anim_patches(secondary_rel, is_secondary=True)
        primary_anim = primary_anim_cache[primary_rel]
        secondary_anim = secondary_anim_cache[secondary_rel]
        if primary_anim or secondary_anim:
            _export_animated_frames(
                map_dir, ground, overhead, base_bg, w, h, raw, ts,
                primary_anim, secondary_anim,
            )

        connections = [c for c in (mj.get("connections") or []) if c.get("map") in allowed_maps]
        warps, fly_spot = _extract_warps_and_fly_spot(map_id, mj, w, h, is_building, behaviors, allowed_maps, mj_by_map_id)
        door_lights: list[dict[str, int]] = []
        if not is_interior:
            seen_doors: set[tuple[int, int]] = set()
            for wp in warps:
                dest_type = mj_by_map_id[wp["destMap"]].get("map_type", "")
                if dest_type == "MAP_TYPE_INDOOR" and (wp["x"], wp["y"]) not in seen_doors:
                    seen_doors.add((wp["x"], wp["y"]))
                    door_lights.append({"x": wp["x"], "y": wp["y"]})

        doors: list[dict[str, Any]] = []
        seen_anim_doors: set[tuple[int, int]] = set()
        for wp in warps:
            wx, wy = wp["x"], wp["y"]
            if not (0 <= wx < w and 0 <= wy < h) or (wx, wy) in seen_anim_doors:
                continue

            mt_id = struct.unpack_from("<H", raw, (wy * w + wx) * 2)[0] & 0x03FF
            ddef = door_registry.get((primary_rel, mt_id)) or door_registry.get((secondary_rel, mt_id))
            if ddef is None:
                continue

            seen_anim_doors.add((wx, wy))
            sprite_key = _export_door_strip(ddef, ts, doors_dir, exported_doors_cache)
            doors.append({
                "x": wx,
                "y": wy,
                "sprite": sprite_key,
                "size": ddef["size"],
                "sound": ddef["sound"],
            })
        parsed_scripts = parse_map_scripts(REPO / "data/maps" / folder / "scripts.inc")
        signs, hidden_items = _extract_bg_events(map_id, mj, parsed_scripts, items_db)
        npcs, trainer_levels = _extract_npcs(
            map_id, folder, mj, scope, allowed_maps, parsed_scripts,
            global_item_balls, gfx_registry, trainers_db, items_db, used_npcs_gfx,
        )
        _apply_story_events(map_id, npcs, story_by_map, gfx_registry, used_npcs_gfx)
        _apply_story_npc_links(map_id, npcs, links_by_map)
        _apply_warp_gates(map_id, warps, npcs, warp_gates_by_map)
        _assign_npc_patrols(
            map_id, w, h, walkable, tall_grass, elevations,
            warps, signs, hidden_items, fly_spot, npcs,
        )
        anim_frame_sec = SECONDARY_ANIM_FRAME_SEC.get(
            secondary_rel,
            PRIMARY_ANIM_FRAME_SEC.get(primary_rel, 0.26),
        )

        mapsec_id = mj.get("region_map_section", "")
        base_sec_name = mapsec_names.get(mapsec_id, folder)
        rm_xy = mapsec_coords.get(mapsec_id)
        if rm_xy is None and mapsec_id.startswith("MAPSEC_UNDERWATER_"):
            rm_xy = mapsec_coords.get(mapsec_id.replace("MAPSEC_UNDERWATER_", "MAPSEC_ROUTE_"))
        display_name = spec.get("nameOverride") or format_interior_name(base_sec_name, folder)
        enc = wild_enc.get(map_id)
        has_wild = bool(enc and (len(enc.get("landMons", [])) > 0 or len(enc.get("waterMons", [])) > 0))
        battle_env = infer_battle_env(map_type, mj.get("battle_scene", ""), behaviors, is_building)
        music_id = mj.get("music", "MUS_LITTLEROOT")
        tier = int(spec["tier"]) if "tier" in spec else infer_tier(enc, trainer_levels, folder)

        server_entry: dict[str, Any] = {
            "mapId": map_id,
            "name": display_name,
            "music": music_id,
            "mapType": map_type,
            "width": w,
            "height": h,
            "tier": tier,
            "hasWild": has_wild,
            "hasWater": has_water,
            "isInterior": is_interior,
            "battleEnv": battle_env,
            "encounterRate": int(enc["encounterRate"]) if enc and enc.get("landMons") else 0,
            "minLevel": int(enc["minLevel"]) if enc else 2,
            "maxLevel": int(enc["maxLevel"]) if enc else 5,
            "requiredBadges": int(required_badges_cfg.get(map_id, 0)),
            "walkable": walkable,
            "tallGrass": tall_grass,
            "behaviors": behaviors,
            "elevations": elevations,
            "connections": connections,
            "warps": warps,
            "npcs": npcs,
            "signs": signs,
            "hiddenItems": hidden_items,
        }
        if map_id in triggers_by_map:
            server_entry["triggers"] = triggers_by_map[map_id]
        behaviors_b64 = base64.b64encode(bytes(b & 0xFF for b in behaviors)).decode("ascii")
        client_entry: dict[str, Any] = {
            "mapId": map_id,
            "name": display_name,
            "music": music_id,
            "mapType": map_type,
            "weather": weather,
            "animFrameSec": anim_frame_sec,
            "behaviorsB64": behaviors_b64,
            "doorLights": door_lights,
            "doors": doors,
            "width": w,
            "height": h,
            "hasWild": has_wild,
            "hasWater": has_water,
            "isInterior": is_interior,
            "battleEnv": battle_env,
            "connections": connections,
            "warps": [{"x": wp["x"], "y": wp["y"], "destMap": wp["destMap"]} for wp in warps],
            "npcs": [
                {
                    "id": n["id"],
                    "sprite": n["sprite"],
                    "name": n["name"],
                    "x": n["x"],
                    "y": n["y"],
                    "facing": n["facing"],
                    "movementType": n.get("movementType", ""),
                    "action": n["action"],
                    **({"flagKey": n["flagKey"]} if "flagKey" in n else {}),
                    **({"patrolPath": n["patrolPath"], "patrolStepMs": n["patrolStepMs"], "patrolPauseMs": n["patrolPauseMs"], "patrolPhaseMs": n["patrolPhaseMs"]} if "patrolPath" in n else {}),
                }
                for n in npcs
            ],
        }
        if rm_xy is not None:
            client_entry["regionMapX"] = rm_xy[0]
            client_entry["regionMapY"] = rm_xy[1]
        if fly_spot is not None:
            server_entry["flySpot"] = fly_spot
            client_entry["flySpot"] = fly_spot

        dive_map = ""
        dive_spot: dict[str, int] | None = None
        emerge_map = ""
        emerge_spot: dict[str, int] | None = None
        for c in connections:
            cdir = c.get("direction", "")
            if cdir == "dive" and c.get("map") in allowed_maps:
                dive_map = c["map"]
            elif cdir == "emerge" and c.get("map") in allowed_maps:
                emerge_map = c["map"]
        dw = parsed_scripts.get("diveWarp")
        if dw and dw.get("map") in allowed_maps:
            if map_type == "MAP_TYPE_UNDERWATER" or map_id.startswith("MAP_UNDERWATER_"):
                if not emerge_map:
                    emerge_map = dw["map"]
                    emerge_spot = {"x": int(dw["x"]), "y": int(dw["y"])}
            else:
                if not dive_map:
                    dive_map = dw["map"]
                    dive_spot = {"x": int(dw["x"]), "y": int(dw["y"])}
        if dive_map:
            server_entry["diveMap"] = dive_map
            if dive_spot is not None:
                server_entry["diveSpot"] = dive_spot
        if emerge_map:
            server_entry["emergeMap"] = emerge_map
            if emerge_spot is not None:
                server_entry["emergeSpot"] = emerge_spot

        server_maps[map_id] = server_entry
        client_maps[map_id] = client_entry

    return server_maps, client_maps, used_npcs_gfx
