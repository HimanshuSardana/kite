#!/usr/bin/env bash
# Install the latest kite release on Linux or macOS.
#
#   curl -fsSL https://kite.himanshu.co/install.sh | bash
#
# Override the version or install directory with:
#   VERSION=v0.3.0 INSTALL_DIR="$HOME/bin" bash install.sh
set -euo pipefail

repo="HimanshuSardana/kite"
bin="kite"

say() { printf '%s\n' "$*"; }
die() { printf 'error: %s\n' "$*" >&2; exit 1; }

need() {
  command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

need curl
need tar
need uname

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$os" in
  linux|darwin) ;;
  *) die "unsupported OS: $os (use 'go install github.com/HimanshuSardana/kite@latest' or download a release)" ;;
esac

arch="$(uname -m)"
case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *) die "unsupported architecture: $arch (use 'go install github.com/HimanshuSardana/kite@latest')" ;;
esac

asset="kite-${os}-${arch}.tar.gz"
if [ -n "${VERSION:-}" ]; then
  base_url="https://github.com/${repo}/releases/download/${VERSION}"
else
  base_url="https://github.com/${repo}/releases/latest/download"
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

say "Downloading ${asset}..."
curl -fsSL --retry 3 -o "${tmp}/${asset}" "${base_url}/${asset}"

# Verify against the release checksums when both the file and a SHA-256 tool
# are available. A missing checksums asset is tolerated for older releases;
# a mismatch always aborts.
if curl -fsSL --retry 3 -o "${tmp}/checksums.txt" "${base_url}/checksums.txt" 2>/dev/null; then
  checksum="$(awk -v name="$asset" '{ n=$2; sub(/^\*/, "", n); sub(/^.*\//, "", n) } n == name { print $1; exit }' "${tmp}/checksums.txt")"
  if [ -n "$checksum" ]; then
    if command -v sha256sum >/dev/null 2>&1; then
      actual="$(sha256sum "${tmp}/${asset}" | awk '{print $1}')"
    elif command -v shasum >/dev/null 2>&1; then
      actual="$(shasum -a 256 "${tmp}/${asset}" | awk '{print $1}')"
    else
      actual=""
      say "Warning: no sha256sum or shasum found; skipping checksum verification." >&2
    fi
    if [ -n "$actual" ] && [ "$actual" != "$checksum" ]; then
      die "checksum mismatch for ${asset} (expected ${checksum}, got ${actual})"
    fi
  fi
else
  say "Warning: release checksums.txt not found; skipping checksum verification." >&2
fi

tar -xzf "${tmp}/${asset}" -C "$tmp"
[ -f "${tmp}/${bin}" ] || die "archive did not contain a ${bin} binary"
chmod +x "${tmp}/${bin}"

if [ -n "${INSTALL_DIR:-}" ]; then
  install_dir="$INSTALL_DIR"
elif [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
  install_dir="/usr/local/bin"
else
  install_dir="${HOME}/.local/bin"
fi

mkdir -p "$install_dir" || die "could not create ${install_dir}"
cp "${tmp}/${bin}" "${install_dir}/${bin}"
chmod 755 "${install_dir}/${bin}"

say "Installed ${bin} to ${install_dir}/${bin}"

case ":${PATH}:" in
  *":${install_dir}:"*) ;;
  *)
    say "Note: ${install_dir} is not on your PATH. Add it with:"
    say "  export PATH=\"${install_dir}:\$PATH\""
    ;;
esac

"${install_dir}/${bin}" version 2>/dev/null || true
