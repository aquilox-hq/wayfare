import {describe, expect, it} from 'vitest';
import {groupSize, MAX_COLUMNS, MAX_ROWS, MAX_SEGMENTS, progressCell, progressGrid} from './progressGrid';

const size = (requests: number, iterations: number) => {
    const g = progressGrid(requests, iterations);
    return {columns: g.columns, rows: g.rows};
};

describe('progressGrid', () => {
    it('gives each iteration its own row', () => {
        expect(size(6, 1)).toEqual({columns: 6, rows: 1});
        expect(size(6, 2)).toEqual({columns: 6, rows: 2});
        expect(size(13, 2)).toEqual({columns: 13, rows: 2});
    });

    it('splits a long iteration into rows of equal length', () => {
        expect(size(30, 1)).toEqual({columns: 15, rows: 2});
        expect(size(30, 3)).toEqual({columns: 15, rows: 6});
        expect(size(41, 1)).toEqual({columns: 14, rows: 3});
    });

    it('splits iterations less when there would be too many rows', () => {
        expect(size(30, 4)).toEqual({columns: 30, rows: 4});
    });

    it('puts iterations side by side past the row limit', () => {
        expect(size(6, 20)).toEqual({columns: 24, rows: 5});
        expect(size(1, 50)).toEqual({columns: 9, rows: 6});
    });

    it('never goes past the row limit', () => {
        for (const requests of [1, 7, 20, 21, 55]) {
            for (const iterations of [1, 2, 5, 7, 30, 100]) {
                expect(progressGrid(requests, iterations).rows).toBeLessThanOrEqual(MAX_ROWS);
            }
        }
    });

    it('keeps to the column limit while it can split rows', () => {
        expect(progressGrid(MAX_COLUMNS, 1).columns).toBe(MAX_COLUMNS);
        expect(progressGrid(MAX_COLUMNS + 1, 1).columns).toBeLessThanOrEqual(MAX_COLUMNS);
    });

    it('treats no requests or iterations as one', () => {
        expect(size(0, 0)).toEqual({columns: 1, rows: 1});
    });
});

describe('progressCell', () => {
    it('stacks the same request in one column', () => {
        const grid = progressGrid(6, 2);
        expect(progressCell(grid, 2)).toEqual({row: 1, column: 3, iterationTop: false, iterationLeft: false});
        expect(progressCell(grid, 8)).toEqual({row: 2, column: 3, iterationTop: false, iterationLeft: false});
    });

    it('starts each iteration on a new row when one takes several', () => {
        const grid = progressGrid(30, 3);
        expect(progressCell(grid, 0)).toMatchObject({row: 1, column: 1, iterationTop: false});
        expect(progressCell(grid, 15)).toMatchObject({row: 2, column: 1, iterationTop: false});
        expect(progressCell(grid, 30)).toMatchObject({row: 3, column: 1, iterationTop: true});
        expect(progressCell(grid, 45)).toMatchObject({row: 4, column: 1, iterationTop: false});
    });

    it('leaves an uneven last row short, so the next iteration still lines up', () => {
        const grid = progressGrid(41, 2);
        expect(grid.width).toBe(14);
        expect(progressCell(grid, 40)).toMatchObject({row: 3, column: 13});
        expect(progressCell(grid, 41)).toMatchObject({row: 4, column: 1, iterationTop: true});
    });

    it('places iterations side by side, each request in its own columns', () => {
        const grid = progressGrid(6, 20);
        expect(progressCell(grid, 0)).toMatchObject({row: 1, column: 1, iterationLeft: false});
        expect(progressCell(grid, 6)).toMatchObject({row: 1, column: 7, iterationLeft: true});
        expect(progressCell(grid, 7)).toMatchObject({row: 1, column: 8, iterationLeft: false});
        expect(progressCell(grid, 24)).toMatchObject({row: 2, column: 1, iterationLeft: false, iterationTop: false});
    });
});

describe('groupSize', () => {
    it('gives each step its own segment while they fit side by side', () => {
        expect(groupSize(progressGrid(10, 48), 480)).toBe(1);
    });

    it('groups steps so that a longer run fits', () => {
        expect(groupSize(progressGrid(10, 500), 5000)).toBe(63);
        expect(Math.ceil(5000 / 63)).toBeLessThanOrEqual(MAX_SEGMENTS);
    });
});
