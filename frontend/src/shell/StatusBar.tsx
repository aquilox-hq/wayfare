import {createSignal, Show} from "solid-js";
import {Bar, BarButton, Icon, IconName, type MenuItem, SEPARATOR, StatusDot, textLook, toggleContextMenu} from "../design-system";
import {openEnvironmentsAt, openSettings, openShortcuts, SettingId} from "../dialogs/dialogs";
import {changeSettings, dark, settings, Theme} from "../settings/settings";
import {storedCookies} from "../request/cookies";
import {justSaved} from "../request/saving";
import {active, holdsWork} from "../request/store";
import {CookieDialog} from "../dialogs/CookieDialog";
import {CONSOLE_BUTTON, consoleOpen, consoleToggleLabel, toggleConsole} from "../console/console";
import {UpdateButton} from "../updates/UpdateButton";
import {Key} from "./shortcuts";
import {Scripted} from "../environments/ScriptedVariables";

function openPreferences(e: MouseEvent) {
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
    toggleContextMenu(e.currentTarget as HTMLElement, items, true);
}

export function StatusBar() {
    const [cookiesOpen, setCookiesOpen] = createSignal(false);

    return (
        <>
            <Bar as="footer" edge="top" surface="surface" class={['flex h-row flex-none items-center gap-4 px-4', textLook('small', 'muted')]}>
                <span class="flex items-center gap-2" role="status">
                    {/* changes made since saving matter more than the news that it was saved */}
                    <Show
                        when={holdsWork(active())}
                        fallback={
                            <Show when={justSaved() === active().id}>
                                <span class="flex items-center gap-2 motion-safe:animate-fade">
                                    <Icon name={IconName.Check} size="sm" tone="success"/>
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
                    <BarButton warning title="Change in Settings" onClick={() => openSettings(SettingId.VerifyTls)}>
                        TLS certificates not verified
                    </BarButton>
                </Show>
                <span class="ml-auto">
                    <Show when={storedCookies().cookies?.length}>
                        {(count) => (
                            <BarButton
                                aria-haspopup="dialog"
                                title={`Stored for ${storedCookies().site} and sent with this request`}
                                onClick={() => setCookiesOpen(true)}
                            >
                                {count() === 1 ? '1 cookie' : `${count()} cookies`}
                            </BarButton>
                        )}
                    </Show>
                </span>
                <UpdateButton/>
                <BarButton
                    id={CONSOLE_BUTTON}
                    class="flex items-center gap-1"
                    aria-pressed={consoleOpen() ? 'true' : 'false'}
                    title={`${consoleToggleLabel()} (${Key.Console})`}
                    onClick={toggleConsole}
                >
                    <Icon name={IconName.Terminal} size="sm"/>
                    Console
                </BarButton>
                <BarButton class="-mr-2 flex h-5 w-8 items-center justify-center" aria-label="Preferences" aria-haspopup="menu" title="Preferences" onClick={openPreferences}>
                    <Icon name={IconName.Sliders}/>
                </BarButton>
            </Bar>
            <CookieDialog open={cookiesOpen()} onClose={() => setCookiesOpen(false)}/>
        </>
    );
}
