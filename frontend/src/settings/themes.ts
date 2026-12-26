// The installed themes. Go keeps their files; this holds them for the screen, and
// puts their colours in a stylesheet of their own.
import {createSignal} from "solid-js";
import {ThemeService} from "../../bindings/wayfare/internal/services/themes";
import type {Theme} from "../../bindings/wayfare/internal/core/themes";
import type {Installed} from "../../bindings/wayfare/internal/store/themes";
import {themeRule} from "../design-system/theme/themeRule";
import {failedWith} from "../lib/errors";

let current: Installed[] = []; // readable at once, unlike the signal
const [themes, show] = createSignal<Installed[]>(current);
const [themesError, setThemesError] = createSignal('');
export {themes, themesError};

/** The installed themes as they are now, for code that runs right after they changed. */
export const installedNow = () => current;

const sheet = document.createElement('style');
// apart from the others, as a theme that is only looked at is not one to use
const previewSheet = document.createElement('style');
document.head.append(sheet, previewSheet);

/** The `data-theme` of the theme being looked at. No theme can have it as its ID, which holds no ~. */
export const PREVIEW = '~preview';

/** Give the preview the colours of a theme, installed or not. */
export function previewTheme(theme: Theme) {
    previewSheet.textContent = themeRule({...theme, id: PREVIEW});
}

/** Read the themes again, as their folders can change outside the app. */
export async function readThemes() {
    try {
        current = (await ThemeService.List()) ?? [];
        setThemesError('');
    } catch (error) {
        setThemesError(failedWith('Could not read the installed themes.', error));
        return;
    }
    sheet.textContent = current.filter((theme) => !theme.problem).map(({theme}) => themeRule(theme)).join('\n');
    show(current);
}
