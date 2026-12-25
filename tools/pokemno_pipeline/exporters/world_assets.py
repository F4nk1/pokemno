"""Orchestrator for Hoenn maps, avatars/NPCs, field FX, battle backgrounds, icons, and fonts."""
from __future__ import annotations

import json
import shutil
from typing import Any

from ..extractors.follower_dialog import export_follower_messages
from ..extractors.maps import export_world
from ..paths import BACKEND_DATA, MANIFEST_PATH, PACK, REPO, SCOPE_PATH, STORY_EVENTS_PATH
from .resource_pack import export_anim_front_sprites
from .sprites_ui import (
    export_avatars_and_npcs,
    export_badges_and_region_map,
    export_battle_environments,
    export_battle_visuals,
    export_battle_ui_sprites,
    export_field_effects,
    export_fonts,
    export_minimalist_ui_icons,
    export_type_and_item_icons,
)


def export_world_assets(avatars_fx_only: bool = False) -> None:
    if not REPO.exists():
        raise SystemExit(f"Missing Base Hispana at {REPO}")
    if avatars_fx_only:
        export_avatars_and_npcs({})
        fx = export_field_effects()
        bv = export_battle_visuals()
        export_battle_ui_sprites()
        af = export_anim_front_sprites()
        print(f"Exported avatars + {len(fx)} field effects + battle visuals {bv} + battle UI sprites + anim_front {af}.")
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
    if STORY_EVENTS_PATH.exists():
        story_cfg = json.loads(STORY_EVENTS_PATH.read_text(encoding="utf-8"))
        (BACKEND_DATA / "story_events.json").write_text(
            json.dumps(story_cfg.get("storyEvents", {}), ensure_ascii=False, indent=2) + "\n",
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
    f_msgs = export_follower_messages()
    if f_msgs:
        pool_total = sum(len(v) for v in f_msgs.get("pools", {}).values())
        print(f"  follower messages exported={pool_total} basic + {len(f_msgs.get('conditionals', []))} contextual -> follower_messages_es.json")
    for fn in ("types_es.json", "natures_es.json"):
        src_data = BACKEND_DATA / fn
        if src_data.exists():
            shutil.copy2(src_data, PACK / fn)
    export_battle_environments()
    bv = export_battle_visuals()
    af = export_anim_front_sprites()
    print(f"  battle visuals={bv}, anim_front={af}")
    export_type_and_item_icons()
    export_battle_ui_sprites()
    export_badges_and_region_map()
    export_minimalist_ui_icons()
    export_fonts()
    print("Done.")
