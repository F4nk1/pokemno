"""Extractor for authentic Spanish Pokémon follower reactions and contextual messages from PBH."""
from __future__ import annotations

import json
import re
from typing import Any

from ..paths import PACK, REPO

_SCRIPT_TO_REACTION = {
    "EventScript_FollowerDance": "dance",
    "EventScript_FollowerHopping": "hop",
    "EventScript_FollowerFastHopping": "fast_hop",
    "EventScript_FollowerLookAround": "look_around",
    "EventScript_FollowerLookAroundScared": "look_around",
    "EventScript_FollowerLookAway": "look_away",
    "EventScript_FollowerLookAwayBark": "look_away",
    "EventScript_FollowerLookAwayPoke": "poke",
    "EventScript_FollowerIsShivering": "shiver",
    "EventScript_FollowerShiverCuddling": "shiver",
    "EventScript_FollowerCuddling": "cuddle",
    "EventScript_FollowerPokingPlayer": "poke",
    "EventScript_FollowerPokeGround": "poke",
    "EventScript_FollowerGetCloser": "get_closer",
    "EventScript_FollowerJumpOnPlayer": "hop",
    "EventScript_FollowerStartled": "hop",
    "EventScript_FollowerDizzy": "dizzy",
    "EventScript_FollowerNostalgia": "nostalgia",
    "EventScript_FollowerFaceUp": "face_up",
    "EventScript_FollowerLookUp": "face_up",
}

_EMOTION_NAME = {
    "FOLLOWER_EMOTION_HAPPY": "happy",
    "FOLLOWER_EMOTION_NEUTRAL": "neutral",
    "FOLLOWER_EMOTION_SAD": "sad",
    "FOLLOWER_EMOTION_UPSET": "upset",
    "FOLLOWER_EMOTION_ANGRY": "angry",
    "FOLLOWER_EMOTION_PENSIVE": "pensive",
    "FOLLOWER_EMOTION_LOVE": "love",
    "FOLLOWER_EMOTION_SURPRISE": "surprise",
    "FOLLOWER_EMOTION_CURIOUS": "curious",
    "FOLLOWER_EMOTION_MUSIC": "music",
    "FOLLOWER_EMOTION_POISONED": "poisoned",
}

_POOL_ARRAYS = [
    ("gFollowerHappyMessages", "happy"),
    ("gFollowerNeutralMessages", "neutral"),
    ("gFollowerSadMessages", "sad"),
    ("gFollowerUpsetMessages", "upset"),
    ("gFollowerAngryMessages", "angry"),
    ("gFollowerPensiveMessages", "pensive"),
    ("gFollowerLoveMessages", "love"),
    ("gFollowerSurpriseMessages", "surprise"),
    ("gFollowerCuriousMessages", "curious"),
    ("gFollowerMusicMessages", "music"),
    ("gFollowerPoisonedMessages", "poisoned"),
]


def _clean_text(raw: str) -> str:
    txt = raw.replace("\\n", " ").replace("\\l", " ").replace("\\p", " ")
    txt = txt.replace("{STR_VAR_1}", "{NAME}").replace("POKéMON", "Pokémon")
    txt = re.sub(r"\s+", " ", txt).strip()
    return txt


def _parse_c_strings(src: str) -> dict[str, str]:
    out: dict[str, str] = {}
    for m in re.finditer(
        r'static\s+const\s+u8\s+(\w+)\[\]\s*=\s*_\(((?:\s*"[^"]*")+\s*)\);',
        src,
        re.S,
    ):
        parts = re.findall(r'"([^"]*)"', m.group(2))
        out[m.group(1)] = _clean_text("".join(parts))
    return out


def _parse_string_arrays(src: str, strings: dict[str, str]) -> dict[str, list[str]]:
    out: dict[str, list[str]] = {}
    for m in re.finditer(
        r"static\s+const\s+u8\*\s+const\s+(\w+)\[\]\s*=\s*\{([^}]+)\};",
        src,
        re.S,
    ):
        items = [x.strip() for x in m.group(2).split(",") if x.strip() and x.strip() != "NULL"]
        resolved = [strings[k] for k in items if k in strings]
        if resolved:
            out[m.group(1)] = resolved
    return out


def _parse_mb_constants() -> dict[str, int]:
    mb_h = REPO / "include/constants/metatile_behaviors.h"
    if not mb_h.exists():
        return {}
    raw = mb_h.read_text(encoding="utf-8", errors="ignore")
    enum_m = re.search(r"enum\s*\{(.*?)\};", raw, re.S)
    if not enum_m:
        return {}
    out: dict[str, int] = {}
    cur = 0
    for line in enum_m.group(1).splitlines():
        line = re.sub(r"//.*", "", line).strip()
        if not line:
            continue
        for tok in line.split(","):
            tok = tok.strip()
            if not tok:
                continue
            if "=" in tok:
                name, val = [p.strip() for p in tok.split("=", 1)]
                try:
                    cur = int(val, 0)
                except ValueError:
                    continue
                out[name] = cur
            else:
                out[tok] = cur
            cur += 1
    return out


def export_follower_messages() -> dict[str, Any]:
    msg_h = REPO / "src/data/text/follower_messages.h"
    helper_c = REPO / "src/follower_helper.c"
    if not msg_h.exists() or not helper_c.exists():
        return {}

    msg_src = msg_h.read_text(encoding="utf-8", errors="ignore")
    helper_src = helper_c.read_text(encoding="utf-8", errors="ignore")
    mb_vals = _parse_mb_constants()

    # 1. Basic emotion pools from follower_messages.h
    basic_strs = _parse_c_strings(msg_src)
    pools: dict[str, list[dict[str, str]]] = {}
    for arr_name, emo in _POOL_ARRAYS:
        m = re.search(
            rf"const\s+struct\s+FollowerMsgInfo\s+{arr_name}\[\]\s*=\s*\{{(.*?)\n\}};",
            msg_src,
            re.S,
        )
        entries: list[dict[str, str]] = []
        if m:
            for item_m in re.finditer(r"\{(\w+)(?:\s*,\s*(\w+))?\}", m.group(1)):
                text = basic_strs.get(item_m.group(1))
                if not text:
                    continue
                script = item_m.group(2) or ""
                entries.append({
                    "text": text,
                    "reaction": _SCRIPT_TO_REACTION.get(script, "generic"),
                })
        pools[emo] = entries

    # 2. Contextual conditional messages from follower_helper.c
    cond_strs = _parse_c_strings(helper_src)
    cond_arrs = _parse_string_arrays(helper_src, cond_strs)
    conditionals: list[dict[str, Any]] = []

    tbl_m = re.search(
        r"gFollowerConditionalMessages\[COND_MSG_COUNT\]\s*=\s*\{(.*?)\n\};",
        helper_src,
        re.S,
    )
    if tbl_m:
        body = tbl_m.group(1)
        for bm in re.finditer(r"\[(COND_MSG_\w+)\]\s*=\s*\{([\s\S]*?)\n\s*\},", body):
            cid, block = bm.group(1), bm.group(2)
            tm = re.search(r"\.text\s*=\s*(?:\(u8\*\))?(\w+)", block)
            if not tm:
                continue
            sym = tm.group(1)
            texts = cond_arrs.get(sym) or ([cond_strs[sym]] if sym in cond_strs else [])
            if not texts:
                continue
            emo_m = re.search(r"\.emotion\s*=\s*(FOLLOWER_EMOTION_\w+)", block)
            emotion = _EMOTION_NAME.get(emo_m.group(1), "neutral") if emo_m else "neutral"
            scr_m = re.search(r"\.script\s*=\s*(\w+)", block)
            reaction = _SCRIPT_TO_REACTION.get(scr_m.group(1), "generic") if scr_m else "generic"
            or_flag = bool(re.search(r"\.orFlag\s*=\s*1", block))

            conds: dict[str, Any] = {}
            maps_list = re.findall(r"MATCH_MAP\((MAP_\w+)\)", block)
            if maps_list:
                conds["maps"] = maps_list
            mapsecs = re.findall(r"MATCH_MAPSEC\((MAPSEC_\w+)\)", block)
            if mapsecs:
                conds["mapsecs"] = mapsecs
            musics = re.findall(r"MATCH_MUSIC\((MUS_\w+)\)", block)
            if musics:
                conds["musics"] = musics
            weathers = [
                w.strip()
                for wm in re.findall(r"MATCH_WEATHER\(([^)]+)\)", block)
                for w in wm.split(",")
                if w.strip()
            ]
            if weathers:
                conds["weathers"] = weathers
            types_inc = [
                t.strip()
                for tm2 in re.findall(r"MATCH_TYPES\(([^)]+)\)", block)
                for t in tm2.split(",")
                if t.strip()
            ]
            if types_inc:
                conds["types"] = sorted(set(types_inc))
            types_exc = [
                t.strip()
                for tm2 in re.findall(r"MATCH_NOT_TYPES\(([^)]+)\)", block)
                for t in tm2.split(",")
                if t.strip()
            ]
            if types_exc:
                conds["notTypes"] = sorted(set(types_exc))
            statuses = re.findall(r"MATCH_STATUS\((STATUS1_\w+)\)", block)
            if statuses:
                conds["statuses"] = statuses
            tods = re.findall(r"MATCH_TIME_OF_DAY\((TIME_\w+)\)", block)
            if tods:
                conds["timeOfDay"] = tods
            on_mbs = [
                mb_vals[b.strip()]
                for om in re.findall(r"MATCH_ON_MB\(([^)]+)\)", block)
                for b in om.split(",")
                if b.strip() in mb_vals
            ]
            if on_mbs:
                conds["onMb"] = sorted(set(on_mbs))
            near_mbs = [
                {"mb": mb_vals[b], "radius": int(rad)}
                for b, rad in re.findall(r"MATCH_NEAR_MB\((MB_\w+)\s*,\s*(\d+)\)", block)
                if b in mb_vals
            ]
            if near_mbs:
                conds["nearMb"] = near_mbs
            species_inc = re.findall(r"MATCH_SPECIES\((SPECIES_\w+)\)", block)
            if species_inc:
                conds["species"] = species_inc

            if not conds:
                continue
            conditionals.append({
                "id": cid,
                "emotion": emotion,
                "reaction": reaction,
                "orFlag": or_flag,
                "texts": texts,
                "conditions": conds,
            })

    payload = {
        "emotions": list(_EMOTION_NAME.values()),
        "pools": pools,
        "conditionals": conditionals,
    }
    PACK.mkdir(parents=True, exist_ok=True)
    (PACK / "follower_messages_es.json").write_text(
        json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    return payload
