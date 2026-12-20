// The runner pages share one layout; their tables are the design system's lined
// Table. The sizes are those under "Layout" in DESIGN.md.

/** A page's body, at least 360px tall; below that the page scrolls. */
export const PAGE_BODY = 'flex min-h-90 flex-1 gap-2';

/** Its main column, which keeps 340px; narrower, the panel goes under it. */
export const MAIN_COLUMN = 'min-h-0 min-w-85';


/**
 * On a page narrower than 56rem (`4xl`), too narrow for a run's table beside its
 * panel, the panel goes under the table and the page scrolls. The page is the
 * `@container`. SIDE_BY_SIDE goes on the body, SIDE_COLUMN on each of its two
 * columns, which then take a height of their own, so that their lists still scroll.
 */
export const SIDE_BY_SIDE = '@max-4xl:flex-none @max-4xl:flex-col';
export const SIDE_COLUMN = '@max-4xl:h-100 @max-4xl:flex-none';
