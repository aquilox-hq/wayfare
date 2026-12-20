// Where each step of a run sits in the live page's progress bar. Each iteration
// starts a new row and a request keeps its column in every iteration, so the
// same request is stacked down a column and a failing one stands out.

/** The most columns before an iteration is split over several rows. */
export const MAX_COLUMNS = 20;
/**
 * The most segments the bar draws side by side. A run that would need more has
 * each segment stand for several requests in a row (groupSize).
 */
export const MAX_SEGMENTS = 80;
/** The most rows the bar grows to; past this, iterations sit side by side. */
export const MAX_ROWS = 6;

export interface ProgressGrid {
    /** Requests in one iteration. */
    requests: number;
    /** Columns one iteration takes. */
    width: number;
    /** Rows one iteration takes. */
    height: number;
    /** Iterations side by side in a row. */
    across: number;
    /** Columns in the whole bar. */
    columns: number;
    /** Rows in the whole bar. */
    rows: number;
}

export interface ProgressCell {
    /** 1-based grid row and column, as CSS counts them. */
    row: number;
    column: number;
    /** The first row of an iteration below another, which gets more space above it. */
    iterationTop: boolean;
    /** The first column of an iteration beside another, which gets more space before it. */
    iterationLeft: boolean;
}

/** Lays out `iterations` runs of `requests` requests within MAX_COLUMNS and MAX_ROWS where it can. */
export function progressGrid(requests: number, iterations: number): ProgressGrid {
    const n = Math.max(1, requests);
    const times = Math.max(1, iterations);

    // A long iteration is split into rows of equal length: 30 is 15 + 15, not 20 + 10.
    let height = Math.ceil(n / MAX_COLUMNS);
    // Too many rows: split each iteration less, down to one row each.
    if (times * height > MAX_ROWS) height = Math.max(1, Math.floor(MAX_ROWS / times));
    const width = Math.ceil(n / height);
    // Rounding up the width can leave the last row empty, so count the rows again.
    height = Math.ceil(n / width);

    // Still too many rows (only when each iteration is one row): put whole iterations
    // side by side, as few as needed, so a column still holds one request.
    const across = times * height > MAX_ROWS ? Math.ceil(times / MAX_ROWS) : 1;

    return {
        requests: n,
        width,
        height,
        across,
        columns: width * across,
        rows: Math.ceil(times / across) * height,
    };
}

/** Where step `step` (counted from 0, in run order) sits in the grid. */
export function progressCell(grid: ProgressGrid, step: number): ProgressCell {
    const iteration = Math.floor(step / grid.requests);
    const request = step % grid.requests;
    const line = Math.floor(request / grid.width);
    const place = request % grid.width;
    return {
        row: Math.floor(iteration / grid.across) * grid.height + line + 1,
        column: (iteration % grid.across) * grid.width + place + 1,
        // Spacing between iterations only helps where an iteration is more than one row,
        // or shares its row; otherwise every row is already one iteration.
        iterationTop: grid.height > 1 && line === 0 && iteration >= grid.across,
        iterationLeft: grid.across > 1 && place === 0 && iteration % grid.across > 0,
    };
}

/** How many steps each segment stands for in a bar too long to give each its own; 1 if it is not. */
export function groupSize(grid: ProgressGrid, steps: number) {
    return grid.columns > MAX_SEGMENTS ? Math.ceil(steps / MAX_SEGMENTS) : 1;
}
