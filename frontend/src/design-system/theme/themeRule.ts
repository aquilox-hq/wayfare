// The style rule of an installed theme: what a file in this folder is for a
// palette that comes with Wayfare. Go has checked the theme, so its ID and its
// colours are safe to write into a rule.
import tokens from '../tokens/tokens.json';

type ThemeColours = {id: string; mode: string; colors: {[name: string]: string | undefined} | null};

/** How a colour that a theme leaves out is made of those it must set. */
const derived: Record<string, string> = {
    pane: 'var(--ground)',
    well: 'var(--ground)',
    'well-soft': 'var(--well)',
    field: 'var(--ground)',
    'field-soft': 'var(--field)',
    // as far from their own colour as in Wayfare's palettes
    'selected-hover': 'color-mix(in srgb, var(--selected) 92%, var(--text))',
    'border-strong': 'color-mix(in srgb, var(--border) 86%, var(--text))',
    'text-faint': 'color-mix(in srgb, var(--text-muted) 70%, var(--ground))',
    'accent-wash': 'color-mix(in srgb, var(--ground) 87%, var(--accent))',
};

/**
 * Every colour is set, as one left out would come from the palette around it. What
 * the theme does not set and nothing derives is Wayfare's own of the same mode: the
 * methods, the timings, and the washes, which are made of the theme's colours.
 */
export function themeRule(theme: ThemeColours): string {
    const mode = theme.mode === 'light' ? 'light' : 'dark';
    const lines = tokens.color.tokens.map(({name, value}) => `  --${name}: ${theme.colors?.[name] ?? derived[name] ?? value[mode]};`);
    // :root makes it win over dark.css, which also colours the window as the default
    return `:root[data-theme="${theme.id}"], [data-theme="${theme.id}"] {\n${lines.join('\n')}\n}`;
}
