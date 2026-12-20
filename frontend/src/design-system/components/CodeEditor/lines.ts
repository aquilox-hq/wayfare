// What a read-only editor draws for the text it is given, and the way back.
// Two things differ. A line too long to draw, such as a minified JSON body of
// many megabytes on one line, is broken into rows: CodeMirror lays out a whole
// line at once, and stalls on one of millions of characters. And the \r of a
// \r\n is left out, as CodeMirror would drop it anyway. A place in the text
// given is moved to the place drawn, to mark and scroll to it, and back, so
// that what is copied is the text as given.

/** The longest line drawn, in UTF-16 units; longer ones are broken here. */
export const LONG_LINE = 10_000;

/** A text as drawn, and where in the text given a break was put before, or a \r left out. */
export type Drawn = {text: string; given: string; breaks: number[]; dropped: number[]};

/** A text drawn as it is given. */
export const asItIs = (given: string): Drawn => ({text: given, given, breaks: [], dropped: []});

/** Breaks each line longer than `width` into rows of `width`, never inside a character. */
export function draw(given: string, width = LONG_LINE): Drawn {
    const breaks: number[] = [];
    const dropped: number[] = [];
    const parts: string[] = [];
    let from = 0; // how much of `given` is in `parts`
    for (let start = 0; start < given.length;) {
        const newline = given.indexOf('\n', start);
        const next = newline < 0 ? given.length : newline;
        // a \r at the very end is left out too: its \n may only not be read yet
        const end = given[next - 1] === '\r' ? next - 1 : next;
        for (let cut = start + width; cut < end; cut += width) {
            // a pair of UTF-16 units is one character: break before it, not inside
            const code = given.charCodeAt(cut);
            if (code >= 0xdc00 && code <= 0xdfff) cut--;
            breaks.push(cut);
            parts.push(given.slice(from, cut), '\n');
            from = cut;
        }
        if (end < next) {
            dropped.push(end);
            parts.push(given.slice(from, end));
            from = next;
        }
        start = next + 1;
    }
    if (!breaks.length && !dropped.length) return asItIs(given);
    parts.push(given.slice(from));
    return {text: parts.join(''), given, breaks, dropped};
}

/** How many of the places, which are in order, are before `at`. */
function countBefore(places: number[], at: number): number {
    let low = 0;
    let high = places.length;
    while (low < high) {
        const middle = (low + high) >> 1;
        if (places[middle] < at) low = middle + 1;
        else high = middle;
    }
    return low;
}

/** Where a place in the text given is in the text drawn. */
export const shownAt = (drawn: Drawn, at: number) => at + countBefore(drawn.breaks, at + 1) - countBefore(drawn.dropped, at);

/** Where a place in the text drawn is in the text given: the first that is drawn there or after. */
export function givenAt(drawn: Drawn, place: number): number {
    let low = 0;
    let high = drawn.given.length;
    while (low < high) {
        const middle = (low + high) >> 1;
        if (shownAt(drawn, middle) < place) low = middle + 1;
        else high = middle;
    }
    return low;
}

/** A selection of the text drawn, as it is in the text given. */
export const givenSlice = (drawn: Drawn, from: number, to: number) => drawn.given.slice(givenAt(drawn, from), givenAt(drawn, to));

/** The whole line of the text given that a place in the text drawn is on. */
export function givenLine(drawn: Drawn, place: number): string {
    const at = givenAt(drawn, place);
    const start = at ? drawn.given.lastIndexOf('\n', at - 1) + 1 : 0;
    const end = drawn.given.indexOf('\n', at);
    return drawn.given.slice(start, end < 0 ? drawn.given.length : end).replace(/\r$/, '');
}
