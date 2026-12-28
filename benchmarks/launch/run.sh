#!/bin/bash
# Measures how fast Wayfare, Bruno and Postman open, and their memory. README.md says how to prepare them.
# Usage: run.sh <results file> [rounds, 5 if left out]
#        run.sh summary <results file>
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"

if [ "${1:-}" = summary ]; then
  exec python3 "$here/summary.py" "${2:?the results file}"
fi
results="${1:?where to write the results, such as results/2027-01-15-m1.jsonl}"
rounds="${2:-5}"
[ ! -e "$results" ] || { echo "$results exists already" >&2; exit 1; }

build="$(mktemp -d)"
trap 'rm -rf "$build"' EXIT
swiftc -O "$here/measure.swift" -o "$build/measure"

measure() {
  case "$1" in
    Wayfare)
      if [ -n "${WAYFARE_HOME:-}" ]; then export APP_HOME="$WAYFARE_HOME"; fi
      "$build/measure" Wayfare /Applications/Wayfare.app ;;
    Bruno) "$build/measure" Bruno /Applications/Bruno.app ${BRUNO_PROFILE:+"--user-data-dir=$BRUNO_PROFILE"} ;;
    Postman) "$build/measure" Postman /Applications/Postman.app ;;
  esac
}

# One app at a time, as two at once would slow each other. The order changes each round, so that none always goes first.
orders=("Wayfare Bruno Postman" "Postman Wayfare Bruno" "Bruno Postman Wayfare" "Wayfare Postman Bruno" "Postman Bruno Wayfare")
for ((round = 1; round <= rounds; round++)); do
  for app in ${orders[$(((round - 1) % ${#orders[@]}))]}; do
    echo "Round $round of $rounds: $app" >&2
    line="$(measure "$app")"
    echo "{\"round\":$round,${line#\{}" >> "$results"
    sleep 2
  done
done
python3 "$here/summary.py" "$results"
