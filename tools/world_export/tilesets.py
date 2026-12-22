"""Tileset decoding, palette parsing, metatile rendering, and object graphics registry."""
from __future__ import annotations

import json
import re
import struct
from pathlib import Path
from typing import Any

from PIL import Image

from .constants import (
    NUM_METATILES_IN_PRIMARY,
    NUM_PALS_IN_PRIMARY,
    NUM_TILES_IN_PRIMARY,
    REPO,
)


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
