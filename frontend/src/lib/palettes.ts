// The palettes a dark or a light theme can be drawn in: Wayfare's own, and the
// installed themes.
import {Mode, Palette} from "../../bindings/wayfare/internal/core/themes";
import type {Installed} from "../../bindings/wayfare/internal/store/themes";

/** The palette that comes with Wayfare for each mode, with the name the picker shows. */
const builtIn: Record<Mode.Dark | Mode.Light, {name: string; palette: Palette}> = {
    [Mode.Dark]: {name: 'Wayfare Dark', palette: Palette.PaletteDark},
    [Mode.Light]: {name: 'Wayfare Light', palette: Palette.PaletteLight},
};

const modeOf = (dark: boolean) => (dark ? Mode.Dark : Mode.Light);

/** Wayfare's own palette of a mode. */
export const builtInPalette = (dark: boolean) => builtIn[modeOf(dark)].palette;

/** The palette of an installed theme, which is known by its ID. */
export const paletteOf = (theme: {id: string}) => theme.id as Palette;

/** Every palette of a mode by its name. A name that is taken has the theme's ID after it. */
export function paletteChoices(dark: boolean, installed: Installed[]): Record<string, Palette> {
    const {name, palette} = builtIn[modeOf(dark)];
    const choices: Record<string, Palette> = {[name]: palette};
    for (const {id, theme, problem} of installed) {
        if (problem || theme.mode !== modeOf(dark)) continue;
        choices[Object.hasOwn(choices, theme.name) ? `${theme.name} (${id})` : theme.name] = paletteOf({id});
    }
    return choices;
}

/** The palette to draw: the one chosen, or Wayfare's own when that is a theme that is gone or cannot be used. */
export function paletteToDraw(dark: boolean, chosen: Palette, installed: Installed[]): Palette {
    return Object.values(paletteChoices(dark, installed)).includes(chosen) ? chosen : builtInPalette(dark);
}
