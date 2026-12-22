#!/usr/bin/env python3
"""Exports the complete modular Pokémon Resource Pack (front, back, icon, shiny_front,
shiny_back, mega_front, mega_back, followers, followers_shiny) from
vendor/Pokeemerald-Base-Hispana/graphics/pokemon into client/assets/pack/sprites/
and records exact per-species follower frame dimensions into sprites_manifest.json.
"""
from __future__ import annotations

import json
from pathlib import Path
from typing import Any

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
REPO = ROOT / "vendor/Pokeemerald-Base-Hispana"
SPECIES_JSON = ROOT / "backend/data/species_es.json"
OUT = ROOT / "client/assets/pack/sprites"
MANIFEST_PATH = OUT / "sprites_manifest.json"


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


def _save_transparent_rgba(
    src: Path,
    dst: Path,
    crop_top_frame: bool = False,
    pal_override: list[tuple[int, int, int]] | None = None,
) -> tuple[int, int] | None:
    if not src.exists():
        return None
    try:
        im = Image.open(src)
        if im.mode == "P":
            idx_data = list(im.getdata())
            if pal_override is not None:
                flat = [c for rgb in pal_override for c in rgb]
                im2 = im.copy()
                im2.putpalette(flat + [0] * (768 - len(flat)))
                rgba = im2.convert("RGBA")
            else:
                rgba = im.convert("RGBA")
            px = list(rgba.getdata())
            rgba.putdata([(0, 0, 0, 0) if idx_val == 0 else p for idx_val, p in zip(idx_data, px)])
        else:
            rgba = im.convert("RGBA")

        if crop_top_frame and rgba.height >= rgba.width * 2:
            rgba = rgba.crop((0, 0, rgba.width, rgba.width))

        dst.parent.mkdir(parents=True, exist_ok=True)
        rgba.save(dst)
        return rgba.size
    except Exception:
        return None


def _species_folder_candidates(const_name: str, gfx_root: Path) -> list[Path]:
    base = const_name.removeprefix("SPECIES_").lower()
    raw_cands = [base]
    if "_" in base:
        parts = base.split("_")
        raw_cands.append("/".join(parts))
        raw_cands.append(parts[0] + "_" + "".join(parts[1:]))
        # Form-specific base folder fallbacks (e.g. SPECIES_BURMY_PLANT -> burmy/plant or burmy)
        raw_cands.append(parts[0] + "/" + "_".join(parts[1:]))
        raw_cands.append(parts[0])
        if len(parts) >= 2:
            raw_cands.append("_".join(parts[:2]))
    seen = set()
    out: list[Path] = []
    for c in raw_cands:
        if c in seen:
            continue
        seen.add(c)
        p = gfx_root / c
        if p.is_dir():
            out.append(p)
            # If the base dir has nested form subdirs (e.g. burmy/plant, unown/a), add first matching subdir as fallback
            for sub in sorted(p.iterdir()):
                if sub.is_dir() and sub not in seen:
                    out.append(sub)
    return out


def _pick_file(folders: list[Path], filenames: tuple[str, ...]) -> tuple[Path | None, Path | None]:
    for folder in folders:
        for fn in filenames:
            fp = folder / fn
            if fp.exists():
                return folder, fp
    return None, None


def main() -> None:
    species = json.loads(SPECIES_JSON.read_text(encoding="utf-8"))
    gfx_root = REPO / "graphics/pokemon"

    for sub in ("front", "back", "icon", "shiny_front", "shiny_back", "followers", "followers_shiny", "mega_front", "mega_back"):
        (OUT / sub).mkdir(parents=True, exist_ok=True)

    manifest: dict[str, Any] = {}
    if MANIFEST_PATH.exists():
        try:
            manifest = json.loads(MANIFEST_PATH.read_text(encoding="utf-8"))
        except Exception:
            manifest = {}
    followers_meta: dict[str, dict[str, int]] = {}

    counts = {
        "front": 0, "back": 0, "icon": 0,
        "shiny_front": 0, "shiny_back": 0,
        "followers": 0, "followers_shiny": 0,
        "mega": 0,
    }

    for sp in species:
        dex_id = int(sp["speciesId"])
        folders = _species_folder_candidates(sp["constName"], gfx_root)
        if not folders:
            continue

        # Front + Shiny Front (check both front.png and anim_front.png!)
        f_dir, f_src = _pick_file(folders, ("front.png", "anim_front.png"))
        if f_src is not None and f_dir is not None:
            is_anim = f_src.name == "anim_front.png"
            if _save_transparent_rgba(f_src, OUT / "front" / f"{dex_id}.png", crop_top_frame=is_anim):
                counts["front"] += 1
            pal_dir, pal_src = _pick_file([f_dir] + folders, ("shiny.pal",))
            if pal_src is not None:
                spal = parse_jasc_pal(pal_src)
                if _save_transparent_rgba(f_src, OUT / "shiny_front" / f"{dex_id}.png", crop_top_frame=is_anim, pal_override=spal):
                    counts["shiny_front"] += 1

        # Back + Shiny Back
        b_dir, b_src = _pick_file(folders, ("back.png",))
        if b_src is not None and b_dir is not None:
            if _save_transparent_rgba(b_src, OUT / "back" / f"{dex_id}.png"):
                counts["back"] += 1
            _, pal_src = _pick_file([b_dir] + folders, ("shiny.pal",))
            if pal_src is not None:
                spal = parse_jasc_pal(pal_src)
                if _save_transparent_rgba(b_src, OUT / "shiny_back" / f"{dex_id}.png", pal_override=spal):
                    counts["shiny_back"] += 1

        # Icon (fallback to front if icon.png missing)
        _, i_src = _pick_file(folders, ("icon.png", "front.png", "anim_front.png"))
        if i_src is not None:
            if _save_transparent_rgba(i_src, OUT / "icon" / f"{dex_id}.png", crop_top_frame=True):
                counts["icon"] += 1

        # Follower Overworld + Shiny Follower + Exact Frame Size Metadata!
        ow_dir, ow_src = _pick_file(folders, ("overworld.png",))
        if ow_src is not None and ow_dir is not None:
            sz = _save_transparent_rgba(ow_src, OUT / "followers" / f"{dex_id}.png")
            if sz is not None:
                counts["followers"] += 1
                w, h = sz
                # PBH overworld sheets are 6 square frames (e.g. 192x32 -> 32x32, 384x64 -> 64x64) or 8 frames (256x32 -> 32x32)
                frame_h = h
                frame_w = h if (w % h == 0 and w // h >= 6) else 32
                frame_count = max(1, w // frame_w)
                followers_meta[str(dex_id)] = {
                    "frameWidth": frame_w,
                    "frameHeight": frame_h,
                    "frameCount": frame_count,
                }
            _, ow_spal = _pick_file([ow_dir] + folders, ("overworld_shiny.pal", "shiny.pal"))
            if ow_spal is not None:
                spal = parse_jasc_pal(ow_spal)
                if _save_transparent_rgba(ow_src, OUT / "followers_shiny" / f"{dex_id}.png", pal_override=spal):
                    counts["followers_shiny"] += 1

        # Mega Forms
        for me in sp.get("megaEvolutions", []):
            mc = me["formConst"].removeprefix("SPECIES_").lower()
            parts = mc.split("_", 1)
            mf_cands = []
            if len(parts) == 2:
                mf_cands.append(gfx_root / parts[0] / parts[1])
                mf_cands.append(gfx_root / parts[0] / parts[1].replace("_", "/"))
            mf_cands = [p for p in mf_cands if p.is_dir()]
            if mf_cands:
                _, mf_src = _pick_file(mf_cands, ("front.png", "anim_front.png"))
                if mf_src is not None:
                    if _save_transparent_rgba(mf_src, OUT / "mega_front" / f"{me['formConst']}.png", crop_top_frame=(mf_src.name == "anim_front.png")):
                        counts["mega"] += 1
                _, mb_src = _pick_file(mf_cands, ("back.png",))
                if mb_src is not None:
                    _save_transparent_rgba(mb_src, OUT / "mega_back" / f"{me['formConst']}.png")

    manifest["followers"] = followers_meta
    MANIFEST_PATH.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"Exported complete Resource Pack to {OUT}: {counts}")


if __name__ == "__main__":
    main()
