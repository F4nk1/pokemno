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
import shutil
import sys
from pathlib import Path
from typing import Any

_TOOLS_DIR = str(Path(__file__).resolve().parent)
if _TOOLS_DIR not in sys.path:
    sys.path.insert(0, _TOOLS_DIR)

from world_export import (  # noqa: E402
    BACKEND_DATA,
    MANIFEST_PATH,
    PACK,
    REPO,
    SCOPE_PATH,
    export_avatars_and_npcs,
    export_battle_environments,
    export_field_effects,
    export_fonts,
    export_minimalist_ui_icons,
    export_type_and_item_icons,
    export_world,
)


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
