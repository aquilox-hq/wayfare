#!/usr/bin/env bash
# Builds, tries and packs wayfare-cli. It needs no window, so one machine builds
# it for every system.
#
# Usage:
#   .github/scripts/cli.sh smoke           build it for this machine, and run a
#                                          collection with it on a local server
#   .github/scripts/cli.sh package v1.2.0  pack it for each system, in dist/, with
#                                          release.json, which says what they are
set -euo pipefail

cd "$(dirname "$0")/../.."

work=$(mktemp -d)
server=
trap 'if [ -n "$server" ]; then kill "$server"; fi; rm -rf "$work"' EXIT

# build VERSION FILE: the command, saying that it is VERSION.
build() {
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X wayfare/internal/cli.version=$1" -o "$2" ./cmd/wayfare-cli
}

smoke() {
    local port=18080 cli="$work/wayfare-cli" code=0
    build smoke "$cli"
    test "$("$cli" --version)" = "wayfare-cli smoke"

    mkdir "$work/site"
    python3 -m http.server "$port" --bind 127.0.0.1 --directory "$work/site" 2>/dev/null &
    server=$!
    curl --silent --fail --output /dev/null --retry 20 --retry-delay 1 --retry-connrefused "http://127.0.0.1:$port/"

    "$cli" run --var "baseUrl=http://127.0.0.1:$port" --output "$work/report.xml" cmd/wayfare-cli/testdata/Smoke
    grep -q '<testcase name="status is 200"' "$work/report.xml"

    # a page that is not there fails the test, and so the command
    "$cli" run --var "baseUrl=http://127.0.0.1:$port/gone" cmd/wayfare-cli/testdata/Smoke || code=$?
    test "$code" = 1
}

package() {
    local target os arch name file files=
    mkdir -p dist
    for target in linux/amd64 linux/arm64 darwin/arm64 windows/amd64; do
        os=${target%/*} arch=${target#*/}
        mkdir "$work/$os-$arch"
        cp LICENSE "$work/$os-$arch/"
        # named as the app's own downloads are
        case $os in
            darwin) name="macos-$arch" ;;
            windows) name="windows-x64" ;;
            *) name="$os-$arch" ;;
        esac
        name="wayfare-cli-$1-$name"
        if [ "$os" = windows ]; then
            GOOS=$os GOARCH=$arch build "$1" "$work/$os-$arch/wayfare-cli.exe"
            file="$name.zip"
            rm -f "dist/$file" # zip would add to one that is there
            (cd "$work/$os-$arch" && zip -q "$OLDPWD/dist/$file" wayfare-cli.exe LICENSE)
        else
            GOOS=$os GOARCH=$arch build "$1" "$work/$os-$arch/wayfare-cli"
            file="$name.tar.gz"
            tar -czf "dist/$file" -C "$work/$os-$arch" wayfare-cli LICENSE
        fi
        files+="${files:+,}
    \"$target\": {\"name\": \"$file\", \"sha256\": \"$(shasum -a 256 "dist/$file" | cut -d' ' -f1)\", \"size\": $(($(wc -c <"dist/$file")))}"
    done
    # the app is built with this file (internal/core/extensions), so that it takes no
    # other download than these
    printf '{\n  "tag": "%s",\n  "files": {%s\n  }\n}\n' "$1" "$files" >dist/release.json
}

case "${1:-} $#" in
    'smoke 1') smoke ;;
    'package 2') package "$2" ;;
    *)
        echo "usage: $0 smoke | package <version>" >&2
        exit 2
        ;;
esac
