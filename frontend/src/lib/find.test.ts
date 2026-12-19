import {describe, expect, it} from "vitest";
import {findIn} from "./find";

describe('findIn', () => {
    it('finds every place, whatever the case of A to Z', () => {
        expect(findIn('Ada\nada\nbob ADA', 'ada')).toEqual({
            hits: [{at: 0, line: 1, text: 'Ada'}, {at: 4, line: 2, text: 'ada'}, {at: 12, line: 3, text: 'bob ADA'}],
            more: false,
        });
    });

    it('stops at the limit, and says there are more', () => {
        expect(findIn('xxxx', 'x', 2)).toEqual({hits: [{at: 0, line: 1, text: 'xxxx'}, {at: 1, line: 1, text: 'xxxx'}], more: true});
        expect(findIn('xx', 'x', 2).more).toBe(false);
    });

    it('finds nothing for an empty query', () => {
        expect(findIn('abc', '')).toEqual({hits: [], more: false});
    });

    it('shows a hit with some of its line on each side', () => {
        const line = `${'a'.repeat(100)}HIT${'b'.repeat(100)}`;
        expect(findIn(`before\n${line}\nafter`, 'hit').hits[0].text).toBe(`${'a'.repeat(40)}HIT${'b'.repeat(40)}`);
    });
});
