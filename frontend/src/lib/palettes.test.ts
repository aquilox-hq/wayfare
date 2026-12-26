import {describe, expect, it} from 'vitest';
import {Mode, Palette} from "../../bindings/wayfare/internal/core/themes";
import type {Installed} from "../../bindings/wayfare/internal/store/themes";
import {paletteChoices, paletteOf, paletteToDraw} from './palettes';

const installed = (id: string, name: string, mode: Mode, problem = '') => ({id, problem, theme: {id, name, mode}}) as Installed;
const dracula = installed('dracula', 'Dracula', Mode.Dark);

describe('paletteChoices', () => {
    it('lists the installed themes of the mode after the built-in ones', () => {
        const themes = [dracula, installed('paper', 'Paper', Mode.Light), installed('old', 'Old', Mode.Dark, 'it needs Wayfare 9.0.0 or later')];
        expect(Object.keys(paletteChoices(true, themes))).toEqual(['Wayfare Dark', 'PyCharm Dark', 'Apple Music Dark', 'Spotify Dark', 'Dracula']);
        expect(Object.keys(paletteChoices(false, themes)).at(-1)).toBe('Paper');
    });

    it('tells apart themes of one name', () => {
        const choices = paletteChoices(true, [dracula, installed('dracula-2', 'Dracula', Mode.Dark), installed('mine', 'Wayfare Dark', Mode.Dark)]);
        expect(choices.Dracula).toBe('dracula');
        expect(choices['Dracula (dracula-2)']).toBe('dracula-2');
        expect(choices['Wayfare Dark']).toBe(Palette.PaletteDark);
        expect(choices['Wayfare Dark (mine)']).toBe('mine');
    });
});

describe('paletteToDraw', () => {
    it('draws the one chosen', () => {
        expect(paletteToDraw(true, paletteOf(dracula), [dracula])).toBe('dracula');
        expect(paletteToDraw(false, Palette.PaletteSpotifyLight, [])).toBe(Palette.PaletteSpotifyLight);
    });

    it('draws Wayfare\'s own for a theme that is gone or of the other mode', () => {
        expect(paletteToDraw(true, paletteOf(dracula), [])).toBe(Palette.PaletteDark);
        expect(paletteToDraw(false, paletteOf(dracula), [dracula])).toBe(Palette.PaletteLight);
    });
});
