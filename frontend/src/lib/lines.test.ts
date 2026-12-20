import {describe, expect, it} from "vitest";
import {breakLongLines, shownAt} from "./lines";

describe('breakLongLines', () => {
    it('leaves text with no long line as it is', () => {
        const text = 'short\nlines\n';
        expect(breakLongLines(text, 10)).toEqual({text, breaks: []});
    });

    it('breaks a long line into rows, and only that line', () => {
        expect(breakLongLines('abcdefghij\nxy\n1234567', 4)).toEqual({
            text: 'abcd\nefgh\nij\nxy\n1234\n567',
            breaks: [4, 8, 18],
        });
    });

    it('never breaks inside a character of two UTF-16 units', () => {
        const broken = breakLongLines('ab😀cd', 3);
        expect(broken.text).toBe('ab\n😀c\nd');
        expect(broken.text.replaceAll('\n', '')).toBe('ab😀cd');
    });

    it('breaks a line of millions of characters quickly', () => {
        const line = 'x'.repeat(5_000_000);
        const started = performance.now();
        const broken = breakLongLines(line);
        expect(broken.breaks.length).toBe(499);
        expect(performance.now() - started).toBeLessThan(1000);
    });
});

describe('shownAt', () => {
    it('moves a place past each break before it', () => {
        const breaks = breakLongLines('abcdefghij\nxy\n1234567', 4).breaks;
        const shown = 'abcd\nefgh\nij\nxy\n1234\n567';
        for (const [at, char] of [[0, 'a'], [4, 'e'], [9, 'j'], [11, 'x'], [18, '5'], [20, '7']] as const) {
            expect(shown[shownAt(breaks, at)]).toBe(char);
        }
    });
});
