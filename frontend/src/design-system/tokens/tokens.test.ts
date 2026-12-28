// tokens.json is the source of the design tokens; the CSS (tokens/*.css, a file
// in theme/ for each theme's colours, and globals.css, which hands them to Tailwind)
// and DESIGN.md each repeat them by hand. These tests keep them in step.
// The files are read as text by Vite's ?raw imports.
import {describe, expect, it} from 'vitest';
import design from '../../../../DESIGN.md?raw';
import theme from '../theme/globals.css?raw';
import tokensJson from './tokens.json?raw';

// the tokens that are the same in both themes, one file for each concern
const sharedCss = Object.values(import.meta.glob<string>('./*.css', {query: '?raw', import: 'default', eager: true})).join('\n');
// the colours of each theme, by file name
const themeCss = import.meta.glob<string>('../theme/*.css', {query: '?raw', import: 'default', eager: true});

type Named = {name: string; value: string};
type Colour = {name: string; value: Record<string, string>};
type Style = {name: string; fontSize: string; lineHeight: string; fontWeight: string};
type Tokens = {
    color: {themes: {id: string}[]; tokens: Colour[]};
    type: {families: Record<string, string>; groups: {family: string; styles: Style[]}[]};
    spacing: {tokens: Named[]};
    radius: {tokens: Named[]};
    size: {tokens: Named[]};
    layer: {tokens: Named[]};
    motion: {tokens: Named[]};
};

const tokens = JSON.parse(tokensJson) as Tokens;

/** The custom properties a block of CSS sets, by name, without their comments. */
function properties(block: string): Map<string, string> {
    const found = new Map<string, string>();
    for (const match of block.matchAll(/--([\w-]+):\s*([^;]+);/g)) found.set(match[1], match[2].trim());
    return found;
}

/** The body of the rule whose selector starts as given. */
function rule(text: string, selector: string): string {
    const start = text.indexOf(`${selector} {`);
    if (start < 0) throw new Error(`no rule for ${selector}`);
    return text.slice(start, text.indexOf('}', start));
}

// Each theme's colours, from theme/<id>.css. Dark is also the default, on :root.
const themes = tokens.color.themes.map(({id}) => {
    const css = themeCss[`../theme/${id}.css`];
    if (css === undefined) throw new Error(`no theme/${id}.css`);
    const selector = id === 'dark' ? ':root, [data-theme="dark"]' : `[data-theme="${id}"]`;
    return {id, colours: properties(rule(css, selector))};
});
const shared = properties(sharedCss);

const plain = [...tokens.spacing.tokens, ...tokens.radius.tokens, ...tokens.size.tokens, ...tokens.layer.tokens, ...tokens.motion.tokens];
const styles = tokens.type.groups.flatMap((g) => g.styles.map((s) => ({...s, family: g.family})));

describe('the token and theme CSS', () => {
    it('sets each colour to its value in every theme', () => {
        for (const {id, colours} of themes) {
            for (const colour of tokens.color.tokens) expect(colours.get(colour.name), `${id} ${colour.name}`).toBe(colour.value[id]);
        }
    });

    it('has a file for each theme and no other', () => {
        expect(Object.keys(themeCss).sort()).toEqual([...tokens.color.themes.map(({id}) => `../theme/${id}.css`), '../theme/globals.css'].sort());
    });

    it('imports each theme into globals.css', () => {
        for (const {id} of tokens.color.themes) expect(theme.includes(`@import "./${id}.css";`), id).toBe(true);
    });

    it('sets each spacing, radius, size, layer and motion token to its value', () => {
        for (const token of plain) expect(shared.get(token.name), token.name).toBe(token.value);
    });

    it('sets each type style and family', () => {
        for (const style of styles) {
            expect(shared.get(`text-${style.name}`), style.name).toBe(`${style.fontWeight} ${style.fontSize}/${style.lineHeight} var(--font-${style.family})`);
        }
        for (const [family, stack] of Object.entries(tokens.type.families)) expect(shared.get(`font-${family}`), family).toBe(stack);
    });

    it('sets nothing that tokens.json does not hold', () => {
        const known = new Set([
            ...tokens.color.tokens.map((t) => t.name),
            ...plain.map((t) => t.name),
            ...styles.map((s) => `text-${s.name}`),
            ...Object.keys(tokens.type.families).map((f) => `font-${f}`),
        ]);
        for (const name of [...themes.flatMap((t) => [...t.colours.keys()]), ...shared.keys()]) expect(known.has(name), name).toBe(true);
    });
});

describe('globals.css', () => {
    // Tailwind's names for the three text colours, which would read text-text-muted otherwise.
    const tailwindName: Record<string, string> = {text: 'foreground', 'text-soft': 'soft', 'text-muted': 'muted', 'text-faint': 'faint'};
    const exposed = properties(theme);

    it('gives Tailwind every colour', () => {
        for (const {name} of tokens.color.tokens) expect(exposed.get(`color-${tailwindName[name] ?? name}`), name).toBe(`var(--${name})`);
    });

    it('gives Tailwind every radius, size and layer', () => {
        for (const {name} of tokens.radius.tokens.filter((t) => t.name !== 'radius-full')) expect(exposed.get(name), name).toBe(`var(--${name})`);
        for (const {name} of tokens.size.tokens) expect(exposed.get(`spacing-${name.replace('size-', '')}`), name).toBe(`var(--${name})`);
        for (const {name} of tokens.layer.tokens) expect(exposed.get(`z-index-${name.replace('layer-', '')}`), name).toBe(`var(--${name})`);
    });
});

describe('DESIGN.md', () => {
    it('lists every token', () => {
        for (const {name} of [...tokens.color.tokens, ...plain]) expect(design.includes(`\`--${name}\``), name).toBe(true);
        for (const style of styles) expect(design.includes(`\`--text-${style.name}\``), style.name).toBe(true);
    });
});
