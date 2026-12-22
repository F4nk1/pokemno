#!/usr/bin/env bash
set -euo pipefail

REPO_URL="https://github.com/ivaantxo/Pokeemerald-Base-Hispana.git"
PINNED_SHA="74c8121ffd01a27b349975693e18537dade38b34"

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET_DIR="$ROOT_DIR/vendor/Pokeemerald-Base-Hispana"

if [[ "${1:-}" == "--check" ]]; then
  if [[ ! -d "$TARGET_DIR/.git" ]]; then
    echo "ERROR: $TARGET_DIR is missing. Run ./tools/sync_vendor.sh" >&2
    exit 1
  fi
  CURRENT_SHA="$(git -C "$TARGET_DIR" rev-parse HEAD)"
  if [[ "$CURRENT_SHA" != "$PINNED_SHA" ]]; then
    echo "ERROR: vendor/Pokeemerald-Base-Hispana is at $CURRENT_SHA, expected $PINNED_SHA" >&2
    exit 1
  fi
  echo "OK: vendor/Pokeemerald-Base-Hispana matches pinned commit $PINNED_SHA"
  exit 0
fi

mkdir -p "$ROOT_DIR/vendor"

if [[ ! -d "$TARGET_DIR/.git" ]]; then
  echo "Cloning Pokeemerald-Base-Hispana into $TARGET_DIR..."
  git clone "$REPO_URL" "$TARGET_DIR"
fi

CURRENT_SHA="$(git -C "$TARGET_DIR" rev-parse HEAD 2>/dev/null || true)"
if [[ "$CURRENT_SHA" == "$PINNED_SHA" ]]; then
  echo "vendor/Pokeemerald-Base-Hispana already at pinned commit $PINNED_SHA."
  exit 0
fi

if ! git -C "$TARGET_DIR" cat-file -e "${PINNED_SHA}^{commit}" 2>/dev/null; then
  echo "Fetching pinned commit $PINNED_SHA..."
  git -C "$TARGET_DIR" fetch origin
fi

git -C "$TARGET_DIR" checkout --detach "$PINNED_SHA"
echo "Synced vendor/Pokeemerald-Base-Hispana to $PINNED_SHA."
