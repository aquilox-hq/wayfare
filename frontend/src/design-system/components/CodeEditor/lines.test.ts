import {describe, expect, it} from "vitest";
import {draw, givenLine, givenSlice, shownAt} from "./lines";

describe('draw', () => {
    it('leaves text with no long line as it is', () => {
        const text = 'short\nlines\n';
        expect(draw(text, 10)).toEqual({text, given: text, breaks: [], dropped: []});
    });

    it('breaks a long line into rows, and only that line', () => {
        expect(draw('abcdefghij\nxy\n1234567', 4)).toMatchObject({text: 'abcd\nefgh\nij\nxy\n1234\n567', breaks: [4, 8, 18]});
    });

    it('never breaks inside a character of two UTF-16 units', () => {
        expect(draw('ab😀cd', 3).text).toBe('ab\n😀c\nd');
    });

    it('leaves out the \\r of a \\r\\n, and a last one, without counting it in a line', () => {
        expect(draw('abcd\r\nef\r\n\r\ng\r', 4)).toMatchObject({text: 'abcd\nef\n\ng', breaks: []});
        // a \r alone ends a line for the editor too, so it stays
        expect(draw('a\rb', 4).text).toBe('a\rb');
    });

    it('draws the start of a text as the start of the whole, so that more can be added', () => {
        const whole = 'abcdefghij\r\nxy😀z\r\nlast';
        for (let end = 0; end <= whole.length; end++) {
            // a page never ends inside a character
            if (whole.charCodeAt(end) >= 0xdc00 && whole.charCodeAt(end) <= 0xdfff) continue;
            expect(draw(whole, 4).text.startsWith(draw(whole.slice(0, end), 4).text)).toBe(true);
        }
    });

    it('breaks a line of millions of characters quickly', () => {
        const line = 'x'.repeat(5_000_000);
        const started = performance.now();
        expect(draw(line).breaks.length).toBe(499);
        expect(performance.now() - started).toBeLessThan(1000);
    });
});

describe('shownAt', () => {
    it('moves a place past each break before it, and back over each \\r left out', () => {
        const given = 'abcdefghij\r\nxy\r\n1234567';
        const drawn = draw(given, 4);
        for (const char of 'aejxy57') expect(drawn.text[shownAt(drawn, given.indexOf(char))]).toBe(char);
    });
});

describe('givenSlice', () => {
    const drawn = draw('abcdefghij\r\nxy', 4); // drawn as abcd, efgh, ij, xy

    it('takes out the breaks and puts the \\r back', () => {
        expect(givenSlice(drawn, 0, drawn.text.length)).toBe('abcdefghij\r\nxy');
        expect(givenSlice(drawn, 2, 7)).toBe('cdef');
    });

    it('takes a line end only when the selection holds it', () => {
        const end = drawn.text.indexOf('ij') + 2;
        expect(givenSlice(drawn, end - 2, end)).toBe('ij');
        expect(givenSlice(drawn, end - 2, end + 1)).toBe('ij\r\n');
    });

    it('gives the whole line that a row is of', () => {
        expect(givenLine(drawn, drawn.text.indexOf('e'))).toBe('abcdefghij');
        expect(givenLine(drawn, 0)).toBe('abcdefghij');
        expect(givenLine(drawn, drawn.text.indexOf('x'))).toBe('xy');
    });
});
