# Launch benchmark

How fast Wayfare, Bruno and Postman open on a Mac, and how much memory they use then. All three have the same collection, with the same request open.

## Results

Medians of 5 repeat launches on 2026-12-29, with the lowest and highest in brackets.

| | Window | Content on screen | Memory |
|---|---|---|---|
| Wayfare 1.1.1 | **0.49 s** (0.47–0.68) | **0.75 s** (0.72–0.95) | **151 MB** (147–167) |
| Bruno 4.4.0 | **2.12 s** (1.69–2.22) | **2.54 s** (2.08–2.71) | **464 MB** (455–481) |
| Postman 12.42.3 | **0.88 s** (0.70–1.18) | **3.28 s** (2.63–3.57) | **772 MB** (758–814) |

The Mac: M1, 8 GB of memory, macOS 27.4 beta, on battery. Every run is in [results/2026-12-29-m1.jsonl](results/2026-12-29-m1.jsonl), with the memory of each process.

## What is measured

- **Window:** from the launch until the app's window is on screen. It may still be empty.
- **Content on screen:** from the launch until 90% of the text, icons and lines are in their final place, and stay there.
- **Memory:** 20 seconds after the launch, for all processes of the app together. It is the "Memory" that Activity Monitor shows. For Wayfare it includes the system webview, which is more than half of its total.

One app is open at a time, and the order changes each round.

## What it does not show

- **It is only about opening.** Sending requests and showing responses were not measured.
- **These are repeat launches,** soon after the one before, when macOS still has the app's files in memory. After a break all three are slower, and the gap is smaller. A single round after about half an hour gave 3.9 s for Wayfare, 7.6 s for Bruno and 6.6 s for Postman ([its results](results/2026-12-29-m1-after-a-break.jsonl)). One round is too little to compare them by.
- **Single runs can be far off.** While this script was tested, two launches of Wayfare in a row took about 10 s to finish drawing. The cause is not known. The launches after them took 0.7 s again.
- **The profiles were not equal.** Wayfare and Bruno had a profile with only this collection. Postman was signed in, with three other collections in its workspace.
- It is one Mac. Windows and Linux were not measured.

## Run it yourself

You need a Mac with Apple silicon, the three apps in `/Applications`, and Xcode's command line tools (`xcode-select --install`).

1. Allow **Screen Recording** for your terminal in System Settings → Privacy & Security. The script looks at the windows to see when they are drawn. It saves no pictures.
2. Optional: give Wayfare and Bruno a separate profile, so that your own work is not in the test.

   ```sh
   export WAYFARE_HOME=~/bench/wayfare BRUNO_PROFILE=~/bench/bruno
   mkdir -p "$WAYFARE_HOME/Library/Application Support" "$BRUNO_PROFILE"
   open -n -a Wayfare --env HOME="$WAYFARE_HOME"
   open -n -a Bruno --args --user-data-dir="$BRUNO_PROFILE"
   ```

3. In each app, import [collection.json](collection.json) (a Postman collection of 59 requests). Open the request "Seed variables (uuid)" and close all other tabs. Then quit the app.
4. Run it, and leave the Mac alone until it ends. Five rounds take about six minutes.

   ```sh
   ./run.sh results/2027-01-15-m1.jsonl
   ```

`./run.sh summary <results file>` prints the table of a results file again.

For the results above, the collection was put into the profiles with Wayfare's own importer and Bruno's `@usebruno/converters` package, not by hand. Those runs were made with an earlier version of `measure.swift`. It measures in the same way, and the two gave the same times when run in turns.
