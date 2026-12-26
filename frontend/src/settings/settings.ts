// The user's settings. Go keeps them on disk; this holds them for the screen
// and applies them.
import {createSignal} from "solid-js";
import {SettingsService} from "../../bindings/wayfare/internal/services/settings";
import {Palette} from "../../bindings/wayfare/internal/core/themes";
import {Theme, type Settings} from "../../bindings/wayfare/internal/store/settings";
import {setMotion} from "../design-system/tokens/motion";

export {Palette, Theme};

const systemDark = window.matchMedia('(prefers-color-scheme: dark)');

// What Go starts with, until the saved settings arrive.
let saved: Settings = {theme: Theme.ThemeDark, darkPalette: Palette.PaletteDark, lightPalette: Palette.PaletteLight, animations: true, showTiming: true, followRedirects: true, retries: 0, reuseConnections: false, cookies: true, checkForUpdates: true, timeout: 30, verifyTls: true, collection: '', environment: ''}; // readable at once, unlike the signal

const [settings, show] = createSignal<Settings>(saved);
const [dark, setDark] = createSignal(true);
const [settingsError, setError] = createSignal('');
export {settings, dark, settingsError};

function apply(next: Settings) {
    saved = next;
    const isDark = next.theme === Theme.ThemeSystem ? systemDark.matches : next.theme === Theme.ThemeDark;
    // theme/<palette>.css colours the window by this attribute
    document.documentElement.dataset.theme = isDark ? next.darkPalette : next.lightPalette;
    setMotion(next.animations);
    show(next);
    setDark(isDark);
}

systemDark.addEventListener('change', () => apply(saved));

export async function loadSettings() {
    try {
        apply(await SettingsService.Load());
    } catch (error) {
        setError(`Settings could not be loaded. ${error}`);
    }
}

export function changeSettings(change: Partial<Settings>) {
    apply({...saved, ...change});
    SettingsService.Save(saved).then(
        () => setError(''),
        (error) => setError(`Settings could not be saved. ${error}`),
    );
}
