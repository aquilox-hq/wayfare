// Feature components arrange; design-system components look (DESIGN.md, "Using it in code").
// A feature's .tsx may set layout (flex, grid, gap, padding, sizes, overflow, alignment)
// but not colour, type, borders, radius, backgrounds or shadows: those come from a
// component in design-system/. This test reads every feature .tsx and lists any that slip in.
import {describe, expect, it} from 'vitest';

// Every .tsx under src/, as text, except the design system's own.
const sources = import.meta.glob<string>(['./**/*.tsx', '!./design-system/**'], {query: '?raw', import: 'default', eager: true});

// A class that sets how something looks, after any variants (hover:, aria-selected:…).
// text-left, text-right and text-center only align, so they are layout; opacity-0 and
// opacity-100 only hide and show, as `hidden` does. A bare `outline` is not looked for: it is
// also a Button's and a Pill's variant, and a feature styles an outline with outline-*.
const LOOK = /^(?:[\w-]+:|\[[^\]]+\]:)*(?:text-(?!left$|right$|center$)|bg-|border|rounded|type-|shadow|divide-|ring-|outline-|font-|uppercase|lowercase|underline|decoration|leading-|tracking-|opacity-(?!0$|100$)|fill-|stroke-)/;

// A string that is a list of classes: lower-case words in the characters class names use.
const CLASS_LIST = /^[a-z0-9!:[\]()_.,%/=&>*@#-]+(?: [a-z0-9!:[\]()_.,%/=&>*@#-]+)*$/;

/** Each class in a quoted string of the source that sets a look, with its line. */
function looks(source: string): string[] {
    const found: string[] = [];
    source.split('\n').forEach((line, index) => {
        for (const match of line.matchAll(/"([^"]*)"|'([^']*)'/g)) {
            const text = match[1] ?? match[2];
            if (!CLASS_LIST.test(text)) continue;
            for (const word of text.split(' ')) {
                if (LOOK.test(word)) found.push(`${index + 1}: ${word}`);
            }
        }
    });
    return found;
}

describe('feature components', () => {
    for (const [path, source] of Object.entries(sources)) {
        it(`${path.slice(2)} takes its looks from the design system`, () => {
            expect(looks(source)).toEqual([]);
        });
    }
});
