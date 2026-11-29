#!/usr/bin/env bash
set -euo pipefail

release=go-tui-v0.1.0
base_url="https://github.com/Al3xanderMakunin/vps-manager-tui/releases/download/$release"

case "$(uname -s)" in
  Linux) platform=linux ;;
  Darwin) platform=darwin ;;
  *) printf '%s\n' 'VPS Manager Go supports Linux and macOS.' >&2; exit 1 ;;
esac

case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) printf 'Unsupported architecture: %s\n' "$(uname -m)" >&2; exit 1 ;;
esac

if command -v sha256sum >/dev/null 2>&1; then
  checksum=(sha256sum -c)
else
  checksum=(shasum -a 256 -c)
fi

archive="vps-manager-tui_${platform}_${arch}.tar.gz"
bin_dir="$HOME/.local/bin"
mkdir -p "$bin_dir"
work_dir=$(mktemp -d "$bin_dir/.vps-manager-tui.XXXXXXXX")
trap 'rm -rf -- "$work_dir"' EXIT

curl -fsSL "$base_url/$archive" -o "$work_dir/$archive"
curl -fsSL "$base_url/checksums.txt" -o "$work_dir/checksums.txt"
(
  cd "$work_dir"
  awk -v archive="$archive" '
    $2 == archive { print; matches++ }
    END { if (matches != 1) exit 1 }
  ' checksums.txt > archive.sha256
  "${checksum[@]}" < archive.sha256
  tar -xzf "$archive" vps-manager-tui
)

chmod 0755 "$work_dir/vps-manager-tui"
mv -f "$work_dir/vps-manager-tui" "$bin_dir/vps-manager-tui"
rm -rf -- "$work_dir"
trap - EXIT
exec "$bin_dir/vps-manager-tui" "$@"
