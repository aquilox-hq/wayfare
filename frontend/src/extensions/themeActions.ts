// Installing, using and removing themes. What is being done is kept here, not in
// the dialog, so that it goes on when Settings is closed.
import {createSignal} from "solid-js";
import {Mode} from "../../bindings/wayfare/internal/core/themes";
import {ThemeService} from "../../bindings/wayfare/internal/services/themes";
import {failedWith} from "../lib/errors";
import {builtInPalette, paletteOf} from "../lib/palettes";
import {changeSettings, dark, loadThemes, settings, Theme} from "../settings/settings";

const [themeBusy, setBusy] = createSignal(false);
const [themeError, setThemeError] = createSignal('');
export {themeBusy, themeError, setThemeError};

let working = false; // readable at once, unlike the signal

/** Do one thing at a time, then read the themes again. Says whether it was done. */
async function change(failure: string, work: () => Promise<unknown>): Promise<boolean> {
    if (working) return false;
    working = true;
    setBusy(true);
    setThemeError('');
    try {
        await work();
        return true;
    } catch (error) {
        setThemeError(failedWith(failure, error));
        return false;
    } finally {
        await loadThemes();
        working = false;
        setBusy(false);
    }
}

/** Install a theme of the catalogue, or its newer version. */
export const installTheme = (id: string) => change('Could not install the theme.', () => ThemeService.Install(id));

/** Install a theme from the text of its file. */
export const installThemeFile = (text: string) => change('Could not install the theme.', () => ThemeService.InstallFile(text));

const paletteSetting = (mode: Mode) => (mode === Mode.Dark ? 'darkPalette' : 'lightPalette');

/** Is the theme the one its mode is drawn in, and is that mode one the app shows? */
export function themeInUse(theme: {id: string; mode: Mode}): boolean {
    const shows = settings().theme === Theme.ThemeSystem || dark() === (theme.mode === Mode.Dark);
    return shows && settings()[paletteSetting(theme.mode)] === theme.id;
}

/** Draw the app in a theme, switching between dark and light if the other one is showing. */
export function useTheme(theme: {id: string; mode: Mode}) {
    const isDark = theme.mode === Mode.Dark;
    changeSettings({
        [paletteSetting(theme.mode)]: paletteOf(theme),
        ...(dark() !== isDark && {theme: isDark ? Theme.ThemeDark : Theme.ThemeLight}),
    });
}

/** Delete an installed theme. If a mode was drawn in it, Wayfare's own takes its place. */
export async function removeTheme(id: string): Promise<boolean> {
    if (!(await change('Could not uninstall the theme.', () => ThemeService.Remove(id)))) return false;
    for (const mode of [Mode.Dark, Mode.Light] as const) {
        if (settings()[paletteSetting(mode)] === id) changeSettings({[paletteSetting(mode)]: builtInPalette(mode === Mode.Dark)});
    }
    return true;
}
