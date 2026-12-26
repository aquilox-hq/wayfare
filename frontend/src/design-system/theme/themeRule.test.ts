import {describe, expect, it} from 'vitest';
import tokens from '../tokens/tokens.json';
import {themeRule} from './themeRule';

const colors = {
    ground: '#282a36', surface: '#21222c', raised: '#343746', selected: '#44475a', border: '#3a3c4e', text: '#f8f8f2', 'text-muted': '#b6b9cc',
    accent: '#bd93f9', 'accent-ink': '#1e1f29', success: '#50fa7b', warning: '#ffb86c', danger: '#ff6e6e', info: '#8be9fd',
};

/** The colours a rule sets, by token. */
const set = (rule: string) => new Map([...rule.matchAll(/--([\w-]+): (.+);/g)].map((m) => [m[1], m[2]]));

describe('themeRule', () => {
    it('sets every colour, so that none comes from another palette', () => {
        expect([...set(themeRule({id: 'dracula', mode: 'dark', colors})).keys()]).toEqual(tokens.color.tokens.map((t) => t.name));
    });

    it('is for the elements that name the theme, the window included', () => {
        expect(themeRule({id: 'dracula', mode: 'dark', colors})).toMatch(/^:root\[data-theme="dracula"\], \[data-theme="dracula"\] \{/);
    });

    it('takes the theme\'s own colour, else one made of its others', () => {
        const rule = set(themeRule({id: 'x', mode: 'dark', colors: {...colors, well: '#000000'}}));
        expect(rule.get('ground')).toBe('#282a36');
        expect(rule.get('well')).toBe('#000000');
        expect(rule.get('pane')).toBe('var(--ground)');
        expect(rule.get('danger-wash')).toContain('var(--danger)');
    });

    it('takes the methods of Wayfare\'s palette of the same mode', () => {
        const own = tokens.color.tokens.find((t) => t.name === 'method-get')!.value;
        expect(set(themeRule({id: 'x', mode: 'dark', colors})).get('method-get')).toBe(own.dark);
        expect(set(themeRule({id: 'x', mode: 'light', colors})).get('method-get')).toBe(own.light);
    });

    it('needs only the colours that every theme must set', () => {
        for (const value of set(themeRule({id: 'x', mode: 'dark', colors})).values()) {
            for (const [, name] of value.matchAll(/var\(--([\w-]+)\)/g)) expect([...Object.keys(colors), 'well', 'field']).toContain(name);
        }
    });
});
