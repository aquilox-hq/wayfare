import {describe, expect, it} from "vitest";
import {drawnRows, scrollToShow, visibleRows} from "./window";

describe('visibleRows', () => {
    it('draws what is in view and the spare rows', () => {
        expect(visibleRows(0, 100, 20, 1000, 3)).toEqual({start: 0, end: 9});
        expect(visibleRows(2010, 100, 20, 1000, 3)).toEqual({start: 97, end: 109});
    });

    it('stops at the ends of the list', () => {
        expect(visibleRows(19900, 100, 20, 1000, 3)).toEqual({start: 992, end: 1000});
        expect(visibleRows(0, 100, 20, 0, 3)).toEqual({start: 0, end: 0});
    });

    it('shows the end of a list that became shorter than where it was scrolled', () => {
        expect(visibleRows(5000, 100, 20, 8, 3)).toEqual({start: 0, end: 8});
    });
});

describe('drawnRows', () => {
    it('adds the kept row when it is outside the range', () => {
        expect(drawnRows({start: 5, end: 8}, 1, 20)).toEqual([1, 5, 6, 7]);
        expect(drawnRows({start: 5, end: 8}, 12, 20)).toEqual([5, 6, 7, 12]);
    });

    it('does not repeat it, or add one that is not in the list', () => {
        expect(drawnRows({start: 5, end: 8}, 6, 20)).toEqual([5, 6, 7]);
        expect(drawnRows({start: 5, end: 8}, -1, 20)).toEqual([5, 6, 7]);
        expect(drawnRows({start: 5, end: 8}, 30, 20)).toEqual([5, 6, 7]);
    });
});

describe('scrollToShow', () => {
    it('scrolls only as far as needed', () => {
        expect(scrollToShow(100, 100, 20, 6)).toBe(100);
        expect(scrollToShow(100, 100, 20, 2)).toBe(40);
        expect(scrollToShow(100, 100, 20, 12)).toBe(160);
    });
});
