#!/usr/bin/env bash
# Writes dist/update.json, which tells an installed Wayfare that there is a new
# version, and signs the files that it may download. The app takes no file
# without this signature (internal/core/updates/update.key.pub is the other half
# of the key). The release notes go in it too, for the app to show.
#
# Usage:
#   UPDATE_KEY="$(cat update.key)" .github/scripts/update.sh v1.2.0
#
# The files of that release are in dist/. Only those that the app can replace
# itself with are listed: a .deb and an .rpm are installed by the system.
set -euo pipefail

cd "$(dirname "$0")/../.."

if [[ $# -ne 1 ]]; then
    echo "usage: UPDATE_KEY=... $0 <tag>" >&2
    exit 2
fi
if [[ -z ${UPDATE_KEY:-} ]]; then
    echo "UPDATE_KEY is empty: without the private key, no installed app would take this release" >&2
    exit 1
fi

tag=$1
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(umask 077 && printf '%s\n' "$UPDATE_KEY" >"$work/update.key")

wails3 updater manifest \
    -version "${tag#v}" \
    -key "$work/update.key" \
    -url-prefix "https://github.com/aquilox-hq/wayfare/releases/download/$tag/" \
    -notes-file .github/release-notes.md \
    -output dist/update.json \
    "dist/wayfare-$tag-macos-arm64.zip" \
    "dist/wayfare-$tag-windows-x64.zip" \
    "dist/wayfare-$tag-linux-x86_64.AppImage"

# the key that the app holds has to accept what was signed
wails3 updater verify -manifest dist/update.json -publickey internal/core/updates/update.key.pub
