// A line too long for the editor, such as a minified JSON body of many
// megabytes on one line, is broken into rows before it is drawn: CodeMirror
// lays out a whole line at once, and stalls on one of millions of characters.
// Only what is drawn is broken; what is copied, saved and searched is the text
// as it was sent, and `shownAt` maps a place in it to the place drawn.

/** The longest line the editor is given, in UTF-16 units; longer ones are broken here. */
export const LONG_LINE = 10_000;

/** Text as it is drawn, and where in the text as sent a break was put before. */
export type Broken = {text: string; breaks: number[]};

/** Breaks each line longer than `width` into rows of `width`, never inside a character. */
export function breakLongLines(text: string, width = LONG_LINE): Broken {
    const breaks: number[] = [];
    for (let start = 0; start < text.length;) {
        const newline = text.indexOf('\n', start);
        const end = newline < 0 ? text.length : newline;
        for (let cut = start + width; cut < end; cut += width) {
            // a pair of UTF-16 units is one character: break before it, not inside
            const code = text.charCodeAt(cut);
            if (code >= 0xdc00 && code <= 0xdfff) cut--;
            breaks.push(cut);
        }
        start = end + 1;
    }
    if (!breaks.length) return {text, breaks};
    const rows: string[] = [];
    let from = 0;
    for (const at of breaks) {
        rows.push(text.slice(from, at));
        from = at;
    }
    rows.push(text.slice(from));
    return {text: rows.join('\n'), breaks};
}

/** Where a place in the text as sent is in the text as drawn: after each break put before it. */
export function shownAt(breaks: number[], at: number): number {
    // the breaks are in order: count those at or before `at`
    let low = 0;
    let high = breaks.length;
    while (low < high) {
        const middle = (low + high) >> 1;
        if (breaks[middle] <= at) low = middle + 1;
        else high = middle;
    }
    return at + low;
}
