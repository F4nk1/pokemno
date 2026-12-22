#!/usr/bin/env python3
"""Data-driven Hoenn World & Asset Compiler.
Supports automatic BFS discovery of the entire Hoenn campaign from tools/world_scope.json
(all 8 Gyms, Victory Road, Elite Four, Champion, Hall of Fame, towns, routes, caves & interiors),
deriving 100% of map metadata, tilesets, elevations, collisions, behaviors, warps, connections,
shops (pokemart), ground items (Common_EventScript_FindItem + finditem), hidden items (bg_events),
HM obstacles (cut/rock_smash/strength), signs, trainers (trainerbattle_* + sightRange), NPC graphics
+ exact frame dimensions, fly spots, battle environments, item/type icons, and minimalist UI icons
directly from vendor/Pokeemerald-Base-Hispana.

Outputs atomically:
  - backend/data/maps_collision.json
  - client/assets/pack/maps/maps_meta.json
  - client/assets/pack/sprites/sprites_manifest.json
  - client/assets/pack/{maps,sprites,battle_bg,ui}/...
"""
from __future__ import annotations

import json
import math
import re
import shutil
import struct
import sys
from collections import deque
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
REPO = ROOT / "vendor/Pokeemerald-Base-Hispana"
PACK = ROOT / "client/assets/pack"
BACKEND_DATA = ROOT / "backend/data"
SCOPE_PATH = ROOT / "tools/world_scope.json"
MANIFEST_PATH = PACK / "sprites/sprites_manifest.json"

NUM_TILES_IN_PRIMARY = 512
NUM_METATILES_IN_PRIMARY = 512
NUM_PALS_IN_PRIMARY = 6

# Exact metatile behaviors from include/constants/metatile_behaviors.h
MB_TALL_GRASS = 2
MB_LONG_GRASS = 3
MB_LONG_GRASS_SOUTH_EDGE = 9
MB_POND_WATER = 16
MB_INTERIOR_DEEP_WATER = 17
MB_DEEP_WATER = 18
MB_WATERFALL = 19
MB_SOOTOPOLIS_DEEP_WATER = 20
MB_OCEAN_WATER = 21
MB_SHALLOW_WATER = 23  # Walkable on foot in Pokémon Emerald
MB_FAST_WATER = 44
MB_CYCLING_ROAD_WATER = 45
WATER_SURF_BEHAVIORS = {
    MB_POND_WATER,
    MB_INTERIOR_DEEP_WATER,
    MB_DEEP_WATER,
    MB_WATERFALL,
    MB_SOOTOPOLIS_DEEP_WATER,
    MB_OCEAN_WATER,
    MB_FAST_WATER,
    MB_CYCLING_ROAD_WATER,
}
ELEVATION_SURF = 1

HM_OBSTACLE_GFX = {
    "OBJ_EVENT_GFX_CUTTABLE_TREE": ("cut", "Árbol cortable"),
    "OBJ_EVENT_GFX_BREAKABLE_ROCK": ("rock_smash", "Roca rompible"),
    "OBJ_EVENT_GFX_PUSHABLE_BOULDER": ("strength", "Roca pesada"),
}

STORY_HIDDEN_FLAGS = {
    "FLAG_HIDE_LITTLEROOT_TOWN_MOM_OUTSIDE",
    "FLAG_HIDE_LITTLEROOT_TOWN_BRENDANS_HOUSE_TRUCK",
    "FLAG_HIDE_LITTLEROOT_TOWN_MAYS_HOUSE_TRUCK",
    "FLAG_HIDE_LITTLEROOT_TOWN_RIVAL",
    "FLAG_HIDE_LITTLEROOT_TOWN_BIRCH",
    "FLAG_HIDE_ROUTE_101_BIRCH_ZIGZAGOON_BATTLE",
    "FLAG_HIDE_ROUTE_101_BIRCH_STARTERS_BAG",
    "FLAG_HIDE_ROUTE_101_ZIGZAGOON",
    "FLAG_HIDE_ROUTE_101_BIRCH",
    "FLAG_HIDE_ROUTE_101_BOY",
    "FLAG_HIDE_LITTLEROOT_TOWN_BIRCHS_LAB_RIVAL",
    "FLAG_HIDE_OLDALE_TOWN_RIVAL",
    "FLAG_HIDE_LITTLEROOT_TOWN_BIRCHS_LAB_POKEBALL_CYNDAQUIL",
    "FLAG_HIDE_LITTLEROOT_TOWN_BIRCHS_LAB_POKEBALL_TOTODILE",
    "FLAG_HIDE_LITTLEROOT_TOWN_BIRCHS_LAB_POKEBALL_CHIKORITA",
    "FLAG_HIDE_LITTLEROOT_TOWN_BRENDANS_HOUSE_VIGOROTH_1",
    "FLAG_HIDE_LITTLEROOT_TOWN_BRENDANS_HOUSE_VIGOROTH_2",
    "FLAG_HIDE_LITTLEROOT_TOWN_MAYS_HOUSE_VIGOROTH_1",
    "FLAG_HIDE_LITTLEROOT_TOWN_MAYS_HOUSE_VIGOROTH_2",
    "FLAG_HIDE_LITTLEROOT_TOWN_PLAYERS_HOUSE_VIGOROTH_1",
    "FLAG_HIDE_LITTLEROOT_TOWN_PLAYERS_HOUSE_VIGOROTH_2",
}


def parse_jasc_pal(path: Path) -> list[tuple[int, int, int]]:
    lines = [l.strip() for l in path.read_text(encoding="utf-8", errors="ignore").splitlines() if l.strip()]
    count = int(lines[2]) if len(lines) > 2 and lines[2].isdigit() else 16
    colors: list[tuple[int, int, int]] = []
    for line in lines[3 : 3 + count]:
        parts = line.split()
        if len(parts) >= 3:
            colors.append((int(parts[0]), int(parts[1]), int(parts[2])))
    while len(colors) < 16:
        colors.append((0, 0, 0))
    return colors


def load_indexed_tiles(png_path: Path) -> list[list[int]]:
    im = Image.open(png_path)
    if im.mode != "P":
        im = im.convert("P")
    w, h = im.size
    pixels = im.load()
    tiles: list[list[int]] = []
    for ty in range(0, h, 8):
        for tx in range(0, w, 8):
            block = [int(pixels[tx + x, ty + y]) % 16 for y in range(8) for x in range(8)]
            tiles.append(block)
    return tiles


def build_tileset_symbol_to_dir() -> dict[str, str]:
    headers = (REPO / "src/data/tilesets/headers.h").read_text(encoding="utf-8", errors="ignore")
    graphics = (REPO / "src/data/tilesets/graphics.h").read_text(encoding="utf-8", errors="ignore")
    metatiles = (REPO / "src/data/tilesets/metatiles.h").read_text(encoding="utf-8", errors="ignore")

    pic_to_dir: dict[str, str] = {}
    for m in re.finditer(r"const\s+u(?:16|32)\s+(gTilesetTiles_[A-Za-z0-9_]+)\[\]\s*=\s*INCBIN_U\d+\(\"data/tilesets/([^\"]+)/tiles\.", graphics):
        pic_to_dir[m.group(1)] = m.group(2)
    meta_to_dir: dict[str, str] = {}
    for m in re.finditer(r"const\s+u16\s+(gMetatiles_[A-Za-z0-9_]+)\[\]\s*=\s*INCBIN_U16\(\"data/tilesets/([^\"]+)/metatiles\.bin", metatiles):
        meta_to_dir[m.group(1)] = m.group(2)

    sym_to_dir: dict[str, str] = {}
    for m in re.finditer(r"const\s+struct\s+Tileset\s+(gTileset_[A-Za-z0-9_]+)\s*=\s*\{([\s\S]*?)\};", headers):
        ts_sym, body = m.group(1), m.group(2)
        tm = re.search(r"\.tiles\s*=\s*(gTilesetTiles_[A-Za-z0-9_]+)", body)
        mm = re.search(r"\.metatiles\s*=\s*(gMetatiles_[A-Za-z0-9_]+)", body)
        if tm and tm.group(1) in pic_to_dir:
            sym_to_dir[ts_sym] = pic_to_dir[tm.group(1)]
        elif mm and mm.group(1) in meta_to_dir:
            sym_to_dir[ts_sym] = meta_to_dir[mm.group(1)]
    return sym_to_dir


def build_region_map_names() -> dict[str, str]:
    path = REPO / "src/data/region_map/region_map_sections.json"
    data = json.loads(path.read_text(encoding="utf-8"))
    return {entry["id"]: entry["name"] for entry in data.get("map_sections", []) if entry.get("id") and entry.get("name")}


def build_object_event_gfx_registry() -> dict[str, dict[str, Any]]:
    ptrs_t = (REPO / "src/data/object_events/object_event_graphics_info_pointers.h").read_text(encoding="utf-8", errors="ignore")
    info_t = (REPO / "src/data/object_events/object_event_graphics_info.h").read_text(encoding="utf-8", errors="ignore")
    pics_t = (REPO / "src/data/object_events/object_event_pic_tables.h").read_text(encoding="utf-8", errors="ignore")
    gfx_t = (REPO / "src/data/object_events/object_event_graphics.h").read_text(encoding="utf-8", errors="ignore")

    pic_sym_to_png: dict[str, str] = {}
    for m in re.finditer(r"const\s+u32\s+(gObjectEventPic_[A-Za-z0-9_]+)\[\]\s*=\s*INCBIN_U32\(\"graphics/object_events/pics/([^\"]+?)\.4bpp", gfx_t):
        pic_sym_to_png[m.group(1)] = m.group(2) + ".png"

    table_to_pic: dict[str, str] = {}
    for m in re.finditer(r"static\s+const\s+struct\s+SpriteFrameImage\s+(sPicTable_[A-Za-z0-9_]+)\[\]\s*=\s*\{([\s\S]*?)\};", pics_t):
        tbl_sym, body = m.group(1), m.group(2)
        pm = re.search(r"(gObjectEventPic_[A-Za-z0-9_]+)", body)
        if pm:
            table_to_pic[tbl_sym] = pm.group(1)

    info_map: dict[str, dict[str, Any]] = {}
    for m in re.finditer(r"const\s+struct\s+ObjectEventGraphicsInfo\s+(gObjectEventGraphicsInfo_[A-Za-z0-9_]+)\s*=\s*\{([\s\S]*?)\};", info_t):
        sym, body = m.group(1), m.group(2)
        wm = re.search(r"\.width\s*=\s*(\d+)", body)
        hm = re.search(r"\.height\s*=\s*(\d+)", body)
        im = re.search(r"\.images\s*=\s*(sPicTable_[A-Za-z0-9_]+)", body)
        if im and im.group(1) in table_to_pic:
            pic_sym = table_to_pic[im.group(1)]
            rel_png = pic_sym_to_png.get(pic_sym)
            if rel_png:
                info_map[sym] = {
                    "relPng": rel_png,
                    "frameWidth": int(wm.group(1)) if wm else 16,
                    "frameHeight": int(hm.group(1)) if hm else 32,
                }

    registry: dict[str, dict[str, Any]] = {}
    for m in re.finditer(r"\[(OBJ_EVENT_GFX_[A-Z0-9_]+)\]\s*=\s*&(gObjectEventGraphicsInfo_[A-Za-z0-9_]+)", ptrs_t):
        gfx_const, info_sym = m.group(1), m.group(2)
        if info_sym in info_map:
            entry = dict(info_map[info_sym])
            rel = Path(entry["relPng"])
            stem = rel.stem if rel.stem not in ("walking", "running") else f"{rel.parent.name}_{rel.stem}"
            entry["sprite"] = stem
            registry[gfx_const] = entry

    if "OBJ_EVENT_GFX_ITEM_BALL" not in registry:
        for cand in ("misc/item_ball.png", "misc/ball_poke.png"):
            if (REPO / "graphics/object_events/pics" / cand).exists():
                registry["OBJ_EVENT_GFX_ITEM_BALL"] = {
                    "relPng": cand, "sprite": "item_ball", "frameWidth": 16, "frameHeight": 16,
                }
                break
    return registry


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
        "healers": set(),
        "dialogs": {},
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


def load_tileset_pair(primary_rel: str, secondary_rel: str) -> dict[str, Any]:
    p_dir = REPO / "data/tilesets" / primary_rel
    s_dir = REPO / "data/tilesets" / secondary_rel

    p_tiles = load_indexed_tiles(p_dir / "tiles.png")
    s_tiles = load_indexed_tiles(s_dir / "tiles.png")
    while len(p_tiles) < NUM_TILES_IN_PRIMARY:
        p_tiles.append([0] * 64)
    tiles = p_tiles[:NUM_TILES_IN_PRIMARY] + s_tiles

    pals: list[list[tuple[int, int, int]]] = []
    for i in range(16):
        fp = (p_dir if i < NUM_PALS_IN_PRIMARY else s_dir) / "palettes" / f"{i:02d}.pal"
        if not fp.exists():
            fp = p_dir / "palettes" / f"{i:02d}.pal"
        pals.append(parse_jasc_pal(fp) if fp.exists() else [(0, 0, 0)] * 16)

    def split_metatiles(raw: bytes) -> list[tuple[int, ...]]:
        return [struct.unpack_from("<8H", raw, i * 16) for i in range(len(raw) // 16)]

    def split_attrs(raw: bytes) -> list[int]:
        return [struct.unpack_from("<H", raw, i * 2)[0] for i in range(len(raw) // 2)]

    pm = split_metatiles((p_dir / "metatiles.bin").read_bytes())
    pa = split_attrs((p_dir / "metatile_attributes.bin").read_bytes())
    while len(pm) < NUM_METATILES_IN_PRIMARY:
        pm.append((0,) * 8)
    while len(pa) < NUM_METATILES_IN_PRIMARY:
        pa.append(0)
    metatiles = pm[:NUM_METATILES_IN_PRIMARY] + split_metatiles((s_dir / "metatiles.bin").read_bytes())
    attrs = pa[:NUM_METATILES_IN_PRIMARY] + split_attrs((s_dir / "metatile_attributes.bin").read_bytes())
    return {"tiles": tiles, "palettes": pals, "metatiles": metatiles, "attrs": attrs, "mt_cache": {}}


def draw_8x8_tile(
    canvas: Image.Image,
    dx: int,
    dy: int,
    tile_pixels: list[int],
    palette: list[tuple[int, int, int]],
    hflip: bool,
    vflip: bool,
    opaque_zero: bool,
) -> None:
    out = canvas.load()
    for y in range(8):
        sy = 7 - y if vflip else y
        for x in range(8):
            sx = 7 - x if hflip else x
            idx = tile_pixels[sy * 8 + sx]
            if idx == 0 and not opaque_zero:
                continue
            r, g, b = palette[idx]
            out[dx + x, dy + y] = (r, g, b, 255)


def get_cached_metatile(mt_id: int, ts: dict[str, Any]) -> tuple[Image.Image, Image.Image | None, int]:
    """Pre-renders and caches 16x16 ground & overhead patches per (tileset_pair, mt_id)."""
    cache = ts["mt_cache"]
    cached = cache.get(mt_id)
    if cached is not None:
        return cached
    metatiles = ts["metatiles"]
    attrs = ts["attrs"]
    tiles = ts["tiles"]
    pals = ts["palettes"]
    g = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    if mt_id >= len(metatiles):
        res = (g, None, 0)
        cache[mt_id] = res
        return res
    entries = metatiles[mt_id]
    attr = attrs[mt_id] if mt_id < len(attrs) else 0
    behavior = attr & 0x00FF
    layer_type = (attr >> 12) & 0x0F

    def blit_4(target: Image.Image, start: int) -> bool:
        drew = False
        for sub in range(4):
            val = entries[start + sub]
            tile_id = val & 0x03FF
            hflip = bool((val >> 10) & 1)
            vflip = bool((val >> 11) & 1)
            pal_id = (val >> 12) & 0x0F
            if tile_id >= len(tiles) or pal_id >= len(pals):
                continue
            tx = (sub % 2) * 8
            ty = (sub // 2) * 8
            draw_8x8_tile(target, tx, ty, tiles[tile_id], pals[pal_id], hflip, vflip, opaque_zero=False)
            drew = True
        return drew

    blit_4(g, 0)
    o: Image.Image | None = None
    if layer_type == 1:
        blit_4(g, 4)
    else:
        cand_o = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
        if blit_4(cand_o, 4):
            o = cand_o
    res = (g, o, behavior)
    cache[mt_id] = res
    return res


def render_metatile(
    ground_img: Image.Image,
    overhead_img: Image.Image,
    ox: int,
    oy: int,
    mt_id: int,
    ts: dict[str, Any],
) -> tuple[int, int]:
    g_tile, o_tile, behavior = get_cached_metatile(mt_id, ts)
    ground_img.alpha_composite(g_tile, (ox, oy))
    if o_tile is not None:
        overhead_img.alpha_composite(o_tile, (ox, oy))
    return behavior, 0


def indexed_to_transparent_rgba(src: Path, dst: Path) -> tuple[int, int]:
    im = Image.open(src)
    if im.mode == "P":
        rgba = im.convert("RGBA")
        idx_px = im.load()
        out_px = rgba.load()
        for y in range(im.height):
            for x in range(im.width):
                if idx_px[x, y] == 0:
                    out_px[x, y] = (0, 0, 0, 0)
    else:
        rgba = im.convert("RGBA")
    dst.parent.mkdir(parents=True, exist_ok=True)
    rgba.save(dst)
    return rgba.size


def _infer_battle_env(map_type: str, battle_scene: str, behaviors: list[int], is_interior: bool) -> str:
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


def _infer_tier(enc: dict[str, Any] | None, trainer_levels: list[int], folder: str) -> int:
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


def _format_interior_name(base_name: str, folder: str) -> str:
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


def discover_scope_maps(scope: dict[str, Any], layout_by_id: dict[str, Any], ts_sym_to_dir: dict[str, str]) -> list[dict[str, Any]]:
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
        spec = item["spec"]
        mj = item["mj"]
        folder = item["folder"]
        map_id = item["mapId"]
        layout = layout_by_id[mj["layout"]]
        w = int(layout["width"])
        h = int(layout["height"])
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
                is_walk = 1 if (collision == 0 and not is_surf_water) else 0
                is_grass = 1 if behavior in (MB_TALL_GRASS, MB_LONG_GRASS, MB_LONG_GRASS_SOUTH_EDGE) else 0
                walkable.append(is_walk)
                tall_grass.append(is_grass)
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

        # Animated water/flower frames for primary/general maps (only patch animated tiles for speed)
        if primary_rel == "primary/general" and has_anim_assets:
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
            if anim_positions:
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
                        # Clear tile box to backdrop before compositing animated frame
                        ag.paste(base_bg, (ax * 16, ay * 16, ax * 16 + 16, ay * 16 + 16))
                        render_metatile(ag, dummy_o, ax * 16, ay * 16, amt, ts)
                    ag.save(map_dir / f"ground_f{fi}.png")
                ts["tiles"] = orig_tiles
                ts["mt_cache"] = orig_cache

        connections = [c for c in (mj.get("connections") or []) if c.get("map") in allowed_maps]

        warps = []
        fly_spot: dict[str, int] | None = None
        if map_id == "MAP_LITTLEROOT_TOWN":
            fly_spot = {"x": 10, "y": 9}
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
                fy = min(h - 1, wy + 1)
                fly_spot = {"x": wx, "y": fy}

        parsed_scripts = parse_map_scripts(REPO / "data/maps" / folder / "scripts.inc")

        # Signs & Hidden Items from bg_events
        signs = []
        hidden_items = []
        for idx_bg, bge in enumerate(mj.get("bg_events") or []):
            btype = bge.get("type", "")
            if btype == "sign":
                sc = bge.get("script", "")
                txt = parsed_scripts["dialogs"].get(sc, "")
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

        # Object Events: NPCs, Trainers, Healers, Shops, Ground Item Balls, HM Obstacles
        npcs = []
        trainer_levels: list[int] = []
        for idx_o, obj in enumerate(mj.get("object_events") or []):
            gfx = obj.get("graphics_id", "")
            flag = obj.get("flag", "0")
            if flag in STORY_HIDDEN_FLAGS:
                continue
            if gfx.startswith("OBJ_EVENT_GFX_VAR_") or gfx not in gfx_registry:
                continue
            gfx_info = gfx_registry[gfx]
            used_npcs_gfx[gfx] = gfx_info

            script = obj.get("script", "")
            mov = obj.get("movement_type", "MOVEMENT_TYPE_FACE_DOWN")
            facing = "down"
            if "UP" in mov:
                facing = "up"
            elif "LEFT" in mov:
                facing = "left"
            elif "RIGHT" in mov:
                facing = "right"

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

        # Declarative ferry links from world_scope.json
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

        base_sec_name = mapsec_names.get(mj.get("region_map_section", ""), folder)
        display_name = spec.get("nameOverride") or _format_interior_name(base_sec_name, folder)
        enc = wild_enc.get(map_id)
        has_wild = bool(enc and (len(enc.get("landMons", [])) > 0 or len(enc.get("waterMons", [])) > 0))
        battle_env = _infer_battle_env(map_type, mj.get("battle_scene", ""), behaviors, is_interior)
        music_id = mj.get("music", "MUS_LITTLEROOT")
        tier = int(spec["tier"]) if "tier" in spec else _infer_tier(enc, trainer_levels, folder)
        req_badges = int(required_badges_cfg.get(map_id, 0))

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
            "requiredBadges": req_badges,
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
        if fly_spot is not None:
            server_entry["flySpot"] = fly_spot
        server_maps[map_id] = server_entry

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
            client_entry["flySpot"] = fly_spot
        client_maps[map_id] = client_entry

    return server_maps, client_maps, used_npcs_gfx


AVATAR_ANIM_SPECS: dict[str, tuple[int, int]] = {
    "walking": (16, 32),
    "running": (16, 32),
    "surfing": (32, 32),
    "mach_bike": (32, 32),
    "acro_bike": (32, 32),
    "fishing": (32, 32),
    "field_move": (32, 32),
    "underwater": (32, 32),
}


def export_field_effects() -> dict[str, dict[str, int]]:
    fx_dir = PACK / "sprites/fx"
    fx_dir.mkdir(parents=True, exist_ok=True)
    specs = [
        ("surf_blob", "graphics/field_effects/pics/surf_blob.png", 32, 32),
        ("exclamation", "graphics/field_effects/pics/emotion_exclamation.png", 16, 16),
        ("short_grass", "graphics/field_effects/pics/short_grass.png", 16, 16),
        ("sand_footprints", "graphics/field_effects/pics/sand_footprints.png", 16, 16),
        ("bike_tire_tracks", "graphics/field_effects/pics/bike_tire_tracks.png", 16, 16),
        ("ripple", "graphics/field_effects/pics/ripple.png", 16, 16),
        ("ground_impact_dust", "graphics/field_effects/pics/ground_impact_dust.png", 16, 8),
        ("cut_grass", "graphics/field_effects/pics/cut_grass.png", 8, 8),
        ("pokeball_glow", "graphics/field_effects/pics/pokeball_glow.png", 8, 8),
        ("bird", "graphics/field_effects/pics/bird.png", 32, 32),
        ("shadow_medium", "graphics/field_effects/pics/shadow_medium.png", 16, 8),
        ("jump_small_splash", "graphics/field_effects/pics/jump_small_splash.png", 16, 8),
        ("mr_brineys_boat", "graphics/object_events/pics/misc/mr_brineys_boat.png", 32, 32),
        ("ss_tidal", "graphics/object_events/pics/misc/ss_tidal.png", 96, 40),
    ]
    manifest: dict[str, dict[str, int]] = {}
    for key, rel, fw, fh in specs:
        src = REPO / rel
        if not src.exists():
            continue
        w, h = indexed_to_transparent_rgba(src, fx_dir / f"{key}.png")
        manifest[key] = {
            "frameWidth": min(fw, w),
            "frameHeight": min(fh, h),
            "frameCount": max(1, w // max(1, min(fw, w))),
        }
    (fx_dir / "fx_manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    return manifest


def export_avatars_and_npcs(used_npcs_gfx: dict[str, dict[str, Any]]) -> dict[str, dict[str, int]]:
    av_dir = PACK / "sprites/avatars"
    av_dir.mkdir(parents=True, exist_ok=True)
    meta: dict[str, Any] = {}
    for name in ("brendan", "may"):
        anim_metrics: dict[str, dict[str, int]] = {}
        for anim, (fw, fh) in AVATAR_ANIM_SPECS.items():
            src = REPO / f"graphics/object_events/pics/people/{name}/{anim}.png"
            if src.exists():
                w, h = indexed_to_transparent_rgba(src, av_dir / f"{name}_{anim}.png")
                anim_metrics[anim] = {
                    "frameWidth": min(fw, w),
                    "frameHeight": min(fh, h),
                    "frameCount": max(1, w // max(1, min(fw, w))),
                }
        pal_src = Image.open(REPO / f"graphics/object_events/pics/people/{name}/walking.png")
        pal = pal_src.getpalette()[:48]
        hex_pal = [f"#{pal[i*3]:02X}{pal[i*3+1]:02X}{pal[i*3+2]:02X}" for i in range(16)]
        if name == "brendan":
            slots = {"skin": [1, 2, 3], "hair": [9, 14], "outfit": [12, 13], "accent": [10, 11], "pants": [5, 6, 7]}
        else:
            slots = {"skin": [1, 2, 3], "hair": [7, 8], "outfit": [12, 13], "accent": [10, 11], "pants": [5, 6]}
        meta[name] = {
            "palette": hex_pal,
            "slots": slots,
            "frameWidth": 16,
            "frameHeight": 32,
            "anims": anim_metrics,
        }
    (av_dir / "avatar_palettes.json").write_text(json.dumps(meta, indent=2) + "\n", encoding="utf-8")

    npc_dir = PACK / "sprites/npcs"
    npc_dir.mkdir(parents=True, exist_ok=True)
    npcs_manifest: dict[str, dict[str, int]] = {}
    for gfx_info in used_npcs_gfx.values():
        src = REPO / "graphics/object_events/pics" / gfx_info["relPng"]
        if not src.exists():
            continue
        stem = gfx_info["sprite"]
        w, h = indexed_to_transparent_rgba(src, npc_dir / f"{stem}.png")
        fw = min(gfx_info["frameWidth"], w)
        fh = min(gfx_info["frameHeight"], h)
        npcs_manifest[stem] = {
            "frameWidth": fw,
            "frameHeight": fh,
            "frameCount": max(1, w // max(1, fw)),
        }
    return npcs_manifest


def export_battle_environments() -> None:
    out_dir = PACK / "battle_bg"
    out_dir.mkdir(parents=True, exist_ok=True)
    for env_name in ("tall_grass", "long_grass", "building", "pond_water", "cave", "sand", "rock"):
        ed = REPO / "graphics/battle_environment" / env_name
        if not (ed / "tiles.png").exists() or not (ed / "map.bin").exists():
            continue
        tiles = load_indexed_tiles(ed / "tiles.png")
        pal_path = ed / "palette.pal"
        raw_pal = parse_jasc_pal(pal_path) if pal_path.exists() else []
        lines = [l.strip() for l in pal_path.read_text(encoding="utf-8", errors="ignore").splitlines() if l.strip()]
        total_colors = int(lines[2]) if len(lines) > 2 and lines[2].isdigit() else 16
        all_colors = []
        for l in lines[3 : 3 + total_colors]:
            parts = l.split()
            if len(parts) >= 3:
                all_colors.append((int(parts[0]), int(parts[1]), int(parts[2])))
        pals = [all_colors[i : i + 16] for i in range(0, len(all_colors), 16)]
        while len(pals) < 5:
            pals.append(pals[0] if pals else raw_pal)

        map_raw = (ed / "map.bin").read_bytes()
        w_tiles, h_tiles = 32, 14
        img = Image.new("RGBA", (w_tiles * 8, h_tiles * 8), pals[0][0] + (255,) if pals[0] else (20, 30, 40, 255))
        for ty in range(h_tiles):
            for tx in range(w_tiles):
                off = (ty * w_tiles + tx) * 2
                if off + 2 > len(map_raw):
                    continue
                val = struct.unpack_from("<H", map_raw, off)[0]
                tile_id = val & 0x03FF
                hflip = bool((val >> 10) & 1)
                vflip = bool((val >> 11) & 1)
                pal_id = (val >> 12) & 0x0F
                mapped_pal = pals[min(max(0, pal_id - 2), len(pals) - 1)] if len(pals) >= 3 and pal_id >= 2 else pals[0]
                if len(mapped_pal) < 16:
                    mapped_pal = mapped_pal + [(0, 0, 0)] * (16 - len(mapped_pal))
                if tile_id < len(tiles):
                    draw_8x8_tile(img, tx * 8, ty * 8, tiles[tile_id], mapped_pal, hflip, vflip, opaque_zero=True)
        img.save(out_dir / f"{env_name}.png")


def export_type_and_item_icons() -> None:
    t_out = PACK / "ui/types"
    t_out.mkdir(parents=True, exist_ok=True)
    for p in (REPO / "graphics/types").glob("*.png"):
        if p.stem.startswith("contest_") or p.stem.startswith("battle_icons") or p.stem in ("fight",):
            continue
        indexed_to_transparent_rgba(p, t_out / p.name)

    i_out = PACK / "ui/items"
    i_out.mkdir(parents=True, exist_ok=True)
    for p in (REPO / "graphics/items/icons").glob("*.png"):
        indexed_to_transparent_rgba(p, i_out / p.name)


def export_minimalist_ui_icons() -> None:
    out = PACK / "ui/icons"
    out.mkdir(parents=True, exist_ok=True)
    S = 192
    FG = (241, 245, 249, 255)
    LW = 13

    def make(name: str, draw_fn) -> None:
        img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
        d = ImageDraw.Draw(img)
        draw_fn(d)
        img.resize((48, 48), Image.Resampling.LANCZOS).save(out / f"{name}.png")

    def pokeball(d: ImageDraw.ImageDraw) -> None:
        d.ellipse((24, 24, 168, 168), outline=FG, width=LW)
        d.line((24, 96, 72, 96), fill=FG, width=LW)
        d.line((120, 96, 168, 96), fill=FG, width=LW)
        d.ellipse((70, 70, 122, 122), outline=FG, width=LW)
        d.ellipse((86, 86, 106, 106), fill=FG)

    def bag(d: ImageDraw.ImageDraw) -> None:
        d.rounded_rectangle((36, 62, 156, 164), radius=22, outline=FG, width=LW)
        d.arc((64, 26, 128, 96), start=180, end=360, fill=FG, width=LW)
        d.line((36, 104, 156, 104), fill=FG, width=LW)
        d.rounded_rectangle((84, 94, 108, 122), radius=5, fill=FG)

    def avatar(d: ImageDraw.ImageDraw) -> None:
        d.ellipse((64, 28, 128, 92), outline=FG, width=LW)
        d.arc((32, 106, 160, 212), start=190, end=350, fill=FG, width=LW)

    def party(d: ImageDraw.ImageDraw) -> None:
        for cx, cy in ((56, 66), (136, 66), (56, 130), (136, 130)):
            d.ellipse((cx - 26, cy - 26, cx + 26, cy + 26), outline=FG, width=10)
            d.line((cx - 24, cy, cx + 24, cy), fill=FG, width=9)
            d.ellipse((cx - 7, cy - 7, cx + 7, cy + 7), fill=FG)

    def map_icon(d: ImageDraw.ImageDraw) -> None:
        d.polygon([(26, 48), (74, 30), (118, 48), (166, 30), (166, 146), (118, 164), (74, 146), (26, 164)], outline=FG, width=LW)
        d.line((74, 30, 74, 146), fill=FG, width=9)
        d.line((118, 48, 118, 164), fill=FG, width=9)

    def heal(d: ImageDraw.ImageDraw) -> None:
        d.rounded_rectangle((28, 28, 164, 164), radius=34, outline=FG, width=LW)
        d.rectangle((84, 54, 108, 138), fill=FG)
        d.rectangle((54, 84, 138, 108), fill=FG)

    def logout(d: ImageDraw.ImageDraw) -> None:
        d.line((102, 32, 38, 32), fill=FG, width=LW)
        d.line((38, 32, 38, 160), fill=FG, width=LW)
        d.line((38, 160, 102, 160), fill=FG, width=LW)
        d.line((76, 96, 158, 96), fill=FG, width=LW)
        d.line((128, 66, 158, 96), fill=FG, width=LW)
        d.line((128, 126, 158, 96), fill=FG, width=LW)

    def sword(d: ImageDraw.ImageDraw) -> None:
        d.line((44, 148, 152, 40), fill=FG, width=16)
        d.line((124, 40, 152, 40), fill=FG, width=13)
        d.line((152, 40, 152, 68), fill=FG, width=13)
        d.line((54, 102, 92, 140), fill=FG, width=13)
        d.line((32, 160, 62, 130), fill=FG, width=13)

    def run_icon(d: ImageDraw.ImageDraw) -> None:
        d.line((42, 62, 118, 62), fill=FG, width=LW)
        d.line((32, 96, 148, 96), fill=FG, width=LW)
        d.line((54, 130, 118, 130), fill=FG, width=LW)
        d.line((126, 70, 156, 96), fill=FG, width=LW)
        d.line((126, 122, 156, 96), fill=FG, width=LW)

    def refresh(d: ImageDraw.ImageDraw) -> None:
        d.arc((32, 32, 160, 160), start=35, end=310, fill=FG, width=LW)
        d.polygon([(148, 30), (168, 72), (124, 68)], fill=FG)

    def close(d: ImageDraw.ImageDraw) -> None:
        d.line((44, 44, 148, 148), fill=FG, width=15)
        d.line((148, 44, 44, 148), fill=FG, width=15)

    def plus(d: ImageDraw.ImageDraw) -> None:
        d.line((96, 36, 96, 156), fill=FG, width=15)
        d.line((36, 96, 156, 96), fill=FG, width=15)

    def users(d: ImageDraw.ImageDraw) -> None:
        d.ellipse((46, 38, 98, 90), outline=FG, width=11)
        d.arc((18, 102, 126, 198), start=195, end=345, fill=FG, width=11)
        d.ellipse((106, 48, 146, 88), outline=FG, width=10)
        d.arc((98, 100, 174, 184), start=220, end=345, fill=FG, width=10)

    def lock(d: ImageDraw.ImageDraw) -> None:
        d.rounded_rectangle((42, 86, 150, 162), radius=16, outline=FG, width=LW)
        d.arc((62, 34, 130, 118), start=180, end=360, fill=FG, width=LW)
        d.ellipse((86, 114, 106, 134), fill=FG)

    def unlock(d: ImageDraw.ImageDraw) -> None:
        d.rounded_rectangle((42, 86, 150, 162), radius=16, outline=FG, width=LW)
        d.arc((62, 30, 130, 108), start=180, end=325, fill=FG, width=LW)
        d.ellipse((86, 114, 106, 134), fill=FG)

    def sparkle(d: ImageDraw.ImageDraw) -> None:
        pts = [(96, 22), (114, 78), (170, 96), (114, 114), (96, 170), (78, 114), (22, 96), (78, 78)]
        d.polygon(pts, fill=FG)

    def mega(d: ImageDraw.ImageDraw) -> None:
        d.ellipse((28, 28, 164, 164), outline=FG, width=11)
        d.arc((52, 46, 140, 146), start=210, end=30, fill=FG, width=10)
        d.arc((52, 46, 140, 146), start=30, end=210, fill=FG, width=10)
        d.ellipse((80, 80, 112, 112), fill=FG)

    def sound_on(d: ImageDraw.ImageDraw) -> None:
        d.polygon([(34, 72), (68, 72), (104, 42), (104, 150), (68, 120), (34, 120)], outline=FG, width=11)
        d.arc((108, 60, 144, 132), start=300, end=60, fill=FG, width=11)
        d.arc((122, 40, 168, 152), start=300, end=60, fill=FG, width=11)

    def sound_off(d: ImageDraw.ImageDraw) -> None:
        d.polygon([(34, 72), (68, 72), (104, 42), (104, 150), (68, 120), (34, 120)], outline=FG, width=11)
        d.line((124, 70, 164, 122), fill=FG, width=12)
        d.line((164, 70, 124, 122), fill=FG, width=12)

    def arrow(angle_deg: float):
        def fn(d: ImageDraw.ImageDraw) -> None:
            rad = math.radians(angle_deg)
            cx, cy = 96, 96
            def rot(x: float, y: float) -> tuple[float, float]:
                return (cx + x * math.cos(rad) - y * math.sin(rad), cy + x * math.sin(rad) + y * math.cos(rad))
            d.line((rot(-22, -46), rot(26, 0)), fill=FG, width=16)
            d.line((rot(26, 0), rot(-22, 46)), fill=FG, width=16)
        return fn

    def check(d: ImageDraw.ImageDraw) -> None:
        d.line((34, 98, 78, 144), fill=FG, width=15)
        d.line((78, 144, 158, 52), fill=FG, width=15)

    def settings(d: ImageDraw.ImageDraw) -> None:
        d.ellipse((68, 68, 124, 124), outline=FG, width=12)
        d.ellipse((46, 46, 146, 146), outline=FG, width=10)
        for i in range(8):
            a = math.radians(i * 45)
            d.line((96 + math.cos(a) * 50, 96 + math.sin(a) * 50, 96 + math.cos(a) * 74, 96 + math.sin(a) * 74), fill=FG, width=16)

    for nm, fn in [
        ("pokeball", pokeball), ("bag", bag), ("avatar", avatar), ("party", party),
        ("map", map_icon), ("heal", heal), ("logout", logout), ("sword", sword),
        ("run", run_icon), ("refresh", refresh), ("close", close), ("plus", plus),
        ("users", users), ("lock", lock), ("unlock", unlock), ("sparkle", sparkle),
        ("mega", mega), ("check", check), ("settings", settings),
        ("sound_on", sound_on), ("sound_off", sound_off),
        ("arrow_right", arrow(0)), ("arrow_down", arrow(90)),
        ("arrow_left", arrow(180)), ("arrow_up", arrow(270)),
    ]:
        make(nm, fn)


def export_fonts() -> None:
    dst = ROOT / "client/assets/fonts"
    dst.mkdir(parents=True, exist_ok=True)
    for fn in ("NotoSans-Regular.ttf", "NotoSans-Medium.ttf", "NotoSans-Bold.ttf"):
        src = Path("/usr/share/fonts/noto") / fn
        if src.exists():
            shutil.copy2(src, dst / fn)


def main() -> None:
    if not REPO.exists():
        raise SystemExit(f"Missing Base Hispana at {REPO}")
    if "--avatars-fx-only" in sys.argv:
        export_avatars_and_npcs({})
        fx = export_field_effects()
        print(f"Exported avatars + {len(fx)} field effects.")
        return
    print("Exporting data-driven Hoenn world (BFS campaign), physics, shops, items, hidden items, HM obstacles & NPCs...")
    server_maps, client_maps, used_npcs_gfx = export_world()

    BACKEND_DATA.mkdir(parents=True, exist_ok=True)
    (BACKEND_DATA / "maps_collision.json").write_text(
        json.dumps(server_maps, ensure_ascii=False, separators=(",", ":")) + "\n",
        encoding="utf-8",
    )
    (PACK / "maps").mkdir(parents=True, exist_ok=True)
    (PACK / "maps/maps_meta.json").write_text(
        json.dumps(client_maps, ensure_ascii=False, separators=(",", ":")) + "\n",
        encoding="utf-8",
    )
    scope = json.loads(SCOPE_PATH.read_text(encoding="utf-8"))
    (BACKEND_DATA / "world_slice.json").write_text(
        json.dumps({"spawn": scope["spawn"], "maps": {}}, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    ib_cnt = sum(1 for m in server_maps.values() for n in m["npcs"] if n["action"] == "item_ball")
    hid_cnt = sum(len(m.get("hiddenItems", [])) for m in server_maps.values())
    obs_cnt = sum(1 for m in server_maps.values() for n in m["npcs"] if n["action"] == "obstacle")
    fly_cnt = sum(1 for m in server_maps.values() if "flySpot" in m)
    print(f"  maps={len(server_maps)}, item_balls={ib_cnt}, hidden_items={hid_cnt}, hm_obstacles={obs_cnt}, fly_spots={fly_cnt}")

    npcs_manifest = export_avatars_and_npcs(used_npcs_gfx)
    manifest: dict[str, Any] = {}
    if MANIFEST_PATH.exists():
        try:
            manifest = json.loads(MANIFEST_PATH.read_text(encoding="utf-8"))
        except Exception:
            manifest = {}
    manifest["npcs"] = npcs_manifest
    MANIFEST_PATH.parent.mkdir(parents=True, exist_ok=True)
    MANIFEST_PATH.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"  npc sprites exported={len(npcs_manifest)} -> sprites_manifest.json")

    export_field_effects()
    # Mirror compact type chart & nature table to client pack for live effectiveness & stat modifiers
    for fn in ("types_es.json", "natures_es.json"):
        src_data = BACKEND_DATA / fn
        if src_data.exists():
            shutil.copy2(src_data, PACK / fn)
    export_battle_environments()
    export_type_and_item_icons()
    export_minimalist_ui_icons()
    export_fonts()
    print("Done.")


if __name__ == "__main__":
    main()
