"""Unified CLI for the PokeMNO data extraction, asset export, and verification pipeline."""
from __future__ import annotations

import argparse
import json
from typing import Any

from .exporters import export_audio, export_resource_pack, export_world_assets
from .extractors import (
    extract_trainers,
    parse_abilities,
    parse_experience_tables,
    parse_items,
    parse_level_up_learnsets,
    parse_mega_forms,
    parse_moves,
    parse_natures,
    parse_species,
    parse_teachable_learnsets,
    parse_types,
    parse_wild_encounters,
)
from .paths import BACKEND_DATA, REPO
from .verify import run_verify


def run_extract_catalog() -> None:
    if not REPO.exists():
        raise SystemExit(f"Missing Base Hispana repo at {REPO}")
    BACKEND_DATA.mkdir(parents=True, exist_ok=True)

    types_data = parse_types()
    abilities_data = parse_abilities()
    moves_data = parse_moves()
    items_data = parse_items()
    natures_data = parse_natures()
    exp_tables = parse_experience_tables()
    mega_tables = parse_mega_forms()
    learnsets = parse_level_up_learnsets()
    species_data = parse_species(mega_tables, learnsets)
    wild_data = parse_wild_encounters(species_data)
    teachable_data = parse_teachable_learnsets(species_data, items_data, moves_data)

    def write_pretty(filename: str, payload: Any) -> None:
        (BACKEND_DATA / filename).write_text(
            json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )

    write_pretty("types_es.json", types_data)
    write_pretty("abilities_es.json", abilities_data)
    write_pretty("moves_es.json", moves_data)
    write_pretty("items_es.json", items_data)
    write_pretty("natures_es.json", natures_data)
    write_pretty("experience_tables.json", exp_tables)
    write_pretty("species_es.json", species_data)
    write_pretty("wild_encounters_es.json", wild_data)
    write_pretty("teachable_learnsets.json", teachable_data)

    mega_count = sum(1 for s in species_data if s["megaEvolutions"])
    reg_count = sum(len(s.get("regionalForms", [])) for s in species_data)
    gen9_count = sum(1 for s in species_data if s["generation"] == 9)
    empty_desc = sum(1 for m in moves_data.values() if not m["description"])
    print(
        f"Compiled from Pokeemerald-Base-Hispana (cpp -P):\n"
        f"  types={len(types_data['names'])}, abilities={len(abilities_data)}, "
        f"moves={len(moves_data)} (empty_desc={empty_desc}), items={len(items_data)}\n"
        f"  natures={len(natures_data)}, exp_curves={len(exp_tables)}, wild_maps={len(wild_data)}\n"
        f"  teachable_tms={len(teachable_data['tms'])}, teachable_species={len(teachable_data['species'])}\n"
        f"  species={len(species_data)}/1025 (gen9={gen9_count}, withMegas={mega_count}, regionalForms={reg_count})"
    )


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="pokemno-pipeline", description="PokeMNO data & asset pipeline")
    sub = parser.add_subparsers(dest="command", required=True)

    p_ext = sub.add_parser("extract", help="Extract Spanish game data JSONs from Base Hispana")
    p_ext.add_argument("--catalog-only", action="store_true", help="Extract only core catalog JSONs")
    p_ext.add_argument("--trainers-only", action="store_true", help="Extract only trainers_es.json")

    p_assets = sub.add_parser("assets", help="Export sprites, world maps, UI icons, and audio")
    p_assets.add_argument("--pack-only", action="store_true", help="Export only Pokémon sprite resource pack")
    p_assets.add_argument("--world-only", action="store_true", help="Export only Hoenn world maps & UI assets")
    p_assets.add_argument("--avatars-fx-only", action="store_true", help="Export only avatars and field FX")
    p_assets.add_argument("--audio-only", action="store_true", help="Export only OGG music, SFX WAVs, and cries")
    p_assets.add_argument("--sfx-only", action="store_true", help="Generate only SFX WAVs")

    p_ver = sub.add_parser("verify", help="Verify backend/data and client/assets/pack integrity")
    p_ver.add_argument(
        "--backend-only",
        action="store_true",
        help="Validate only backend/data/*.json without requiring client/assets/pack/",
    )
    return parser


def main(argv: list[str] | None = None) -> None:
    args = build_parser().parse_args(argv)
    if args.command == "extract":
        if args.trainers_only:
            extract_trainers()
        elif args.catalog_only:
            run_extract_catalog()
        else:
            run_extract_catalog()
            extract_trainers()
    elif args.command == "assets":
        if args.pack_only:
            export_resource_pack()
        elif args.world_only or args.avatars_fx_only:
            export_world_assets(avatars_fx_only=args.avatars_fx_only)
        elif args.audio_only or args.sfx_only:
            export_audio(sfx_only=args.sfx_only)
        else:
            export_resource_pack()
            export_world_assets()
            export_audio()
    elif args.command == "verify":
        run_verify(backend_only=args.backend_only)


if __name__ == "__main__":
    main()
