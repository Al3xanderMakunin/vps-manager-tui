#!/usr/bin/env bash
set -euo pipefail

releases_url="https://github.com/Al3xanderMakunin/vps-manager-tui/releases"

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
release=${VPS_MANAGER_GO_RELEASE:-}
if [[ -z "$release" ]]; then
  release_url=$(curl -fsSL -o /dev/null -w '%{url_effective}' "$releases_url/latest")
  if [[ "$release_url" != "$releases_url/tag/"* ]]; then
    printf '%s\n' 'Could not resolve the latest VPS Manager release.' >&2
    exit 1
  fi
  release=${release_url#"$releases_url/tag/"}
fi
base_url="$releases_url/download/$release"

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
