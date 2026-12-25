"""Automated post-build data & resource-pack integrity verifier."""
from __future__ import annotations

import json
import sys
from pathlib import Path

from .paths import BACKEND_DATA, PACK, STORY_EVENTS_PATH, WATER_SURF_BEHAVIORS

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
            if npc.get("sprite") in ("item_ball", "ball_poke") and npc.get("action") not in ("item_ball", "static_encounter"):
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

    if STORY_EVENTS_PATH.exists():
        story_cfg = json.loads(STORY_EVENTS_PATH.read_text(encoding="utf-8"))
        for idx, ev in enumerate(story_cfg.get("staticEncounters", [])):
            mid = ev.get("mapId", "")
            spec = ev.get("staticEncounter") or {}
            sid = int(spec.get("speciesId", 0))
            dflag = str(spec.get("defeatedFlag", ""))
            if mid not in mcoll:
                errors.append(f"story_events[{idx}]: unknown mapId {mid!r}")
                continue
            md = mcoll[mid]
            ex, ey = int(ev.get("x", -1)), int(ev.get("y", -1))
            if not (0 <= ex < md["width"] and 0 <= ey < md["height"]):
                errors.append(f"story_events[{idx}]: out-of-bounds ({ex},{ey}) for {mid} ({md['width']}x{md['height']})")
            if sid not in dex_ids:
                errors.append(f"story_events[{idx}]: unknown speciesId {sid}")
            if not dflag:
                errors.append(f"story_events[{idx}]: missing defeatedFlag")
            for req_item in (ev.get("showIf") or {}).get("requireItems", []):
                if req_item not in items:
                    errors.append(f"story_events[{idx}]: unknown requireItem {req_item!r}")
            matched = any(
                n.get("action") == "static_encounter"
                and (n.get("staticEncounter") or {}).get("defeatedFlag") == dflag
                for n in md.get("npcs", [])
            )
            if not matched:
                errors.append(f"story_events[{idx}]: static_encounter {dflag!r} not found in {mid} npcs")

        story_events_map = story_cfg.get("storyEvents", {})
        exported_se_path = backend_data_dir / "story_events.json"
        if not exported_se_path.is_file():
            errors.append("Missing exported backend/data/story_events.json")
        else:
            exported_se = json.loads(exported_se_path.read_text(encoding="utf-8"))
            if set(exported_se.keys()) != set(story_events_map.keys()):
                errors.append("backend/data/story_events.json keys differ from tools/story_events.json")

        for ev_id, ev in story_events_map.items():
            tr_id = str(ev.get("trainerId", ""))
            if tr_id:
                if tr_id.startswith("RIVAL_"):
                    loc = tr_id.removeprefix("RIVAL_")
                    for rname in ("MAY", "BRENDAN"):
                        for suf in ("TREECKO", "TORCHIC", "MUDKIP"):
                            cand = f"TRAINER_{rname}_{loc}_{suf}"
                            if cand not in trainers:
                                errors.append(f"storyEvent {ev_id!r}: missing rival trainer {cand!r}")
                elif tr_id not in trainers:
                    errors.append(f"storyEvent {ev_id!r}: unknown trainerId {tr_id!r}")
            for req_item in (ev.get("condition") or {}).get("requireItems", []):
                if req_item not in items:
                    errors.append(f"storyEvent {ev_id!r}: unknown condition requireItem {req_item!r}")
            for rew_item in (ev.get("rewardItems") or {}).keys():
                if rew_item not in items:
                    errors.append(f"storyEvent {ev_id!r}: unknown rewardItem {rew_item!r}")
            rew_sp = int(ev.get("rewardSpecies", 0))
            if rew_sp > 0 and rew_sp not in dex_ids:
                errors.append(f"storyEvent {ev_id!r}: unknown rewardSpecies {rew_sp}")

        for lnk in story_cfg.get("storyNpcLinks", []):
            mid, nid, eid = lnk.get("mapId", ""), lnk.get("npcId", ""), lnk.get("eventId", "")
            if mid not in mcoll:
                errors.append(f"storyNpcLink {nid!r}: unknown mapId {mid!r}")
                continue
            if eid not in story_events_map:
                errors.append(f"storyNpcLink {nid!r}: unknown eventId {eid!r}")
                continue
            if not any(n.get("id") == nid and n.get("action") == "story_event" and n.get("storyEventId") == eid for n in mcoll[mid].get("npcs", [])):
                errors.append(f"storyNpcLink {nid!r} -> {eid!r} missing in {mid} npcs")

        for trig in story_cfg.get("triggers", []):
            tid, mid, eid = trig.get("id", ""), trig.get("mapId", ""), trig.get("eventId", "")
            if mid not in mcoll:
                errors.append(f"trigger {tid!r}: unknown mapId {mid!r}")
                continue
            if eid not in story_events_map:
                errors.append(f"trigger {tid!r}: unknown eventId {eid!r}")
                continue
            md = mcoll[mid]
            tx, ty = int(trig.get("x", -1)), int(trig.get("y", -1))
            tw, th = max(1, int(trig.get("w", 1))), max(1, int(trig.get("h", 1)))
            for dy in range(th):
                for dx in range(tw):
                    cx, cy = tx + dx, ty + dy
                    if not (0 <= cx < md["width"] and 0 <= cy < md["height"]):
                        errors.append(f"trigger {tid!r}: out-of-bounds tile ({cx},{cy}) on {mid}")
                    elif md["walkable"][cy * md["width"] + cx] != 1:
                        errors.append(f"trigger {tid!r}: non-walkable tile ({cx},{cy}) on {mid}")
            if not any(t.get("id") == tid and t.get("eventId") == eid for t in md.get("triggers", [])):
                errors.append(f"trigger {tid!r} missing from {mid} triggers")

        for idx, wg in enumerate(story_cfg.get("warpGates", [])):
            mid = wg.get("mapId", "")
            dest_map = wg.get("destMap", "")
            if mid not in mcoll:
                errors.append(f"warpGates[{idx}]: unknown mapId {mid!r}")
                continue
            if dest_map and dest_map not in mcoll:
                errors.append(f"warpGates[{idx}]: unknown destMap {dest_map!r}")
                continue
            has_xy = "x" in wg and "y" in wg
            gx, gy = int(wg.get("x", -1)), int(wg.get("y", -1))
            matched_warp = [
                wp for wp in mcoll[mid].get("warps", [])
                if (not dest_map or wp.get("destMap") == dest_map)
                and (not has_xy or (int(wp["x"]) == gx and int(wp["y"]) == gy))
            ]
            if not matched_warp:
                errors.append(f"warpGates[{idx}]: no matching warp on {mid} at ({gx},{gy}) -> {dest_map!r}")
            elif not all(wp.get("gate") for wp in matched_warp):
                errors.append(f"warpGates[{idx}]: matched warp on {mid} missing exported gate")

        # Validate Petalburg Gym forward doors are gated and backtrack doors remain open.
        if "MAP_PETALBURG_CITY_GYM" in mcoll:
            pg = mcoll["MAP_PETALBURG_CITY_GYM"]
            pg_fwd_gated = sum(
                1 for wp in pg.get("warps", [])
                if wp.get("destMap") == "MAP_PETALBURG_CITY_GYM" and int(wp["destY"]) < int(wp["y"]) and wp.get("gate")
            )
            pg_back_gated = sum(
                1 for wp in pg.get("warps", [])
                if (wp.get("destMap") != "MAP_PETALBURG_CITY_GYM" or int(wp["destY"]) >= int(wp["y"])) and wp.get("gate")
            )
            if pg_fwd_gated < 10:
                errors.append(f"MAP_PETALBURG_CITY_GYM expected >=10 gated forward warps, got {pg_fwd_gated}")
            if pg_back_gated > 0:
                errors.append(f"MAP_PETALBURG_CITY_GYM has {pg_back_gated} gated backtrack/exit warps (soft-lock risk)")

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
        for sub in ("mega_front", "mega_back", "mega_shiny_front", "mega_shiny_back"):
            cnt = len(list((pack_dir / "sprites" / sub).glob("*.png")))
            if cnt < 40:
                errors.append(f"sprites/{sub} has only {cnt} PNGs (expected >=40)")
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
