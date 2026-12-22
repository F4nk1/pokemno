#!/usr/bin/env python3
"""Thin wrapper invoking `pokemno_pipeline assets --pack-only`."""
from __future__ import annotations

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from pokemno_pipeline.cli import main  # noqa: E402

if __name__ == "__main__":
    main(["assets", "--pack-only", *sys.argv[1:]])
