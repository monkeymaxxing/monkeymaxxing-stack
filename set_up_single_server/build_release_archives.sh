#!/usr/bin/env bash
# Builds reproducible release archives of set-up-single-server for every
# supported laptop platform (macOS and Linux, amd64 and arm64), prints each
# archive's SHA-256, and writes the release's version, address and SHA-256s
# into one_server_software.set_up_single_server in the 1-server template's
# mmx_project_settings.yml, for the release commit.
#
#   ./build_release_archives.sh 0.10.0 /tmp/release
#
# The version must match stack_version in the 1-server template's
# monkeymaxxing_stack_checklist.yml. Run with GNU tar on Linux (or gtar on
# macOS) for deterministic file order and timestamps. This script does NOT
# write SHA256SUMS: the release workflow generates one unified SHA256SUMS
# covering both set-up-outside-services and set-up-single-server.
set -euo pipefail
version=${1:?give the version, such as 0.10.0}
output_directory=${2:?give the output directory}
source_directory=$(cd "$(dirname "$0")" && pwd)
template="$source_directory/../skills/monkeymaxxing-stack/one_server/systems_repository_template"
stack_version=$(sed -n 's/^stack_version: *"\?\([^"]*\)"\?$/\1/p' "$template/monkeymaxxing_stack_checklist.yml")
[ "$version" = "$stack_version" ] || {
  printf 'build_release_archives.sh: the version is %s, but stack_version in the 1-server template'"'"'s monkeymaxxing_stack_checklist.yml is %s; give that version, or change stack_version first. Nothing was built.\n' "$version" "$stack_version" >&2
  exit 1
}

tar_bin=tar
if ! tar --version 2>/dev/null | grep -q 'GNU tar'; then
  if command -v gtar >/dev/null 2>&1; then
    tar_bin=gtar
  else
    printf 'build_release_archives.sh: GNU tar (tar or gtar) is required for reproducible archives.\n' >&2
    exit 1
  fi
fi

sha_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d ' ' -f 1
  else
    shasum -a 256 "$1" | cut -d ' ' -f 1
  fi
}

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
mkdir -p "$output_directory"

platforms=(
  "linux amd64 linux-amd64"
  "linux arm64 linux-arm64"
  "darwin amd64 macos-amd64"
  "darwin arm64 macos-arm64"
)

for entry in "${platforms[@]}"; do
  read -r goos goarch label <<< "$entry"
  name="set-up-single-server-$version-$label"
  mkdir -p "$work/$name"
  (
    cd "$source_directory"
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" GOFLAGS=-mod=readonly \
      go build -trimpath -buildvcs=false -ldflags "-s -w -buildid= -X main.version=$version" \
      -o "$work/$name/set-up-single-server" .
  )
  cp "$source_directory/../LICENSE" "$work/$name/LICENSE"
  chmod 0755 "$work/$name/set-up-single-server"
  chmod 0644 "$work/$name/LICENSE"
  chmod 0755 "$work/$name"
  "$tar_bin" --sort=name --mtime='2026-01-01 00:00:00Z' --owner=0 --group=0 --numeric-owner \
    -C "$work" -cf - "$name" | gzip -n -9 > "$output_directory/$name.tar.gz"
done

sha_linux_amd64=$(sha_of "$output_directory/set-up-single-server-$version-linux-amd64.tar.gz")
sha_linux_arm64=$(sha_of "$output_directory/set-up-single-server-$version-linux-arm64.tar.gz")
sha_macos_amd64=$(sha_of "$output_directory/set-up-single-server-$version-macos-amd64.tar.gz")
sha_macos_arm64=$(sha_of "$output_directory/set-up-single-server-$version-macos-arm64.tar.gz")

printf '%s  %s\n' \
  "$sha_linux_amd64" "set-up-single-server-$version-linux-amd64.tar.gz" \
  "$sha_linux_arm64" "set-up-single-server-$version-linux-arm64.tar.gz" \
  "$sha_macos_amd64" "set-up-single-server-$version-macos-amd64.tar.gz" \
  "$sha_macos_arm64" "set-up-single-server-$version-macos-arm64.tar.gz"

VERSION="$version" \
SHA_LINUX_AMD64="$sha_linux_amd64" \
SHA_LINUX_ARM64="$sha_linux_arm64" \
SHA_MACOS_AMD64="$sha_macos_amd64" \
SHA_MACOS_ARM64="$sha_macos_arm64" \
python3 -I - "$template/mmx_project_settings.yml" <<'PYTHON'
import os, re, sys
path = sys.argv[1]
text = open(path, encoding='utf-8').read()
block = re.search(
    r'^    set_up_single_server:\n'
    r'      version: "([^"]*)"\n'
    r'      download_url: (\S+)\n'
    r'      sha256: "[0-9a-f]{64}"\n'
    r'      laptop_archive_sha256:\n'
    r'        linux-amd64: "[0-9a-f]{64}"\n'
    r'        linux-arm64: "[0-9a-f]{64}"\n'
    r'        macos-amd64: "[0-9a-f]{64}"\n'
    r'        macos-arm64: "[0-9a-f]{64}"\n',
    text, re.M,
)
if not block:
    sys.exit(f'build_release_archives.sh: {path} has no one_server_software.set_up_single_server block with expected keys; the pin is unchanged.')
version = os.environ['VERSION']
pin = (
    f'    set_up_single_server:\n'
    f'      version: "{version}"\n'
    f'      download_url: {block[2].replace(block[1], version)}\n'
    f'      sha256: "{os.environ["SHA_LINUX_AMD64"]}"\n'
    f'      laptop_archive_sha256:\n'
    f'        linux-amd64: "{os.environ["SHA_LINUX_AMD64"]}"\n'
    f'        linux-arm64: "{os.environ["SHA_LINUX_ARM64"]}"\n'
    f'        macos-amd64: "{os.environ["SHA_MACOS_AMD64"]}"\n'
    f'        macos-arm64: "{os.environ["SHA_MACOS_ARM64"]}"\n'
)
open(path, 'w', encoding='utf-8').write(text[:block.start()] + pin + text[block.end():])
print(f'one_server_software.set_up_single_server now pins {version}.')
PYTHON
