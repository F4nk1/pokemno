"""Modular C-preprocessor data extractor for vendor/Pokeemerald-Base-Hispana."""
from __future__ import annotations

from .catalog_parsers import (
    parse_abilities,
    parse_experience_tables,
    parse_item_effects,
    parse_items,
    parse_moves,
    parse_natures,
    parse_types,
)
from .cpp_parser import OUT, REPO, ROOT
from .species_parser import parse_level_up_learnsets, parse_mega_forms, parse_species
from .world_parsers import parse_teachable_learnsets, parse_wild_encounters

__all__ = [
    "OUT",
    "REPO",
    "ROOT",
    "parse_abilities",
    "parse_experience_tables",
    "parse_item_effects",
    "parse_items",
    "parse_level_up_learnsets",
    "parse_mega_forms",
    "parse_moves",
    "parse_natures",
    "parse_species",
    "parse_teachable_learnsets",
    "parse_types",
    "parse_wild_encounters",
]
