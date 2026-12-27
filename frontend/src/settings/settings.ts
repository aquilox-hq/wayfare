// The user's settings. Go keeps them on disk; this holds them for the screen
// and applies them.
import {createSignal} from "solid-js";
import {SettingsService} from "../../bindings/wayfare/internal/services/settings";
import {Palette} from "../../bindings/wayfare/internal/core/themes";
import {Channel} from "../../bindings/wayfare/internal/core/updates";
import {Theme, type Settings} from "../../bindings/wayfare/internal/store/settings";
import {setMotion} from "../design-system/tokens/motion";
import {paletteToDraw} from "../lib/palettes";
import {installedNow, readThemes, themes} from "../extensions/themes";

export {Channel, Theme};

const systemDark = window.matchMedia('(prefers-color-scheme: dark)');

// What Go starts with, until the saved settings arrive.
let saved: Settings = {theme: Theme.ThemeDark, darkPalette: Palette.PaletteDark, lightPalette: Palette.PaletteLight, animations: true, showTiming: true, followRedirects: true, retries: 0, reuseConnections: false, cookies: true, checkForUpdates: true, updateChannel: Channel.Stable, timeout: 30, verifyTls: true, collection: '', environment: ''}; // readable at once, unlike the signal

const [settings, show] = createSignal<Settings>(saved);
const [dark, setDark] = createSignal(true);
const [settingsError, setError] = createSignal('');
export {settings, dark, settingsError};

function apply(next: Settings) {
    saved = next;
    const isDark = next.theme === Theme.ThemeSystem ? systemDark.matches : next.theme === Theme.ThemeDark;
    // theme/<palette>.css, or the rule of an installed theme, colours the window by this attribute
    document.documentElement.dataset.theme = paletteToDraw(isDark, isDark ? next.darkPalette : next.lightPalette, installedNow());
    setMotion(next.animations);
    show(next);
    setDark(isDark);
}

systemDark.addEventListener('change', () => apply(saved));

/** The palette that the dark or the light theme is drawn in. */
export const palette = (dark: boolean) => paletteToDraw(dark, dark ? settings().darkPalette : settings().lightPalette, themes());

/** Read the installed themes again, and draw the window in what is there now. */
export async function loadThemes() {
    await readThemes();
    apply(saved);
}

export async function loadSettings() {
    // the themes first, or the window would be drawn in Wayfare's own colours for a moment
    const reading = readThemes();
    try {
        const loaded = await SettingsService.Load();
        await reading;
        apply(loaded);
    } catch (error) {
        setError(`Settings could not be loaded. ${error}`);
    }
}

/** Change some settings and save them. It resolves to whether they were saved. */
export async function changeSettings(change: Partial<Settings>): Promise<boolean> {
    apply({...saved, ...change});
    try {
        await SettingsService.Save(saved);
        setError('');
        return true;
    } catch (error) {
        setError(`Settings could not be saved. ${error}`);
        return false;
    }
}
