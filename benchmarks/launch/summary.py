"""Prints the median and the range of each app in a results file, as a Markdown table."""

import json
import statistics
import sys

with open(sys.argv[1]) as file:
    runs = [json.loads(line) for line in file]

print("| | Window | Content on screen | Memory |\n|---|---|---|---|")
for app in dict.fromkeys(run["app"] for run in runs):
    own = [run for run in runs if run["app"] == app]
    cells = [f"{app} {own[0]['version']}, {len(own)} run{'s' if len(own) > 1 else ''}"]
    for key, form in (("windowSeconds", "{:.2f} s"), ("contentSeconds", "{:.2f} s"), ("memoryMB", "{:.0f} MB")):
        values = [run[key] for run in own]
        low, middle, high = (form.format(value) for value in (min(values), statistics.median(values), max(values)))
        cells.append(f"**{middle}** ({low.split()[0]}–{high.split()[0]})")
    print("| " + " | ".join(cells) + " |")
