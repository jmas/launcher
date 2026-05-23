#!/usr/bin/env bash
# Shared helpers for launcher install scripts (bash 3.2+).
set -euo pipefail

launcher_root() {
  local here
  here="$(cd "$(dirname "${BASH_SOURCE[1]}")/.." && pwd)"
  echo "$here"
}

has_cmd() {
  command -v "$1" >/dev/null 2>&1
}

os_name() {
  uname -s
}

linux_pkg_mgr() {
  if has_cmd apt-get; then
    echo apt
  elif has_cmd dnf; then
    echo dnf
  elif has_cmd pacman; then
    echo pacman
  elif has_cmd zypper; then
    echo zypper
  else
    echo unknown
  fi
}

run_as_root() {
  if [[ "$(id -u)" -eq 0 ]]; then
    "$@"
  elif has_cmd sudo; then
    sudo "$@"
  else
    echo "Need root privileges: $*" >&2
    return 1
  fi
}

note() {
  echo "==> $*"
}

warn() {
  echo "WARNING: $*" >&2
}

skip_if_present() {
  local label="$1"
  shift
  local c
  for c in "$@"; do
    if has_cmd "$c"; then
      note "$label already installed ($c)"
      return 0
    fi
  done
  return 1
}

go_version_ok() {
  if ! has_cmd go; then
    return 1
  fi
  local ver major minor
  ver="$(go env GOVERSION 2>/dev/null || go version | awk '{print $3}')"
  ver="${ver#go}"
  major="${ver%%.*}"
  minor="${ver#*.}"
  minor="${minor%%.*}"
  [[ "$major" -ge 1 && "$minor" -ge 21 ]]
}

install_go_linux_apt() {
  note "Installing Go (golang-go)…"
  run_as_root apt-get update
  run_as_root apt-get install -y golang-go
}

install_go_linux_dnf() {
  note "Installing Go (golang)…"
  run_as_root dnf install -y golang
}

install_go_linux_pacman() {
  note "Installing Go…"
  run_as_root pacman -S --needed --noconfirm go
}

install_go_darwin() {
  if ! has_cmd brew; then
    echo "Install Homebrew from https://brew.sh then re-run this script." >&2
    return 1
  fi
  note "Installing Go (Homebrew)…"
  brew install go
}

install_go() {
  if go_version_ok; then
    note "Go OK: $(go version)"
    return 0
  fi
  case "$(os_name)" in
    Linux)
      case "$(linux_pkg_mgr)" in
        apt) install_go_linux_apt ;;
        dnf) install_go_linux_dnf ;;
        pacman) install_go_linux_pacman ;;
        *)
          echo "Install Go 1.21+ manually: https://go.dev/dl/" >&2
          return 1
          ;;
      esac
      ;;
    Darwin) install_go_darwin ;;
    *)
      echo "Unsupported OS for automatic Go install: $(os_name)" >&2
      return 1
      ;;
  esac
  if ! go_version_ok; then
    warn "Go is installed but may be too old for this project (need 1.21+). Install from https://go.dev/dl/"
    return 1
  fi
  note "Go OK: $(go version)"
}

install_linux_build_libs_apt() {
  note "Installing build tools and Raylib/CGO libraries (apt)…"
  run_as_root apt-get update
  run_as_root apt-get install -y \
    build-essential pkg-config \
    libgl1-mesa-dev libx11-dev libxrandr-dev libxi-dev libxcursor-dev \
    libxinerama-dev libxxf86vm-dev libwayland-dev libxkbcommon-dev
}

install_linux_build_libs_dnf() {
  note "Installing build tools and Raylib/CGO libraries (dnf)…"
  run_as_root dnf install -y \
    gcc gcc-c++ make pkgconfig \
    mesa-libGL-devel libX11-devel libXrandr-devel libXi-devel libXcursor-devel \
    libXinerama-devel libXxf86vm-devel wayland-devel libxkbcommon-devel
}

install_linux_build_libs_pacman() {
  note "Installing build tools and Raylib/CGO libraries (pacman)…"
  run_as_root pacman -S --needed --noconfirm \
    base-devel pkgconf mesa libx11 libxrandr libxi libxcursor libxinerama libxxf86vm
}

install_linux_build_libs() {
  case "$(linux_pkg_mgr)" in
    apt) install_linux_build_libs_apt ;;
    dnf) install_linux_build_libs_dnf ;;
    pacman) install_linux_build_libs_pacman ;;
    *)
      warn "Unknown package manager — install gcc, pkg-config, and OpenGL/X11 dev headers manually."
      return 1
      ;;
  esac
}

ensure_xcode_clt() {
  if xcode-select -p >/dev/null 2>&1; then
    return 0
  fi
  note "Xcode Command Line Tools required for CGO (clang)…"
  xcode-select --install || true
  echo "Complete the Xcode CLT dialog, then re-run this script." >&2
  return 1
}

install_build_deps() {
  case "$(os_name)" in
    Linux) install_linux_build_libs ;;
    Darwin) ensure_xcode_clt ;;
    *)
      warn "Unsupported OS: $(os_name)"
      return 1
      ;;
  esac
  install_go
}

install_pkg() {
  local label="$1"
  shift
  local pkgs=("$@")
  case "$(os_name)" in
    Linux)
      case "$(linux_pkg_mgr)" in
        apt)
          note "Installing $label (apt)…"
          run_as_root apt-get update
          run_as_root apt-get install -y "${pkgs[@]}"
          ;;
        dnf)
          note "Installing $label (dnf)…"
          run_as_root dnf install -y "${pkgs[@]}"
          ;;
        pacman)
          note "Installing $label (pacman)…"
          run_as_root pacman -S --needed --noconfirm "${pkgs[@]}"
          ;;
        zypper)
          note "Installing $label (zypper)…"
          run_as_root zypper install -y "${pkgs[@]}"
          ;;
        *)
          warn "Cannot auto-install $label on this Linux distro."
          return 1
          ;;
      esac
      ;;
    Darwin)
      if ! has_cmd brew; then
        echo "Install Homebrew from https://brew.sh to install $label." >&2
        return 1
      fi
      note "Installing $label (Homebrew)…"
      brew install "${pkgs[@]}"
      ;;
    *)
      warn "Unsupported OS for package install: $(os_name)"
      return 1
      ;;
  esac
}

install_yt_dlp() {
  if skip_if_present "yt-dlp" yt-dlp youtube-dl; then
    return 0
  fi
  case "$(os_name)" in
    Darwin)
      install_pkg yt-dlp yt-dlp || brew install yt-dlp
      ;;
    Linux)
      case "$(linux_pkg_mgr)" in
        apt)
          if install_pkg yt-dlp yt-dlp 2>/dev/null; then
            return 0
          fi
          ;;
        pacman)
          install_pkg yt-dlp yt-dlp && return 0
          ;;
      esac
      if has_cmd pip3; then
        note "Installing yt-dlp via pip3…"
        pip3 install --user yt-dlp
        return 0
      fi
      if has_cmd pip; then
        note "Installing yt-dlp via pip…"
        pip install --user yt-dlp
        return 0
      fi
      install_pkg yt-dlp python3-pip && pip3 install --user yt-dlp
      ;;
    *)
      warn "Install yt-dlp manually: https://github.com/yt-dlp/yt-dlp#installation"
      return 1
      ;;
  esac
}

install_mpv() {
  if skip_if_present "mpv" mpv; then
    return 0
  fi
  case "$(os_name)" in
    Linux)
      case "$(linux_pkg_mgr)" in
        apt) install_pkg mpv mpv ;;
        dnf) install_pkg mpv mpv ;;
        pacman) install_pkg mpv mpv ;;
        *) install_pkg mpv mpv ;;
      esac
      ;;
    Darwin) install_pkg mpv mpv ;;
  esac
}

install_utils() {
  case "$(os_name)" in
    Linux)
      case "$(linux_pkg_mgr)" in
        apt)
          install_pkg "utilities" curl wget python3 python3-pip jq
          ;;
        dnf)
          install_pkg "utilities" curl wget python3 python3-pip jq
          ;;
        pacman)
          install_pkg "utilities" curl wget python jq
          ;;
        *)
          install_pkg "utilities" curl wget python3 jq
          ;;
      esac
      ;;
    Darwin)
      if ! has_cmd curl; then
        install_pkg curl curl
      else
        note "curl OK"
      fi
      if ! has_cmd python3; then
        install_pkg python3 python3
      else
        note "python3 OK"
      fi
      if ! has_cmd jq; then
        install_pkg jq jq || warn "jq optional — python3 can parse JSON in runners"
      else
        note "jq OK"
      fi
      ;;
  esac
}

install_retroarch_linux() {
  case "$(linux_pkg_mgr)" in
    apt) install_pkg "RetroArch" retroarch libretro-fceumm ;;
    dnf) install_pkg "RetroArch" retroarch libretro-fceumm ;;
    pacman) install_pkg "RetroArch" retroarch libretro-fceumm ;;
    *)
      echo "Install retroarch and libretro-fceumm with your package manager." >&2
      return 1
      ;;
  esac
}

install_retroarch_darwin() {
  if [[ -x "/Applications/RetroArch.app/Contents/MacOS/RetroArch" ]]; then
    note "RetroArch app OK"
    return 0
  fi
  if ! has_cmd brew; then
    echo "Install Homebrew, then: brew install --cask retroarch" >&2
    return 1
  fi
  note "Installing RetroArch (Homebrew cask)…"
  brew install --cask retroarch
}
