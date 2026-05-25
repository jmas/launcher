#!/usr/bin/env bash
# Clone or update demo menu JSON from https://github.com/jmas/launcher-content into content/
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONTENT_DIR="$ROOT/content"
REPO_URL="${LAUNCHER_CONTENT_REPO:-https://github.com/jmas/launcher-content.git}"
BRANCH="${LAUNCHER_CONTENT_BRANCH:-main}"

if ! command -v git >/dev/null 2>&1; then
  echo "error: git is required to fetch content" >&2
  exit 1
fi

if [[ -d "$CONTENT_DIR/.git" ]]; then
  echo "Updating content in $CONTENT_DIR …"
  git -C "$CONTENT_DIR" remote set-url origin "$REPO_URL"
  git -C "$CONTENT_DIR" fetch --depth 1 origin "$BRANCH"
  git -C "$CONTENT_DIR" checkout -B "$BRANCH" "origin/$BRANCH"
elif [[ ! -e "$CONTENT_DIR" ]] || [[ -z "$(find "$CONTENT_DIR" -mindepth 1 -maxdepth 1 ! -name '.git' -print -quit 2>/dev/null)" ]]; then
  echo "Cloning $REPO_URL into $CONTENT_DIR …"
  rm -rf "$CONTENT_DIR"
  git clone --depth 1 --branch "$BRANCH" "$REPO_URL" "$CONTENT_DIR"
else
  echo "error: $CONTENT_DIR exists but is not a clone of launcher-content." >&2
  echo "Move or remove it, then run: ./scripts/fetch-content.sh" >&2
  exit 1
fi

if [[ ! -f "$CONTENT_DIR/menu.json" ]]; then
  echo "error: $CONTENT_DIR/menu.json missing after fetch" >&2
  exit 1
fi

echo "Content ready: $CONTENT_DIR/menu.json"
