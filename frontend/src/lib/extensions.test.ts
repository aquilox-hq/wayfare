import {describe, expect, it} from 'vitest';
import {Type} from "../../bindings/wayfare/internal/core/catalogue";
import type {Listed} from "../../bindings/wayfare/internal/services/extensions";
import type {Installed} from "../../bindings/wayfare/internal/store/themes";
import {ExtensionFilter, extensionRows, isNewer, kindOf, matchesSearch, MCP_ID, narrowed, TOOL_ID, updateOf} from './extensions';

const entry = (id: string, version = '1.0.0', type = Type.TypeTheme) =>
    ({id, type, name: id.toUpperCase(), publisher: 'Jane', description: 'About it.', version, minAppVersion: '1.0.0', mode: 'dark', tags: ['purple'], iconAddress: `https://x/${id}`, needs: ''}) as Listed;
const theme = (id: string, version = '1.0.0', problem = '') =>
    ({id, icon: 'data:', path: '', problem, theme: problem ? {meta: {version: ''}, tags: null} : {id, name: id.toUpperCase(), mode: 'light', tags: [], meta: {publisher: 'Me', version}}}) as unknown as Installed;
const ids = (rows: {id: string}[]) => rows.map((row) => row.id);

describe('extensionRows', () => {
    it('parts what is installed from what is not', () => {
        const rows = extensionRows([entry('nord'), entry('dracula'), entry(TOOL_ID, '', Type.TypeTool)], [theme('nord'), theme('mine')], false);
        expect(ids(rows.installed)).toEqual([MCP_ID, 'nord', 'mine']);
        expect(ids(rows.available)).toEqual([TOOL_ID, 'dracula']);
        expect(rows.available[0].about).toBe('About it.');
    });

    it('says what a theme is, or its mode and publisher when it has no description', () => {
        const bare = {...entry('dracula'), description: ''};
        const rows = extensionRows([entry('nord'), bare], [theme('mine')], true);
        expect(rows.available.map((row) => row.about)).toEqual(['About it.', 'Dark theme · Jane']);
        expect(rows.installed[2].about).toBe('Light theme · Me');
    });

    it('puts the tools before the themes, in both parts', () => {
        const entries = [entry('nord'), entry('mine'), entry(TOOL_ID, '', Type.TypeTool)];
        expect(ids(extensionRows(entries, [theme('mine')], true).installed)).toEqual([MCP_ID, TOOL_ID, 'mine']);
        expect(ids(extensionRows(entries, [theme('mine')], false).available)).toEqual([TOOL_ID, 'nord']);
    });

    it('has the command line tool without the catalogue', () => {
        expect(ids(extensionRows([], [], false).available)).toEqual([TOOL_ID]);
        expect(ids(extensionRows([], [], true).installed)).toEqual([MCP_ID, TOOL_ID]);
        expect(extensionRows([], [], true).installed.map((row) => !!row.builtIn)).toEqual([true, false]);
    });

    it('names a theme that cannot be read by its folder', () => {
        expect(extensionRows([], [theme('broken', '', 'it is not a theme file')], true).installed[2].name).toBe('broken');
    });
});

describe('kindOf', () => {
    it('gives the mode and publisher of a theme, whatever its description', () => {
        const rows = extensionRows([entry('nord')], [theme('mine'), theme('broken', '', 'it is not a theme file')], true);
        expect(kindOf(rows.available[0])).toBe('Dark theme · Jane');
        expect(rows.installed.slice(2).map(kindOf)).toEqual(['Light theme · Me', 'Theme']);
    });
});

describe('updateOf', () => {
    const row = (latest: string, own: string) => extensionRows([entry('nord', latest)], [theme('nord', own)], true).installed[2];
    it('gives a newer version of the catalogue, never an older one', () => {
        expect(updateOf(row('1.10.0', '1.9.0'))).toBe('1.10.0');
        expect(updateOf(row('1.0.0', '1.0.0'))).toBe('');
        expect(updateOf(row('1.0.0', '2.0.0'))).toBe('');
    });
    it('gives none for a theme that is not in the catalogue', () => {
        expect(updateOf(extensionRows([], [theme('nord')], true).installed[2])).toBe('');
    });
});

describe('isNewer', () => {
    it('compares numbers, from the first', () => {
        expect(isNewer('2.0.0', '1.9.9')).toBe(true);
        expect(isNewer('1.2.0', '1.10.0')).toBe(false);
        expect(isNewer('1.0.1', '1.0.1')).toBe(false);
    });
});

describe('narrowed', () => {
    const rows = extensionRows([entry('nord'), entry('dracula')], [theme('mine')], true);
    const shown = (filter: ExtensionFilter, search = '') => {
        const {installed, available} = narrowed(rows, filter, search);
        return [ids(installed), ids(available)];
    };
    it('keeps what is installed, or one kind of extension', () => {
        expect(shown(ExtensionFilter.Installed)).toEqual([[MCP_ID, TOOL_ID, 'mine'], []]);
        expect(shown(ExtensionFilter.Themes)).toEqual([['mine'], ['nord', 'dracula']]);
        expect(shown(ExtensionFilter.Tools)).toEqual([[MCP_ID, TOOL_ID], []]);
    });
    it('searches within what the filter keeps', () => {
        expect(shown(ExtensionFilter.Themes, 'nord')).toEqual([[], ['nord']]);
        expect(shown(ExtensionFilter.Installed, 'nord')).toEqual([[], []]);
    });
});

describe('matchesSearch', () => {
    const [nord] = extensionRows([entry('nord')], [], true).available;
    it('looks for each word in the name, line, tags and kind, in any case', () => {
        for (const search of ['', 'NORD', 'purple', 'theme jane', ' dark ']) expect(matchesSearch(nord, search), search).toBe(true);
        expect(matchesSearch(nord, 'nord light')).toBe(false);
    });
});
