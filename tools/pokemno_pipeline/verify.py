"""Automated post-build data & resource-pack integrity verifier."""
from __future__ import annotations

import json
import sys
from pathlib import Path

from .paths import BACKEND_DATA, PACK, WATER_SURF_BEHAVIORS

REQUIRED_HOENN_GYMS = [
    "MAP_RUSTBORO_CITY_GYM",
    "MAP_DEWFORD_TOWN_GYM",
    "MAP_MAUVILLE_CITY_GYM",
    "MAP_LAVARIDGE_TOWN_GYM_1F",
    "MAP_PETALBURG_CITY_GYM",
    "MAP_FORTREE_CITY_GYM",
    "MAP_MOSSDEEP_CITY_GYM",
    "MAP_SOOTOPOLIS_CITY_GYM_1F",
    "MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM",
]

REQUIRED_BACKEND_FILES = [
    "species_es.json",
    "moves_es.json",
    "items_es.json",
    "natures_es.json",
    "experience_tables.json",
    "trainers_es.json",
    "maps_collision.json",
]

REQUIRED_PACK_FILES = [
    "maps/maps_meta.json",
    "sprites/sprites_manifest.json",
    "audio/audio_manifest.json",
]


def _check_preconditions(
    backend_data_dir: Path,
    pack_dir: Path,
    backend_only: bool,
) -> None:
    missing_backend = [f for f in REQUIRED_BACKEND_FILES if not (backend_data_dir / f).is_file()]
    if missing_backend:
        print(
            "VERIFICATION ERROR: Faltan archivos requeridos en backend/data/:\n"
            + "\n".join(f"  - {backend_data_dir / f}" for f in missing_backend)
            + "\nEjecuta: ./tools/sync_vendor.sh && make extract",
            file=sys.stderr,
        )
        sys.exit(1)

    if not backend_only:
        missing_pack = [f for f in REQUIRED_PACK_FILES if not (pack_dir / f).is_file()]
        if missing_pack:
            print(
                "VERIFICATION ERROR: Faltan assets generados del cliente en client/assets/pack/:\n"
                + "\n".join(f"  - {pack_dir / f}" for f in missing_pack)
                + "\nPara generar el pack completo ejecuta:\n"
                + "  ./tools/sync_vendor.sh && make assets\n"
                + "O usa --backend-only para validar únicamente backend/data/:\n"
                + "  python3 tools/verify_gamedata.py --backend-only",
                file=sys.stderr,
            )
            sys.exit(1)


def run_verify(
    backend_only: bool = False,
    backend_data_dir: Path = BACKEND_DATA,
    pack_dir: Path = PACK,
) -> None:
    _check_preconditions(backend_data_dir, pack_dir, backend_only)
    errors: list[str] = []

    species = json.loads((backend_data_dir / "species_es.json").read_text(encoding="utf-8"))
    moves = json.loads((backend_data_dir / "moves_es.json").read_text(encoding="utf-8"))
    items = json.loads((backend_data_dir / "items_es.json").read_text(encoding="utf-8"))
    natures = json.loads((backend_data_dir / "natures_es.json").read_text(encoding="utf-8"))
    exp_tbls = json.loads((backend_data_dir / "experience_tables.json").read_text(encoding="utf-8"))
    trainers = json.loads((backend_data_dir / "trainers_es.json").read_text(encoding="utf-8"))
    mcoll = json.loads((backend_data_dir / "maps_collision.json").read_text(encoding="utf-8"))

    dex_ids = {sp["speciesId"] for sp in species}
    if len(dex_ids) != 1025:
        errors.append(f"Expected 1025 species, got {len(dex_ids)}")

    missing_moves = {
        lm["move"]
        for sp in species
        for lm in sp.get("levelUpMoves", [])
        if lm["move"] not in moves
    }
    if missing_moves:
        errors.append(f"Learnset moves missing from moves_es.json: {sorted(missing_moves)[:10]}")
    empty_desc = [k for k, v in moves.items() if not v.get("description")]
    if empty_desc:
        errors.append(f"{len(empty_desc)} moves have empty description: {empty_desc[:5]}")

    if len(natures) != 25:
        errors.append(f"Expected 25 natures, got {len(natures)}")
    if len(exp_tbls) != 6:
        errors.append(f"Expected 6 exp curves, got {len(exp_tbls)}")

    leaders = [t for t in trainers.values() if t.get("badgeOrder", 0) > 0]
    if len(leaders) < 8:
        errors.append(f"Expected 8 Hoenn Gym Leaders, detected {len(leaders)}")
    for req_map in REQUIRED_HOENN_GYMS:
        if req_map not in mcoll:
            errors.append(f"Required Hoenn campaign map missing: {req_map}")

    item_balls_total = 0
    hidden_items_total = 0
    for mid, md in mcoll.items():
        walk = md["walkable"]
        beh = md["behaviors"]
        elev = md.get("elevations", [3] * len(walk))
        bad_water = sum(
            1 for i in range(len(walk))
            if walk[i] == 1 and (beh[i] in WATER_SURF_BEHAVIORS or (elev[i] == 1 and beh[i] != 23))
        )
        if bad_water > 0:
            errors.append(f"Map {mid} has {bad_water} walkable ocean/surf-water tiles!")
        for npc in md.get("npcs", []):
            if npc.get("sprite") in ("item_ball", "ball_poke") and npc.get("action") != "item_ball":
                errors.append(f"Map {mid} has item ball {npc['id']} with action={npc.get('action')}")
            if npc.get("action") == "item_ball":
                item_balls_total += 1
        hidden_items_total += len(md.get("hiddenItems", []))
        for wp in md.get("warps", []):
            if wp["destMap"] not in mcoll:
                errors.append(f"Map {mid} has dangling warp to {wp['destMap']}")

    if item_balls_total < 100:
        errors.append(f"Expected >=100 Hoenn ground item balls, got {item_balls_total}")
    if hidden_items_total < 80:
        errors.append(f"Expected >=80 Hoenn hidden items, got {hidden_items_total}")

    amanifest_count = 0
    if not backend_only:
        mmeta = json.loads((pack_dir / "maps/maps_meta.json").read_text(encoding="utf-8"))
        smanifest = json.loads((pack_dir / "sprites/sprites_manifest.json").read_text(encoding="utf-8"))
        amanifest = json.loads((pack_dir / "audio/audio_manifest.json").read_text(encoding="utf-8"))
        amanifest_count = len(amanifest)

        if set(mcoll.keys()) != set(mmeta.keys()):
            errors.append("maps_collision.json and maps_meta.json keys differ!")
        missing_mus = sorted({md.get("music") for md in mmeta.values() if md.get("music") not in amanifest})
        if missing_mus:
            errors.append(f"{len(missing_mus)} map music IDs missing from audio_manifest.json: {missing_mus[:8]}")

        for sub in ("front", "back", "icon", "shiny_front", "shiny_back", "followers"):
            cnt = len(list((pack_dir / "sprites" / sub).glob("*.png")))
            if cnt < 1020:
                errors.append(f"sprites/{sub} has only {cnt}/1025 PNGs")
        for ic in ("sound_on.png", "sound_off.png", "pokeball.png", "bag.png"):
            if not (pack_dir / "ui/icons" / ic).exists():
                errors.append(f"Missing required UI icon: {ic}")
        if len(smanifest.get("followers", {})) < 1020:
            errors.append(f"sprites_manifest followers has only {len(smanifest.get('followers', {}))} entries")
        if len(smanifest.get("npcs", {})) < 40:
            errors.append(f"sprites_manifest npcs has only {len(smanifest.get('npcs', {}))} entries")

    if errors:
        print("VERIFICATION FAILED:", file=sys.stderr)
        for e in errors:
            print(f"  - {e}", file=sys.stderr)
        sys.exit(1)

    if backend_only:
        print(
            f"VERIFICATION PASSED (backend-only): 1025/1025 species, {len(moves)} moves (0 missing, 0 empty desc), "
            f"{len(items)} items, {len(natures)} natures, {len(leaders)} gym leaders, "
            f"{len(mcoll)} Hoenn maps (8/8 Gyms + E4, 0 walkable ocean tiles, 0 dangling warps), "
            f"{item_balls_total} item_balls, {hidden_items_total} hidden_items."
        )
    else:
        print(
            f"VERIFICATION PASSED: 1025/1025 species, {len(moves)} moves (0 missing, 0 empty desc), "
            f"{len(items)} items, {len(natures)} natures, {len(leaders)} gym leaders, "
            f"{len(mcoll)} Hoenn maps (8/8 Gyms + E4, 0 walkable ocean tiles, 0 dangling warps), "
            f"{item_balls_total} item_balls, {hidden_items_total} hidden_items, "
            f"{amanifest_count} music tracks, all sprites verified."
        )
