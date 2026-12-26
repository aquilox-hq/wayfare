// The palettes a dark or a light theme can be drawn in: Wayfare's own, and the
// installed themes.
import {Mode, Palette} from "../../bindings/wayfare/internal/core/themes";
import type {Installed} from "../../bindings/wayfare/internal/store/themes";

/** The palettes that come with Wayfare, by the name the picker shows. The first of each mode is the default. */
const builtIn: Record<Mode.Dark | Mode.Light, Record<string, Palette>> = {
    [Mode.Dark]: {
        'Wayfare Dark': Palette.PaletteDark,
        'PyCharm Dark': Palette.PalettePyCharmDark,
        'Apple Music Dark': Palette.PaletteAppleMusicDark,
        'Spotify Dark': Palette.PaletteSpotifyDark,
    },
    [Mode.Light]: {
        'Wayfare Light': Palette.PaletteLight,
        'PyCharm Light': Palette.PalettePyCharmLight,
        'Apple Music Light': Palette.PaletteAppleMusicLight,
        'Spotify Light': Palette.PaletteSpotifyLight,
    },
};

const modeOf = (dark: boolean) => (dark ? Mode.Dark : Mode.Light);

/** Wayfare's own palette of a mode. */
export const builtInPalette = (dark: boolean) => Object.values(builtIn[modeOf(dark)])[0];

/** The palette of an installed theme, which is known by its ID. */
export const paletteOf = (theme: {id: string}) => theme.id as Palette;

/** Every palette of a mode by its name. A name that is taken has the theme's ID after it. */
export function paletteChoices(dark: boolean, installed: Installed[]): Record<string, Palette> {
    const choices = {...builtIn[modeOf(dark)]};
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
