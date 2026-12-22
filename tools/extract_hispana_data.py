#!/usr/bin/env python3
"""Data-driven compiler extracting 100% authentic Spanish Pokémon Gen 1–9 + Mega + Hoenn data
directly from vendor/Pokeemerald-Base-Hispana into backend/data/*.json using the real C
preprocessor (`cpp -P`) so ZERO species, ZERO moves, ZERO ternaries, and ZERO shared strings
are dropped.
"""
from __future__ import annotations

import json
import sys
from pathlib import Path
from typing import Any

_TOOLS_DIR = str(Path(__file__).resolve().parent)
if _TOOLS_DIR not in sys.path:
    sys.path.insert(0, _TOOLS_DIR)

from hispana_extract import (  # noqa: E402
    OUT,
    REPO,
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


def main() -> None:
    if not REPO.exists():
        raise SystemExit(f"Missing Base Hispana repo at {REPO}")
    OUT.mkdir(parents=True, exist_ok=True)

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
        (OUT / filename).write_text(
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


if __name__ == "__main__":
    main()
