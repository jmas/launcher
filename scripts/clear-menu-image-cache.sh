#!/usr/bin/env bash
# Remove prepared menu icon and background disk caches (src/icon_cache.go, src/bg_cache.go).
set -euo pipefail

default_user_cache_dir() {
  case "$(uname -s)" in
    Darwin) printf '%s\n' "${HOME}/Library/Caches" ;;
    *)
      if [[ -n "${XDG_CACHE_HOME:-}" ]]; then
        printf '%s\n' "$XDG_CACHE_HOME"
      else
        printf '%s\n' "${HOME}/.cache"
      fi
      ;;
  esac
}

# Print icon cache directory candidates (one per line), matching launcher resolution.
icon_cache_dirs() {
  if [[ -n "${LAUNCHER_ICON_CACHE_DIR:-}" ]]; then
    printf '%s\n' "$LAUNCHER_ICON_CACHE_DIR"
    return
  fi
  if [[ -n "${LAUNCHER_CACHE_DIR:-}" ]]; then
    printf '%s\n' "${LAUNCHER_CACHE_DIR}/menu-icons"
    return
  fi
  local user_base tmp
  user_base="$(default_user_cache_dir)"
  printf '%s\n' "${user_base}/launcher/menu-icons"
  tmp="${TMPDIR:-/tmp}"
  tmp="${tmp%/}"
  printf '%s\n' "${tmp}/launcher/menu-icons"
}

# Print background cache directory candidates (one per line), matching launcher resolution.
bg_cache_dirs() {
  if [[ -n "${LAUNCHER_BG_CACHE_DIR:-}" ]]; then
    printf '%s\n' "$LAUNCHER_BG_CACHE_DIR"
    return
  fi
  if [[ -n "${LAUNCHER_CACHE_DIR:-}" ]]; then
    printf '%s\n' "${LAUNCHER_CACHE_DIR}/menu-backdrops"
    return
  fi
  local user_base tmp
  user_base="$(default_user_cache_dir)"
  printf '%s\n' "${user_base}/launcher/menu-backdrops"
  tmp="${TMPDIR:-/tmp}"
  tmp="${tmp%/}"
  printf '%s\n' "${tmp}/launcher/menu-backdrops"
}

unique_lines() {
  awk '!seen[$0]++'
}

clear_cache_dir() {
  local dir="$1"
  if [[ ! -d "$dir" ]]; then
    echo "  skip (not found): $dir"
    return 0
  fi
  local count=0 f
  shopt -s nullglob
  for f in "$dir"/*; do
    rm -rf "$f"
    count=$((count + 1))
  done
  echo "  cleared $count file(s): $dir"
}

echo "Clearing menu icon caches…"
while IFS= read -r dir; do
  clear_cache_dir "$dir"
done < <(icon_cache_dirs | unique_lines)

echo "Clearing menu background caches…"
while IFS= read -r dir; do
  clear_cache_dir "$dir"
done < <(bg_cache_dirs | unique_lines)

echo "Done."
