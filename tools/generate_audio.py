#!/usr/bin/env python3
"""Data-driven audio compiler: reads every unique `music` track referenced by
client/assets/pack/maps/maps_meta.json (plus battle themes) and renders OGG tracks
directly from vendor/Pokeemerald-Base-Hispana/sound/songs/midi/, plus SFX WAVs
and audio_manifest.json.
"""
from __future__ import annotations

import concurrent.futures
import json
import math
import re
import struct
import subprocess
import wave
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MIDI_DIR = ROOT / "vendor/Pokeemerald-Base-Hispana/sound/songs/midi"
CRIES_DIR = ROOT / "vendor/Pokeemerald-Base-Hispana/sound/direct_sound_samples/cries"
SPECIES_JSON = ROOT / "backend/data/species_es.json"
MAPS_META = ROOT / "client/assets/pack/maps/maps_meta.json"
OUT_MUSIC = ROOT / "client/assets/pack/audio/music"
OUT_SFX = ROOT / "client/assets/pack/audio/sfx"
OUT_CRIES = ROOT / "client/assets/pack/audio/cries"
MANIFEST_PATH = ROOT / "client/assets/pack/audio/audio_manifest.json"

SR = 22050
BATTLE_TRACKS = [
    ("MUS_VS_WILD", "mus_vs_wild.mid", 36.0),
    ("MUS_VS_TRAINER", "mus_vs_trainer.mid", 36.0),
    ("MUS_VS_GYM_LEADER", "mus_vs_gym_leader.mid", 36.0),
    ("MUS_VS_ELITE_FOUR", "mus_vs_elite_four.mid", 36.0),
    ("MUS_VS_CHAMPION", "mus_vs_champion.mid", 36.0),
    ("MUS_VICTORY_WILD", "mus_victory_wild.mid", 14.0),
    ("MUS_VICTORY_TRAINER", "mus_victory_trainer.mid", 14.0),
    ("MUS_VICTORY_GYM_LEADER", "mus_victory_gym_leader.mid", 16.0),
    ("MUS_EVOLUTION", "mus_evolution_intro.mid", 12.0),
    ("MUS_SAILING", "mus_sailing.mid", 22.0),
]


def read_vlq(data: bytes, pos: int) -> tuple[int, int]:
    val = 0
    while True:
        b = data[pos]
        pos += 1
        val = (val << 7) | (b & 0x7F)
        if not (b & 0x80):
            return val, pos


def parse_midi_notes(path: Path, max_seconds: float) -> list[tuple[float, float, int, int, int]]:
    raw = path.read_bytes()
    if raw[:4] != b"MThd":
        return []
    _, fmt, ntrks, division = struct.unpack_from(">IHhh", raw, 4)
    pos = 14
    tempo_events: list[tuple[int, int]] = [(0, 500000)]
    all_raw_events: list[tuple[int, str, int, int, int]] = []

    for _ in range(ntrks):
        if pos + 8 > len(raw) or raw[pos : pos + 4] != b"MTrk":
            break
        tlen = struct.unpack_from(">I", raw, pos + 4)[0]
        pos += 8
        end = pos + tlen
        tick = 0
        running = 0
        while pos < end:
            delta, pos = read_vlq(raw, pos)
            tick += delta
            if pos >= end:
                break
            status = raw[pos]
            if status < 0x80:
                status = running
            else:
                pos += 1
                if status < 0xF0:
                    running = status
            if status == 0xFF:
                mtype = raw[pos]
                pos += 1
                mlen, pos = read_vlq(raw, pos)
                mdata = raw[pos : pos + mlen]
                pos += mlen
                if mtype == 0x51 and len(mdata) == 3:
                    us = (mdata[0] << 16) | (mdata[1] << 8) | mdata[2]
                    tempo_events.append((tick, us))
            elif status in (0xF0, 0xF7):
                slen, pos = read_vlq(raw, pos)
                pos += slen
            else:
                ev = status & 0xF0
                ch = status & 0x0F
                if ev in (0xC0, 0xD0):
                    pos += 1
                else:
                    d1 = raw[pos]
                    d2 = raw[pos + 1]
                    pos += 2
                    if ch == 9:
                        continue
                    if ev == 0x90 and d2 > 0:
                        all_raw_events.append((tick, "on", d1, d2, ch))
                    elif ev == 0x80 or (ev == 0x90 and d2 == 0):
                        all_raw_events.append((tick, "off", d1, 0, ch))

    tempo_events.sort()

    def tick_to_sec(t: int) -> float:
        sec = 0.0
        last_t = 0
        cur_us = 500000
        for tt, us in tempo_events:
            if t <= tt:
                break
            sec += ((tt - last_t) / division) * (cur_us / 1_000_000.0)
            last_t = tt
            cur_us = us
        sec += ((t - last_t) / division) * (cur_us / 1_000_000.0)
        return sec

    all_raw_events.sort(key=lambda x: x[0])
    active: dict[tuple[int, int], tuple[float, int]] = {}
    notes: list[tuple[float, float, int, int, int]] = []
    for tick, kind, note, vel, ch in all_raw_events:
        sec = tick_to_sec(tick)
        if sec > max_seconds:
            break
        key = (ch, note)
        if kind == "on":
            if key in active:
                st, v = active.pop(key)
                if sec > st:
                    notes.append((st, sec, note, v, ch))
            active[key] = (sec, vel)
        else:
            if key in active:
                st, v = active.pop(key)
                if sec > st:
                    notes.append((st, min(sec, max_seconds), note, v, ch))
    for (ch, note), (st, v) in active.items():
        if max_seconds > st:
            notes.append((st, min(st + 0.5, max_seconds), note, v, ch))
    return notes


def render_notes_to_ogg(notes: list[tuple[float, float, int, int, int]], out_ogg: Path, duration: float) -> None:
    total = int(duration * SR)
    buf = [0.0] * total
    for st, en, midi_note, vel, ch in notes:
        i0 = max(0, int(st * SR))
        i1 = min(total, int(en * SR))
        if i1 <= i0:
            continue
        freq = 440.0 * (2.0 ** ((midi_note - 69) / 12.0))
        if freq < 45 or freq > 3500:
            continue
        amp = (vel / 127.0) * (0.09 if ch % 3 == 0 else 0.065)
        nlen = i1 - i0
        attack = min(int(0.012 * SR), max(1, nlen // 4))
        release = min(int(0.045 * SR), max(1, nlen // 3))
        phase_inc = 2.0 * math.pi * freq / SR
        use_tri = (ch % 2 == 1)
        phase = 0.0
        for i in range(nlen):
            env = 1.0
            if i < attack:
                env = i / attack
            elif i > nlen - release:
                env = (nlen - i) / release
            if use_tri:
                s = (2.0 / math.pi) * math.asin(math.sin(phase))
            else:
                s = 0.82 * math.sin(phase) + 0.18 * math.sin(phase * 2.0)
            buf[i0 + i] += s * amp * env
            phase += phase_inc

    peak = max((abs(x) for x in buf), default=1.0)
    gain = 0.72 / max(peak, 0.05)
    fade = min(int(0.6 * SR), total // 6)
    tmp_wav = out_ogg.with_suffix(".tmp.wav")
    with wave.open(str(tmp_wav), "wb") as wf:
        wf.setnchannels(1)
        wf.setsampwidth(2)
        wf.setframerate(SR)
        samples = bytearray()
        for i, v in enumerate(buf):
            f = 1.0
            if i > total - fade:
                f = (total - i) / fade
            val = max(-1.0, min(1.0, v * gain * f))
            samples.extend(struct.pack("<h", int(val * 32767)))
        wf.writeframes(samples)

    subprocess.run(
        ["ffmpeg", "-y", "-loglevel", "error", "-i", str(tmp_wav), "-c:a", "libvorbis", "-q:a", "2", str(out_ogg)],
        check=True,
    )
    tmp_wav.unlink(missing_ok=True)


def write_sfx(name: str, duration: float, fn) -> None:
    total = int(duration * SR)
    path = OUT_SFX / f"{name}.wav"
    with wave.open(str(path), "wb") as wf:
        wf.setnchannels(1)
        wf.setsampwidth(2)
        wf.setframerate(SR)
        data = bytearray()
        for i in range(total):
            t = i / SR
            val = max(-1.0, min(1.0, fn(t, duration)))
            data.extend(struct.pack("<h", int(val * 32767)))
        wf.writeframes(data)


def generate_sfx() -> None:
    OUT_SFX.mkdir(parents=True, exist_ok=True)
    write_sfx("click", 0.06, lambda t, d: 0.25 * math.sin(2 * math.pi * 880 * t) * (1 - t / d))
    write_sfx("door", 0.22, lambda t, d: 0.24 * math.sin(2 * math.pi * (420 - 160 * t / d) * t) * (1 - t / d))
    write_sfx("hit", 0.16, lambda t, d: 0.35 * math.sin(2 * math.pi * (240 - 160 * t / d) * t) * math.exp(-t * 14))
    write_sfx("ball", 0.28, lambda t, d: 0.24 * math.sin(2 * math.pi * (520 + 260 * math.sin(t * 18)) * t) * (1 - t / d))
    write_sfx("heal", 0.55, lambda t, d: 0.24 * math.sin(2 * math.pi * (523 if t < 0.13 else 659 if t < 0.26 else 784 if t < 0.39 else 1046) * t) * (1 - t / d))
    write_sfx("caught", 0.65, lambda t, d: 0.26 * math.sin(2 * math.pi * (587 if t < 0.15 else 740 if t < 0.30 else 880 if t < 0.45 else 1175) * t) * (1 - t / d))
    write_sfx("level_up", 0.50, lambda t, d: 0.24 * math.sin(2 * math.pi * (440 + 440 * (t / d)) * t) * (1 - t / d))
    write_sfx("mega", 0.70, lambda t, d: 0.26 * (math.sin(2 * math.pi * (220 + 520 * (t / d)) * t) + 0.4 * math.sin(2 * math.pi * (330 + 660 * (t / d)) * t)) * (1 - t / d))
    write_sfx("jump", 0.14, lambda t, d: 0.24 * math.sin(2 * math.pi * (340 + 380 * (t / d)) * t) * (1 - t / d))
    write_sfx("faint", 0.42, lambda t, d: 0.28 * math.sin(2 * math.pi * (380 - 280 * (t / d)) * t) * (1 - t / d))
    write_sfx("switch", 0.18, lambda t, d: 0.22 * math.sin(2 * math.pi * (520 + 180 * math.sin(t * 28)) * t) * (1 - t / d))
    write_sfx("badge", 0.85, lambda t, d: 0.26 * math.sin(2 * math.pi * (523 if t < 0.18 else 659 if t < 0.36 else 784 if t < 0.54 else 1046) * t) * (1 - t / d * 0.7))
    write_sfx("surf", 0.30, lambda t, d: 0.20 * math.sin(2 * math.pi * (280 + 120 * math.sin(t * 22)) * t) * (1 - t / d))
    # Authentic interaction & battle feedback SFX
    write_sfx("bump", 0.11, lambda t, d: 0.30 * math.sin(2 * math.pi * (120 - 55 * t / d) * t) * math.exp(-t * 24))
    write_sfx("grass", 0.10, lambda t, d: 0.14 * math.sin(2 * math.pi * (950 + 420 * math.sin(t * 140)) * t) * math.exp(-t * 22))
    write_sfx("exclamation", 0.24, lambda t, d: 0.28 * math.sin(2 * math.pi * (784 if t < 0.09 else 1175) * t) * (1 - t / d * 0.6))
    write_sfx("wobble", 0.16, lambda t, d: 0.24 * math.sin(2 * math.pi * (320 + 180 * math.sin(t * 30)) * t) * (1 - t / d))
    write_sfx("blip", 0.045, lambda t, d: 0.18 * math.sin(2 * math.pi * 1040 * t) * (1 - t / d))
    write_sfx("super_effective", 0.24, lambda t, d: 0.38 * (math.sin(2 * math.pi * (190 - 110 * t / d) * t) + 0.5 * math.sin(2 * math.pi * (520 - 260 * t / d) * t)) * math.exp(-t * 9))
    write_sfx("not_effective", 0.16, lambda t, d: 0.26 * math.sin(2 * math.pi * (140 - 40 * t / d) * t) * math.exp(-t * 15))
    write_sfx("stat_up", 0.34, lambda t, d: 0.22 * math.sin(2 * math.pi * (420 + 620 * (t / d)) * t) * (1 - t / d * 0.4))
    write_sfx("stat_down", 0.34, lambda t, d: 0.22 * math.sin(2 * math.pi * (780 - 460 * (t / d)) * t) * (1 - t / d * 0.4))
    write_sfx("battle_start", 0.45, lambda t, d: 0.26 * (math.sin(2 * math.pi * (280 + 520 * (t / d)) * t) + 0.35 * math.sin(2 * math.pi * (140 + 260 * (t / d)) * t)) * (1 - t / d * 0.5))
    write_sfx("cut", 0.22, lambda t, d: 0.28 * math.sin(2 * math.pi * (920 - 680 * (t / d)) * t) * math.exp(-t * 10))
    write_sfx("fly", 0.42, lambda t, d: 0.22 * math.sin(2 * math.pi * (300 + 520 * math.sin(math.pi * t / d)) * t) * (1 - t / d * 0.4))
    write_sfx("exp", 0.12, lambda t, d: 0.18 * math.sin(2 * math.pi * (620 + 360 * (t / d)) * t) * (1 - t / d))
    write_sfx("flee", 0.26, lambda t, d: 0.22 * math.sin(2 * math.pi * (640 - 380 * (t / d)) * t) * (1 - t / d))
    write_sfx("shiny", 0.58, lambda t, d: 0.24 * (math.sin(2 * math.pi * (1046 if t < 0.14 else 1318 if t < 0.28 else 1568 if t < 0.42 else 2093) * t)) * (1 - t / d * 0.5))
    write_sfx("sail", 0.65, lambda t, d: 0.24 * (math.sin(2 * math.pi * (196 if t < 0.28 else 247) * t) + 0.35 * math.sin(2 * math.pi * (392 if t < 0.28 else 494) * t)) * (1 - t / d * 0.45))


def export_pokemon_cries() -> int:
    """Converts authentic vendor Pokémon cries (.wav) to compact mono OGGs by speciesId."""
    if not CRIES_DIR.exists() or not SPECIES_JSON.exists():
        return 0
    OUT_CRIES.mkdir(parents=True, exist_ok=True)
    species = json.loads(SPECIES_JSON.read_text(encoding="utf-8"))
    wav_by_stem = {p.stem.lower(): p for p in CRIES_DIR.glob("*.wav")}

    tasks: list[tuple[Path, Path]] = []
    exported = 0
    for sp in species:
        dex_id = int(sp["speciesId"])
        out_ogg = OUT_CRIES / f"{dex_id}.ogg"
        if out_ogg.exists() and out_ogg.stat().st_size > 200:
            exported += 1
            continue
        const_stem = sp["constName"].removeprefix("SPECIES_").lower()
        clean_stem = re.sub(r"[^a-z0-9_]", "", const_stem)
        candidates = [
            const_stem,
            clean_stem,
            const_stem.replace("_", ""),
            const_stem.split("_")[0],
        ]
        src = None
        for c in candidates:
            if c in wav_by_stem:
                src = wav_by_stem[c]
                break
        if src is not None:
            tasks.append((src, out_ogg))

    def convert_one(pair: tuple[Path, Path]) -> bool:
        src, dst = pair
        r = subprocess.run(
            ["ffmpeg", "-y", "-loglevel", "error", "-i", str(src), "-ac", "1", "-ar", "22050", "-c:a", "libvorbis", "-q:a", "1", str(dst)],
            check=False,
        )
        return r.returncode == 0

    if tasks:
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as ex:
            for ok in ex.map(convert_one, tasks):
                if ok:
                    exported += 1
    return exported


def main() -> None:
    import sys
    if "--sfx-only" in sys.argv:
        generate_sfx()
        print("Generated SFX WAVs.")
        return
    OUT_MUSIC.mkdir(parents=True, exist_ok=True)
    needed: dict[str, tuple[str, float]] = {k: (mid, dur) for k, mid, dur in BATTLE_TRACKS}
    if MAPS_META.exists():
        metas = json.loads(MAPS_META.read_text(encoding="utf-8"))
        for md in metas.values():
            mus = md.get("music", "")
            if mus and mus not in needed:
                needed[mus] = (mus.lower() + ".mid", 32.0)

    manifest: dict[str, str] = {}
    for mus_const, (mid_name, dur) in sorted(needed.items()):
        key = mus_const.removeprefix("MUS_").lower()
        out = OUT_MUSIC / f"{key}.ogg"
        src = MIDI_DIR / mid_name
        if not src.exists():
            # Fallback to route101 if a map references a non-existent MIDI
            src = MIDI_DIR / "mus_route101.mid"
        if out.exists() and out.stat().st_size > 2048:
            manifest[mus_const] = key
            continue
        notes = parse_midi_notes(src, dur)
        if notes:
            render_notes_to_ogg(notes, out, dur)
            manifest[mus_const] = key
            print(f"  music {mus_const} -> {key}.ogg ({len(notes)} notes, {out.stat().st_size // 1024} KB)")
    MANIFEST_PATH.write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    generate_sfx()
    cries_count = export_pokemon_cries()
    print(f"Audio manifest written ({len(manifest)} tracks) + SFX + {cries_count} Pokémon cries exported.")


if __name__ == "__main__":
    main()
