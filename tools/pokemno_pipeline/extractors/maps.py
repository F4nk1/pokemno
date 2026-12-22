"""Hoenn map compiler: tile layers, collision grids, warps, events, NPCs, and ferries."""
from __future__ import annotations

import json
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
    MB_LONG_GRASS,
    MB_LONG_GRASS_SOUTH_EDGE,
    MB_SHALLOW_WATER,
    MB_TALL_GRASS,
    PACK,
    REPO,
    SCOPE_PATH,
    STORY_HIDDEN_FLAGS,
    WATER_SURF_BEHAVIORS,
)


def _export_animated_frames(
    map_dir: Path,
    ground: Image.Image,
    base_bg: tuple[int, int, int, int],
    w: int,
    h: int,
    raw: bytes,
    ts: dict[str, Any],
    anim_flower_frames: list[list[list[int]]],
    anim_water_frames: list[list[list[int]]],
) -> None:
    anim_positions: list[tuple[int, int, int]] = []
    for y in range(h):
        for x in range(w):
            mt_id = struct.unpack_from("<H", raw, (y * w + x) * 2)[0] & 0x03FF
            if mt_id < len(ts["metatiles"]):
                for tv in ts["metatiles"][mt_id]:
                    tid = tv & 0x03FF
                    if (432 <= tid <= 461) or (508 <= tid <= 511):
                        anim_positions.append((x, y, mt_id))
                        break
    if not anim_positions:
        return
    orig_tiles = list(ts["tiles"])
    orig_cache = ts["mt_cache"]
    for fi in range(1, 4):
        patched = list(orig_tiles)
        for i, b in enumerate(anim_flower_frames[fi][:4]):
            patched[508 + i] = b
        for i, b in enumerate(anim_water_frames[fi][:30]):
            patched[432 + i] = b
        ts["tiles"] = patched
        ts["mt_cache"] = {}
        ag = ground.copy()
        dummy_o = Image.new("RGBA", (w * 16, h * 16), (0, 0, 0, 0))
        for ax, ay, amt in anim_positions:
            ag.paste(base_bg, (ax * 16, ay * 16, ax * 16 + 16, ay * 16 + 16))
            render_metatile(ag, dummy_o, ax * 16, ay * 16, amt, ts)
        ag.save(map_dir / f"ground_f{fi}.png")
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

        if script == "LittlerootTown_ProfessorBirchsLab_EventScript_Birch":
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


def export_world() -> tuple[dict[str, Any], dict[str, Any], dict[str, dict[str, Any]]]:
    scope = json.loads(SCOPE_PATH.read_text(encoding="utf-8"))
    layouts_json = json.loads((REPO / "data/layouts/layouts.json").read_text(encoding="utf-8"))
    layout_by_id = {l["id"]: l for l in layouts_json.get("layouts", [])}
    ts_sym_to_dir = build_tileset_symbol_to_dir()
    mapsec_names = build_region_map_names()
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

    flower_dir = REPO / "data/tilesets/primary/general/anim/flower"
    water_dir = REPO / "data/tilesets/primary/general/anim/water"
    has_anim_assets = flower_dir.exists() and water_dir.exists()
    anim_flower_frames = [load_indexed_tiles(flower_dir / f"{s}.png") for s in (0, 1, 0, 2)] if has_anim_assets else []
    anim_water_frames = [load_indexed_tiles(water_dir / f"{(fi * 2) % 8}.png") for fi in range(4)] if has_anim_assets else []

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
        is_interior = map_type in ("MAP_TYPE_INDOOR", "MAP_TYPE_SECRET_BASE")
        p0 = ts["palettes"][0][0] if ts["palettes"] else (12, 16, 22)
        base_bg = (p0[0], p0[1], p0[2], 255) if not is_interior else (12, 16, 22, 255)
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

        if primary_rel == "primary/general" and has_anim_assets:
            _export_animated_frames(map_dir, ground, base_bg, w, h, raw, ts, anim_flower_frames, anim_water_frames)

        connections = [c for c in (mj.get("connections") or []) if c.get("map") in allowed_maps]
        warps, fly_spot = _extract_warps_and_fly_spot(map_id, mj, w, h, is_interior, behaviors, allowed_maps, mj_by_map_id)
        parsed_scripts = parse_map_scripts(REPO / "data/maps" / folder / "scripts.inc")
        signs, hidden_items = _extract_bg_events(map_id, mj, parsed_scripts, items_db)
        npcs, trainer_levels = _extract_npcs(
            map_id, folder, mj, scope, allowed_maps, parsed_scripts,
            global_item_balls, gfx_registry, trainers_db, items_db, used_npcs_gfx,
        )

        base_sec_name = mapsec_names.get(mj.get("region_map_section", ""), folder)
        display_name = spec.get("nameOverride") or format_interior_name(base_sec_name, folder)
        enc = wild_enc.get(map_id)
        has_wild = bool(enc and (len(enc.get("landMons", [])) > 0 or len(enc.get("waterMons", [])) > 0))
        battle_env = infer_battle_env(map_type, mj.get("battle_scene", ""), behaviors, is_interior)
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
        client_entry: dict[str, Any] = {
            "mapId": map_id,
            "name": display_name,
            "music": music_id,
            "mapType": map_type,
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
                }
                for n in npcs
            ],
        }
        if fly_spot is not None:
            server_entry["flySpot"] = fly_spot
            client_entry["flySpot"] = fly_spot
        server_maps[map_id] = server_entry
        client_maps[map_id] = client_entry

    return server_maps, client_maps, used_npcs_gfx
