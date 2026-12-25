"""Exporters for field FX, avatars, NPCs, battle backgrounds, type/item/UI icons, and fonts."""
from __future__ import annotations

import json
import math
import re
import shutil
import struct
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw

from ..extractors.items import parse_items
from ..parsers.tilesets import (
    draw_8x8_tile,
    indexed_to_transparent_rgba,
    load_indexed_tiles,
    parse_jasc_pal,
)
from ..paths import AVATAR_ANIM_SPECS, BACKEND_DATA, PACK, REPO, ROOT


def export_field_effects() -> dict[str, dict[str, int]]:
    fx_dir = PACK / "sprites/fx"
    fx_dir.mkdir(parents=True, exist_ok=True)
    specs = [
        ("surf_blob", "graphics/field_effects/pics/surf_blob.png", 32, 32),
        ("exclamation", "graphics/field_effects/pics/emotion_exclamation.png", 16, 16),
        ("emote_question", "graphics/field_effects/pics/emotion_question.png", 16, 16),
        ("emote_heart", "graphics/field_effects/pics/emotion_heart.png", 16, 16),
        ("emote_double_excl", "graphics/field_effects/pics/emotion_double_exclamation.png", 16, 16),
        ("emote_x", "graphics/field_effects/pics/emote_x.png", 16, 16),
        ("short_grass", "graphics/field_effects/pics/short_grass.png", 16, 16),
        ("tall_grass", "graphics/field_effects/pics/tall_grass.png", 16, 16),
        ("long_grass", "graphics/field_effects/pics/long_grass.png", 16, 16),
        ("jump_tall_grass", "graphics/field_effects/pics/jump_tall_grass.png", 16, 8),
        ("jump_long_grass", "graphics/field_effects/pics/jump_long_grass.png", 16, 16),
        ("ash", "graphics/field_effects/pics/ash.png", 16, 16),
        ("ash_puff", "graphics/field_effects/pics/ash_puff.png", 16, 16),
        ("ash_launch", "graphics/field_effects/pics/ash_launch.png", 16, 16),
        ("sand_footprints", "graphics/field_effects/pics/sand_footprints.png", 16, 16),
        ("deep_sand_footprints", "graphics/field_effects/pics/deep_sand_footprints.png", 16, 16),
        ("sand_pile", "graphics/field_effects/pics/sand_pile.png", 16, 8),
        ("bike_tire_tracks", "graphics/field_effects/pics/bike_tire_tracks.png", 16, 16),
        ("ripple", "graphics/field_effects/pics/ripple.png", 16, 16),
        ("splash", "graphics/field_effects/pics/splash.png", 16, 8),
        ("jump_small_splash", "graphics/field_effects/pics/jump_small_splash.png", 16, 8),
        ("jump_big_splash", "graphics/field_effects/pics/jump_big_splash.png", 16, 16),
        ("hot_springs_water", "graphics/field_effects/pics/hot_springs_water.png", 16, 16),
        ("bubbles", "graphics/field_effects/pics/bubbles.png", 32, 32),
        ("ground_impact_dust", "graphics/field_effects/pics/ground_impact_dust.png", 16, 8),
        ("cut_grass", "graphics/field_effects/pics/cut_grass.png", 8, 8),
        ("pokeball_glow", "graphics/field_effects/pics/pokeball_glow.png", 8, 8),
        ("bird", "graphics/field_effects/pics/bird.png", 32, 32),
        ("shadow_small", "graphics/field_effects/pics/shadow_small.png", 8, 8),
        ("shadow_medium", "graphics/field_effects/pics/shadow_medium.png", 16, 8),
        ("shadow_large", "graphics/field_effects/pics/shadow_large.png", 32, 8),
        ("shadow_extra_large", "graphics/field_effects/pics/shadow_extra_large.png", 64, 32),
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

    # HGSS / PBH 11-emotion animated follower emote strip (22 frames of 16x16, 2 frames per emotion)
    emotes_png = REPO / "graphics/misc/emotes.png"
    emotes_pal = REPO / "graphics/misc/emotes.pal"
    if emotes_png.exists():
        dst_emotes = fx_dir / "follower_emotes.png"
        if emotes_pal.exists():
            _render_indexed_png_with_jasc_pal(emotes_png, emotes_pal, dst_emotes)
        else:
            indexed_to_transparent_rgba(emotes_png, dst_emotes)
        im = Image.open(dst_emotes)
        manifest["follower_emotes"] = {
            "frameWidth": 16,
            "frameHeight": min(16, im.height),
            "frameCount": max(1, im.width // 16),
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


def _render_indexed_png_with_jasc_pal(src_png: Path, pal_path: Path, dst_png: Path) -> None:
    """Applies a JASC-PAL 16-color palette to an indexed PBH item icon PNG (index 0 transparent)."""
    im = Image.open(src_png)
    if im.mode != "P" or not pal_path.exists():
        indexed_to_transparent_rgba(src_png, dst_png)
        return
    pal = parse_jasc_pal(pal_path)
    w, h = im.size
    idx_px = im.load()
    rgba = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    out_px = rgba.load()
    for y in range(h):
        for x in range(w):
            idx = int(idx_px[x, y]) % 16
            if idx == 0:
                continue
            r, g, b = pal[idx]
            out_px[x, y] = (r, g, b, 255)
    dst_png.parent.mkdir(parents=True, exist_ok=True)
    rgba.save(dst_png)


def _load_item_graphics_maps() -> tuple[dict[str, Path], dict[str, Path]]:
    """Parses src/data/graphics/items.h mapping gItemIcon_* -> PNG and gItemIconPalette_* -> PAL."""
    gfx_h = REPO / "src/data/graphics/items.h"
    if not gfx_h.exists():
        return {}, {}
    raw = gfx_h.read_text(encoding="utf-8", errors="ignore")
    pic_map: dict[str, Path] = {}
    pal_map: dict[str, Path] = {}
    for sym, rel in re.findall(r"(gItemIcon_[A-Za-z0-9_]+)\s*\[\]\s*=\s*INCBIN_U\d+\(\"([^\"]+)\"", raw):
        pic_map[sym] = REPO / re.sub(r"\.4bpp(?:\.smol|\.lz)?$", ".png", rel)
    for sym, rel in re.findall(r"(gItemIconPalette_[A-Za-z0-9_]+)\s*\[\]\s*=\s*INCBIN_U\d+\(\"([^\"]+)\"", raw):
        pal_map[sym] = REPO / re.sub(r"\.gbapal(?:\.lz)?$", ".pal", rel)
    return pic_map, pal_map


def export_type_and_item_icons(items: dict[str, dict[str, Any]] | None = None) -> None:
    t_out = PACK / "ui/types"
    t_out.mkdir(parents=True, exist_ok=True)
    for p in (REPO / "graphics/types").glob("*.png"):
        if p.stem.startswith("contest_") or p.stem.startswith("battle_icons") or p.stem in ("fight",):
            continue
        indexed_to_transparent_rgba(p, t_out / p.name)

    i_out = PACK / "ui/items"
    i_out.mkdir(parents=True, exist_ok=True)
    # 1. Base copy of raw item icon PNGs as fallback
    for p in (REPO / "graphics/items/icons").glob("*.png"):
        indexed_to_transparent_rgba(p, i_out / p.name)

    # 2. Exact per-ITEM_* iconPic + iconPalette mapping from PBH items.h & graphics/items.h
    pic_map, pal_map = _load_item_graphics_maps()
    parsed_items = items if items is not None else parse_items()

    # Optional move-type lookup for TM/HM disc palette coloring
    tm_to_move: dict[str, str] = {}
    move_to_type: dict[str, str] = {}
    teach_path = BACKEND_DATA / "teachable_learnsets.json"
    moves_path = BACKEND_DATA / "moves_es.json"
    if teach_path.exists() and moves_path.exists():
        try:
            tm_to_move = json.loads(teach_path.read_text(encoding="utf-8")).get("tms", {})
            moves_db = json.loads(moves_path.read_text(encoding="utf-8"))
            move_to_type = {mid: str(mv.get("type", "TYPE_NORMAL")) for mid, mv in moves_db.items()}
        except Exception:
            pass

    for item_id, meta in parsed_items.items():
        stem = item_id.removeprefix("ITEM_").lower()
        dst = i_out / f"{stem}.png"
        icon_sym = str(meta.get("iconPic", "")).strip()
        pal_sym = str(meta.get("iconPalette", "")).strip()
        if icon_sym in pic_map:
            src_png = pic_map[icon_sym]
            pal_path = pal_map.get(pal_sym)
            if src_png.exists():
                if pal_path is not None and pal_path.exists():
                    _render_indexed_png_with_jasc_pal(src_png, pal_path, dst)
                else:
                    indexed_to_transparent_rgba(src_png, dst)
        elif meta.get("category") == "tm":
            src_png = REPO / ("graphics/items/icons/hm.png" if item_id.startswith("ITEM_HM") else "graphics/items/icons/tm.png")
            mv_id = tm_to_move.get(item_id, "")
            type_slug = move_to_type.get(mv_id, "TYPE_NORMAL").removeprefix("TYPE_").lower()
            pal_path = REPO / f"graphics/items/icon_palettes/{type_slug}_tm_hm.pal"
            if not pal_path.exists():
                pal_path = REPO / "graphics/items/icon_palettes/normal_tm_hm.pal"
            if src_png.exists():
                _render_indexed_png_with_jasc_pal(src_png, pal_path, dst)


def export_badges_and_region_map() -> None:
    """Exports the 8 Hoenn badges (badge_1..8.png) and the official 28x15 Hoenn region map (hoenn.png)."""
    badges_src = REPO / "graphics/trainer_card/badges.png"
    if badges_src.exists():
        b_out = PACK / "ui/badges"
        b_out.mkdir(parents=True, exist_ok=True)
        im = Image.open(badges_src)
        rgba = im.convert("RGBA")
        idx_px = im.load() if im.mode == "P" else None
        for i in range(8):
            x0 = i * 16
            if x0 + 16 > im.width or im.height < 16:
                break
            patch = rgba.crop((x0, 0, x0 + 16, 16))
            if idx_px is not None:
                p_px = patch.load()
                for y in range(16):
                    for x in range(16):
                        if idx_px[x0 + x, y] == 0:
                            p_px[x, y] = (0, 0, 0, 0)
            patch.save(b_out / f"badge_{i + 1}.png")

    map_png = REPO / "graphics/pokenav/region_map/map.png"
    map_bin = REPO / "graphics/pokenav/region_map/map.bin"
    if map_png.exists() and map_bin.exists():
        r_out = PACK / "ui/region_map"
        r_out.mkdir(parents=True, exist_ok=True)
        tileset = Image.open(map_png).convert("RGBA")
        tilemap = map_bin.read_bytes()
        tiles_per_row = max(1, tileset.width // 8)
        # Matches MAP_WIDTH=28, MAP_HEIGHT=15, MAPCURSOR_X_MIN=1, MAPCURSOR_Y_MIN=2 in src/region_map.c
        hoenn = Image.new("RGBA", (28 * 8, 15 * 8), (0, 0, 0, 255))
        for gy in range(15):
            for gx in range(28):
                off = (gy + 2) * 64 + (gx + 1)
                if off >= len(tilemap):
                    continue
                tid = tilemap[off]
                tx = (tid % tiles_per_row) * 8
                ty = (tid // tiles_per_row) * 8
                if ty + 8 <= tileset.height and tx + 8 <= tileset.width:
                    hoenn.paste(tileset.crop((tx, ty, tx + 8, ty + 8)), (gx * 8, gy * 8))
        hoenn.save(r_out / "hoenn.png")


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


def export_battle_visuals() -> dict[str, int]:
    """Exports 3-frame Poké Ball strips, trainer back-throw sheets, and native PBH battle anim sprites."""
    counts = {"balls": 0, "trainers": 0, "fx": 0}

    # 1. 3-frame Poké Ball strips (16x48 vertical: closed, half-open, open)
    balls_out = PACK / "sprites/battle_balls"
    balls_out.mkdir(parents=True, exist_ok=True)
    for src in sorted((REPO / "graphics/balls").glob("*.png")):
        if src.stem == "open":
            continue
        indexed_to_transparent_rgba(src, balls_out / src.name)
        counts["balls"] += 1

    # 2. Player trainer back-throw sheets (64x256 vertical: 4 frames of 64x64)
    tr_out = PACK / "sprites/battle_trainers"
    tr_out.mkdir(parents=True, exist_ok=True)
    for name in ("brendan", "may"):
        src = REPO / f"graphics/trainers/back_pics/{name}.png"
        if src.exists():
            indexed_to_transparent_rgba(src, tr_out / f"{name}_back.png")
            counts["trainers"] += 1

    # 3. Native pixel-art battle FX strips (graphics/battle_anims/sprites/)
    fx_out = PACK / "sprites/battle_fx"
    fx_out.mkdir(parents=True, exist_ok=True)
    fx_specs = [
        ("gold_stars", "gold_stars.png", 16, 16, 1),
        ("sparkle_1", "sparkle_1.png", 32, 32, 8),
        ("impact", "impact.png", 32, 32, 1),
        ("cross_impact", "cross_impact.png", 32, 32, 1),
        ("slash", "slash.png", 32, 32, 4),
        ("fire", "fire.png", 32, 32, 8),
        ("water_droplet", "water_droplet.png", 32, 32, 8),
        ("leaf", "leaf.png", 16, 16, 9),
        ("lightning", "lightning.png", 32, 32, 5),
        ("ice_chunk", "ice_chunk.png", 32, 32, 5),
        ("colored_orbs", "colored_orbs.png", 16, 16, 6),
        ("dragon_pulse_ring", "dragon_pulse_ring.png", 32, 32, 1),
        ("gold_ring", "gold_ring.png", 16, 16, 2),
        ("guard_ring", "guard_ring.png", 64, 32, 1),
        ("poison_bubble", "poison_bubble.png", 16, 16, 3),
        ("whirlwind", "whirlwind.png", 64, 64, 1),
    ]
    manifest: dict[str, dict[str, int]] = {}
    for key, fname, fw, fh, max_frames in fx_specs:
        src = REPO / "graphics/battle_anims/sprites" / fname
        if not src.exists():
            continue
        w, h = indexed_to_transparent_rgba(src, fx_out / f"{key}.png")
        eff_fw = min(fw, w)
        eff_fh = min(fh, h)
        cnt = min(max_frames, max(1, h // max(1, eff_fh)))
        manifest[key] = {
            "frameWidth": eff_fw,
            "frameHeight": eff_fh,
            "frameCount": cnt,
        }
        counts["fx"] += 1
    (fx_out / "battle_fx_manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    return counts


def export_battle_ui_sprites() -> None:
    """Exports official PBH move category icons (physical/special/status) and battle caught indicator."""
    cat_src = REPO / "graphics/interface/category_icons.png"
    if cat_src.exists():
        cat_out = PACK / "ui/categories"
        cat_out.mkdir(parents=True, exist_ok=True)
        im = Image.open(cat_src)
        idx_px = im.load() if im.mode == "P" else None
        rgba = im.convert("RGBA")
        # PBH category_icons.png is 16x48: three 16x16 icons stacked vertically (physical, special, status).
        for idx, name in enumerate(("physical", "special", "status")):
            y0 = idx * 16
            if y0 + 16 > im.height:
                break
            patch = rgba.crop((0, y0, min(16, im.width), y0 + 16))
            if idx_px is not None:
                p_px = patch.load()
                for y in range(patch.height):
                    for x in range(patch.width):
                        if int(idx_px[x, y0 + y]) == 0:
                            p_px[x, y] = (0, 0, 0, 0)
            patch.save(cat_out / f"{name}.png")

    caught_src = REPO / "graphics/battle_interface/ball_caught_indicator.png"
    if caught_src.exists():
        b_out = PACK / "ui/battle"
        b_out.mkdir(parents=True, exist_ok=True)
        indexed_to_transparent_rgba(caught_src, b_out / "ball_caught_indicator.png")


def export_fonts() -> None:
    dst = ROOT / "client/assets/fonts"
    dst.mkdir(parents=True, exist_ok=True)
    for fn in ("NotoSans-Regular.ttf", "NotoSans-Medium.ttf", "NotoSans-Bold.ttf"):
        src = Path("/usr/share/fonts/noto") / fn
        if src.exists():
            shutil.copy2(src, dst / fn)
