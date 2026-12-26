#!/usr/bin/env bash
# The app's version is decided in one place, build/config.yml, which the
# About screen reads (frontend/vite.config.ts). The installers' tools read
# their own files under build/, so each of those holds a copy. This script
# writes every copy, and checks that they agree.
#
# Usage:
#   .github/scripts/version.sh set 1.2.0-beta.1   set the version everywhere
#   .github/scripts/version.sh check [tag]        check every copy, and that a
#                                                 tag is "v" + the version
#
# The copies are written here, not by `wails3 update build-assets`: that
# command also rewrites the Linux desktop file, the package's licence and the
# Windows manifest, and adds an iOS folder.
#
# Each system takes the version in its own form:
#   full      config.yml, Linux files, Windows text fields     1.2.0-beta.1
#   numbers   macOS bundle (integers only)                      1.2.0
#   windows   Windows fixed version, manifests (four numbers)   1.2.0.0
set -euo pipefail

cd "$(dirname "$0")/../.."

# Every copy: its file, its form, and a Perl pattern for the text just before
# the version. The version runs from there to the next quote or "<".
places=(
    'build/config.yml|full|^  version: "'
    'build/linux/nfpm/nfpm.yaml|full|^version: "'
    'build/linux/com.aquilox.wayfare.metainfo.xml|full|<release version="'
    'build/darwin/Info.plist|numbers|<key>CFBundleShortVersionString</key>\s*<string>'
    'build/darwin/Info.plist|numbers|<key>CFBundleVersion</key>\s*<string>'
    'build/darwin/Info.dev.plist|numbers|<key>CFBundleShortVersionString</key>\s*<string>'
    'build/darwin/Info.dev.plist|numbers|<key>CFBundleVersion</key>\s*<string>'
    'build/windows/info.json|windows|"file_version": "'
    'build/windows/info.json|windows|"product_version": "'
    'build/windows/info.json|full|"FileVersion": "'
    'build/windows/info.json|full|"ProductVersion": "'
    'build/windows/wails.exe.manifest|windows|name="com.wayfare.app" version="'
    'build/windows/nsis/wails_tools.nsh|full|!define INFO_PRODUCTVERSION "'
    # ^ and a space, so MinVersion= on a later line is not taken for it
    'build/windows/msix/app_manifest.xml|windows|^\s+Version="'
    'build/windows/msix/template.xml|windows|^\s+Version="'
)

# form VERSION FORM: the version as FORM writes it.
form() {
    if [[ ! $1 =~ ^([0-9]+\.[0-9]+\.[0-9]+)(-[0-9A-Za-z.]+)?$ ]]; then
        echo "the version \"$1\" is not like 1.2.3 or 1.2.3-beta.1" >&2
        exit 1
    fi
    case $2 in
        full) echo "$1" ;;
        numbers) echo "${BASH_REMATCH[1]}" ;;
        windows) echo "${BASH_REMATCH[1]}.0" ;;
    esac
}

# found FILE PATTERN: each value written after PATTERN in FILE, one a line.
# The pattern is passed through the environment, so no quoting can break it.
found() {
    PATTERN=$2 perl -0ne 'print "$1\n" while /$ENV{PATTERN}([^"<]*)/mg' "$1"
}

current() {
    found build/config.yml "${places[0]##*|}" | head -n 1
}

check() {
    local version failed=0 file kind pattern want values value
    version=$(current)
    for place in "${places[@]}"; do
        IFS='|' read -r file kind pattern <<<"$place"
        want=$(form "$version" "$kind")
        values=$(found "$file" "$pattern")
        if [[ -z $values ]]; then
            echo "$file: no version after $pattern" >&2
            failed=1
        fi
        while read -r value; do
            if [[ -n $value && $value != "$want" ]]; then
                echo "$file: expected $want after $pattern, found \"$value\"" >&2
                failed=1
            fi
        done <<<"$values"
    done
    if [[ $# -gt 0 && $1 != "v$version" ]]; then
        echo "the tag $1 does not match build/config.yml's version: tag v$version, or run: $0 set ${1#v}" >&2
        failed=1
    fi
    if [[ $failed -ne 0 ]]; then
        exit 1
    fi
    echo "version $version is the same in every packaging file"
}

set_version() {
    local file kind pattern
    form "$1" full >/dev/null # refuse a malformed version before writing
    for place in "${places[@]}"; do
        IFS='|' read -r file kind pattern <<<"$place"
        PATTERN=$pattern VALUE=$(form "$1" "$kind") \
            perl -0pi -e 's/($ENV{PATTERN})[^"<]*/$1$ENV{VALUE}/mg' "$file"
    done
    # the store listing also says when the version came out; the day it is set
    # is close enough, and is never in the future, which Flathub refuses
    DATE=$(date -u +%F) perl -pi -e 's/(<release version="[^"]*" date=")[^"]*/$1$ENV{DATE}/' \
        build/linux/com.aquilox.wayfare.metainfo.xml
    check
}

case ${1:-} in
    set)
        if [[ $# -ne 2 ]]; then
            echo "usage: $0 set VERSION" >&2
            exit 2
        fi
        set_version "$2"
        ;;
    check)
        shift
        check "$@"
        ;;
    *)
        echo "usage: $0 set VERSION | check [tag]" >&2
        exit 2
        ;;
esac
