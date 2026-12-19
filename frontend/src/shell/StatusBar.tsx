import {createSignal, Show} from "solid-js";
import {Icon, IconName, openContextMenu, SEPARATOR, StatusDot, type MenuItem} from "../design-system";
import {openEnvironmentsAt, openSettings, openShortcuts, SettingId} from "../dialogs/dialogs";
import {changeSettings, dark, settings, Theme} from "../settings/settings";
import {storedCookies} from "../request/cookies";
import {justSaved} from "../request/saving";
import {active, holdsWork} from "../request/store";
import {CookieDialog} from "../dialogs/CookieDialog";
import {Scripted} from "../environments/ScriptedVariables";

function openPreferences(e: MouseEvent) {
    const box = (e.currentTarget as HTMLElement).getBoundingClientRect();
    const items: MenuItem[] = [
        {label: 'Keyboard shortcuts', icon: IconName.Keyboard, run: openShortcuts},
        {label: 'Global variables', icon: IconName.Globe, run: () => openEnvironmentsAt(Scripted.Globals)},
        {label: 'Collection variables', icon: IconName.Library, run: () => openEnvironmentsAt(Scripted.Collection)},
        SEPARATOR,
        {
            label: dark() ? 'Switch to light theme' : 'Switch to dark theme',
            icon: dark() ? IconName.Sun : IconName.Moon,
            run: () => changeSettings({theme: dark() ? Theme.ThemeLight : Theme.ThemeDark}),
        },
    ];
    openContextMenu(box.right, box.top - 4, items, true);
}

export function StatusBar() {
    const [cookiesOpen, setCookiesOpen] = createSignal(false);

    return (
        <>
            <footer class="flex h-[26px] flex-none items-center gap-4 border-t border-border bg-surface px-4 type-small text-muted">
                <span class="flex items-center gap-2" role="status">
                    {/* changes made since saving matter more than the news that it was saved */}
                    <Show
                        when={holdsWork(active())}
                        fallback={
                            <Show when={justSaved() === active().id}>
                                <span class="flex items-center gap-2 motion-safe:animate-fade">
                                    <Icon name={IconName.Check} size="sm" class="text-success"/>
                                    Saved
                                </span>
                            </Show>
                        }
                    >
                        <StatusDot variant="muted"/>
                        Unsaved changes
                    </Show>
                </span>
                {/* said for as long as it lasts, as it is easy to forget */}
                <Show when={!settings().verifyTls}>
                    <button type="button" class="focus-ring text-warning" title="Change in Settings" onClick={() => openSettings(SettingId.VerifyTls)}>
                        TLS certificates not verified
                    </button>
                </Show>
                <span class="ml-auto">
                    <Show when={storedCookies().cookies?.length}>
                        {(count) => (
                            <button
                                type="button"
                                class="focus-ring hover:text-foreground"
                                aria-haspopup="dialog"
                                title={`Stored for ${storedCookies().site} and sent with this request`}
                                onClick={() => setCookiesOpen(true)}
                            >
                                {count() === 1 ? '1 cookie' : `${count()} cookies`}
                            </button>
                        )}
                    </Show>
                </span>
                <button type="button" class="focus-ring -mr-2 flex h-5 w-8 items-center justify-center rounded-sm hover:text-foreground" aria-label="Preferences" aria-haspopup="menu" title="Preferences" onClick={openPreferences}>
                    <Icon name={IconName.Sliders}/>
                </button>
            </footer>
            <CookieDialog open={cookiesOpen()} onClose={() => setCookiesOpen(false)}/>
        </>
    );
}
