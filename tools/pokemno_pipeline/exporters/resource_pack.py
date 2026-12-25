"""Pokémon Resource Pack exporter (front, back, icon, shiny, mega, followers + manifest)."""
from __future__ import annotations

import json
from pathlib import Path
from typing import Any

from PIL import Image

from ..parsers.tilesets import parse_jasc_pal
from ..paths import BACKEND_DATA, MANIFEST_PATH, PACK, REPO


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


def export_anim_front_sprites() -> dict[str, int]:
    """Exports 2-frame vertical anim_front.png strips (64x128) + shiny variants without touching static front/."""
    species = json.loads((BACKEND_DATA / "species_es.json").read_text(encoding="utf-8"))
    gfx_root = REPO / "graphics/pokemon"
    out_dir = PACK / "sprites"
    (out_dir / "anim_front").mkdir(parents=True, exist_ok=True)
    (out_dir / "shiny_anim_front").mkdir(parents=True, exist_ok=True)
    counts = {"anim_front": 0, "shiny_anim_front": 0}
    for sp in species:
        dex_id = int(sp["speciesId"])
        folders = _species_folder_candidates(sp["constName"], gfx_root)
        if not folders:
            continue
        af_dir, af_src = _pick_file(folders, ("anim_front.png",))
        if af_src is None or af_dir is None:
            continue
        dst = out_dir / "anim_front" / f"{dex_id}.png"
        _, npal_src = _pick_file([af_dir] + folders, ("normal.pal",))
        npal = parse_jasc_pal(npal_src) if npal_src is not None else None
        if dst.exists() or _save_transparent_rgba(af_src, dst, crop_top_frame=False, pal_override=npal):
            counts["anim_front"] += 1
        _, pal_src = _pick_file([af_dir] + folders, ("shiny.pal",))
        if pal_src is not None:
            sdst = out_dir / "shiny_anim_front" / f"{dex_id}.png"
            if sdst.exists() or _save_transparent_rgba(af_src, sdst, crop_top_frame=False, pal_override=parse_jasc_pal(pal_src)):
                counts["shiny_anim_front"] += 1
    return counts


def export_resource_pack() -> None:
    species = json.loads((BACKEND_DATA / "species_es.json").read_text(encoding="utf-8"))
    gfx_root = REPO / "graphics/pokemon"
    out_dir = PACK / "sprites"

    for sub in ("front", "back", "icon", "shiny_front", "shiny_back", "followers", "followers_shiny", "mega_front", "mega_back", "mega_shiny_front", "mega_shiny_back"):
        (out_dir / sub).mkdir(parents=True, exist_ok=True)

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
        "mega": 0, "mega_shiny": 0,
    }

    for sp in species:
        dex_id = int(sp["speciesId"])
        folders = _species_folder_candidates(sp["constName"], gfx_root)
        if not folders:
            continue

        f_dir, f_src = _pick_file(folders, ("front.png", "anim_front.png"))
        if f_src is not None and f_dir is not None:
            is_anim = f_src.name == "anim_front.png"
            _, npal_src = _pick_file([f_dir] + folders, ("normal.pal",))
            npal = parse_jasc_pal(npal_src) if npal_src is not None else None
            if _save_transparent_rgba(f_src, out_dir / "front" / f"{dex_id}.png", crop_top_frame=is_anim, pal_override=npal):
                counts["front"] += 1
            _, pal_src = _pick_file([f_dir] + folders, ("shiny.pal",))
            if pal_src is not None:
                spal = parse_jasc_pal(pal_src)
                if _save_transparent_rgba(f_src, out_dir / "shiny_front" / f"{dex_id}.png", crop_top_frame=is_anim, pal_override=spal):
                    counts["shiny_front"] += 1

        b_dir, b_src = _pick_file(folders, ("back.png",))
        if b_src is not None and b_dir is not None:
            _, npal_src = _pick_file([b_dir] + folders, ("normal.pal",))
            npal = parse_jasc_pal(npal_src) if npal_src is not None else None
            if _save_transparent_rgba(b_src, out_dir / "back" / f"{dex_id}.png", pal_override=npal):
                counts["back"] += 1
            _, pal_src = _pick_file([b_dir] + folders, ("shiny.pal",))
            if pal_src is not None:
                spal = parse_jasc_pal(pal_src)
                if _save_transparent_rgba(b_src, out_dir / "shiny_back" / f"{dex_id}.png", pal_override=spal):
                    counts["shiny_back"] += 1

        _, i_src = _pick_file(folders, ("icon.png", "front.png", "anim_front.png"))
        if i_src is not None:
            if _save_transparent_rgba(i_src, out_dir / "icon" / f"{dex_id}.png", crop_top_frame=True):
                counts["icon"] += 1

        ow_dir, ow_src = _pick_file(folders, ("overworld.png",))
        if ow_src is not None and ow_dir is not None:
            _, ow_npal = _pick_file([ow_dir] + folders, ("overworld_normal.pal", "normal.pal"))
            npal_ow = parse_jasc_pal(ow_npal) if ow_npal is not None else None
            sz = _save_transparent_rgba(ow_src, out_dir / "followers" / f"{dex_id}.png", pal_override=npal_ow)
            if sz is not None:
                counts["followers"] += 1
                w, h = sz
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
                if _save_transparent_rgba(ow_src, out_dir / "followers_shiny" / f"{dex_id}.png", pal_override=spal):
                    counts["followers_shiny"] += 1

        for me in sp.get("megaEvolutions", []):
            mc = me["formConst"].removeprefix("SPECIES_").lower()
            parts = mc.split("_", 1)
            mf_cands = []
            if len(parts) == 2:
                mf_cands.append(gfx_root / parts[0] / parts[1])
                mf_cands.append(gfx_root / parts[0] / parts[1].replace("_", "/"))
            mf_cands = [p for p in mf_cands if p.is_dir()]
            if mf_cands:
                _, m_npal_src = _pick_file(mf_cands, ("normal.pal",))
                m_npal = parse_jasc_pal(m_npal_src) if m_npal_src is not None else None
                _, m_spal_src = _pick_file(mf_cands, ("shiny.pal",))
                m_spal = parse_jasc_pal(m_spal_src) if m_spal_src is not None else None
                _, mf_src = _pick_file(mf_cands, ("front.png", "anim_front.png"))
                if mf_src is not None:
                    crop_mf = mf_src.name == "anim_front.png"
                    if _save_transparent_rgba(mf_src, out_dir / "mega_front" / f"{me['formConst']}.png", crop_top_frame=crop_mf, pal_override=m_npal):
                        counts["mega"] += 1
                    if m_spal is not None:
                        if _save_transparent_rgba(mf_src, out_dir / "mega_shiny_front" / f"{me['formConst']}.png", crop_top_frame=crop_mf, pal_override=m_spal):
                            counts["mega_shiny"] += 1
                _, mb_src = _pick_file(mf_cands, ("back.png",))
                if mb_src is not None:
                    _save_transparent_rgba(mb_src, out_dir / "mega_back" / f"{me['formConst']}.png", pal_override=m_npal)
                    if m_spal is not None:
                        _save_transparent_rgba(mb_src, out_dir / "mega_shiny_back" / f"{me['formConst']}.png", pal_override=m_spal)

    manifest["followers"] = followers_meta
    MANIFEST_PATH.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    af_counts = export_anim_front_sprites()
    print(f"Exported complete Resource Pack to {out_dir}: {counts}, anim_front={af_counts}")
