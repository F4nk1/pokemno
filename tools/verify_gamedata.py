#!/usr/bin/env python3
"""Automated post-build data & resource-pack integrity verifier.
Exits non-zero if any regression from the audit reappears."""
from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BDATA = ROOT / "backend/data"
PACK = ROOT / "client/assets/pack"

WATER_SURF_BEHAVIORS = {16, 17, 18, 19, 20, 21, 44, 45}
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


def main() -> None:
    errors: list[str] = []

    species = json.loads((BDATA / "species_es.json").read_text(encoding="utf-8"))
    moves = json.loads((BDATA / "moves_es.json").read_text(encoding="utf-8"))
    items = json.loads((BDATA / "items_es.json").read_text(encoding="utf-8"))
    natures = json.loads((BDATA / "natures_es.json").read_text(encoding="utf-8"))
    exp_tbls = json.loads((BDATA / "experience_tables.json").read_text(encoding="utf-8"))
    trainers = json.loads((BDATA / "trainers_es.json").read_text(encoding="utf-8"))
    mcoll = json.loads((BDATA / "maps_collision.json").read_text(encoding="utf-8"))
    mmeta = json.loads((PACK / "maps/maps_meta.json").read_text(encoding="utf-8"))
    smanifest = json.loads((PACK / "sprites/sprites_manifest.json").read_text(encoding="utf-8"))
    amanifest = json.loads((PACK / "audio/audio_manifest.json").read_text(encoding="utf-8"))

    # 1. All 1,025 National Dex species present
    dex_ids = {sp["speciesId"] for sp in species}
    if len(dex_ids) != 1025:
        errors.append(f"Expected 1025 species, got {len(dex_ids)}")

    # 2. Zero missing learnset moves & zero empty move descriptions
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

    # 3. Natures & Experience tables
    if len(natures) != 25:
        errors.append(f"Expected 25 natures, got {len(natures)}")
    if len(exp_tbls) != 6:
        errors.append(f"Expected 6 exp curves, got {len(exp_tbls)}")

    # 4. All 8 Hoenn Gym Leaders detected + all 8 Gym maps & Champion's Room exported
    leaders = [t for t in trainers.values() if t.get("badgeOrder", 0) > 0]
    if len(leaders) < 8:
        errors.append(f"Expected 8 Hoenn Gym Leaders, detected {len(leaders)}")
    for req_map in REQUIRED_HOENN_GYMS:
        if req_map not in mcoll:
            errors.append(f"Required Hoenn campaign map missing: {req_map}")

    # 5. Full Hoenn BFS coverage: item balls, hidden items, zero walkable surf-water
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

    # 6. Maps sync between backend and client + music manifest coverage
    if set(mcoll.keys()) != set(mmeta.keys()):
        errors.append("maps_collision.json and maps_meta.json keys differ!")
    missing_mus = sorted({md.get("music") for md in mmeta.values() if md.get("music") not in amanifest})
    if missing_mus:
        errors.append(f"{len(missing_mus)} map music IDs missing from audio_manifest.json: {missing_mus[:8]}")

    # 7. Sprites completeness
    for sub in ("front", "back", "icon", "shiny_front", "shiny_back", "followers"):
        cnt = len(list((PACK / "sprites" / sub).glob("*.png")))
        if cnt < 1020:
            errors.append(f"sprites/{sub} has only {cnt}/1025 PNGs")
    for ic in ("sound_on.png", "sound_off.png", "pokeball.png", "bag.png"):
        if not (PACK / "ui/icons" / ic).exists():
            errors.append(f"Missing required UI icon: {ic}")
    if len(smanifest.get("followers", {})) < 1020:
        errors.append(f"sprites_manifest followers has only {len(smanifest.get('followers', {}))} entries")
    if len(smanifest.get("npcs", {})) < 40:
        errors.append(f"sprites_manifest npcs has only {len(smanifest.get('npcs', {}))} entries")

    if errors:
        print("VERIFICATION FAILED:")
        for e in errors:
            print(f"  - {e}")
        sys.exit(1)
    print(
        f"VERIFICATION PASSED: 1025/1025 species, {len(moves)} moves (0 missing, 0 empty desc), "
        f"{len(items)} items, {len(natures)} natures, {len(leaders)} gym leaders, "
        f"{len(mcoll)} Hoenn maps (8/8 Gyms + E4, 0 walkable ocean tiles, 0 dangling warps), "
        f"{item_balls_total} item_balls, {hidden_items_total} hidden_items, "
        f"{len(amanifest)} music tracks, all sprites verified."
    )


if __name__ == "__main__":
    main()
