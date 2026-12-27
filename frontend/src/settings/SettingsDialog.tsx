import {createSignal, Show} from "solid-js";
import type {JSX} from "@solidjs/web";
import {Bar, Divided, Dropdown, ErrorText, Highlight, IconName, Modal, panelId, Switch, Tabs, Text, ThemeCards, type ThemeChoice} from "../design-system";
import {SettingId} from "../dialogs/dialogs";
import {ExtensionFilter} from "../lib/extensions";
import {formatLimit} from "../lib/format";
import {paletteChoices} from "../lib/palettes";
import {changeSettings, palette, settings, settingsError, Theme} from "./settings";
import {themes} from "../extensions/themes";
import {AboutSettings} from "./AboutSettings";
import {ShortcutSettings} from "./ShortcutSettings";
import {ExtensionsPanel} from "../extensions/ExtensionsPanel";

enum Section {
    Appearance = 'Appearance',
    Requests = 'Requests',
    Extensions = 'Extensions',
    Shortcuts = 'Shortcuts',
    About = 'About',
}

const sectionOf: Record<SettingId, Section> = {
    [SettingId.Theme]: Section.Appearance,
    [SettingId.Animations]: Section.Appearance,
    [SettingId.ShowTiming]: Section.Appearance,
    [SettingId.FollowRedirects]: Section.Requests,
    [SettingId.ReuseConnections]: Section.Requests,
    [SettingId.Retries]: Section.Requests,
    [SettingId.Cookies]: Section.Requests,
    [SettingId.Timeout]: Section.Requests,
    [SettingId.VerifyTls]: Section.Requests,
    [SettingId.Extensions]: Section.Extensions,
    [SettingId.Updates]: Section.About,
};

const sectionIcons: Record<Section, IconName> = {
    [Section.Appearance]: IconName.Sun,
    [Section.Requests]: IconName.Send,
    [Section.Extensions]: IconName.Blocks,
    [Section.Shortcuts]: IconName.Keyboard,
    [Section.About]: IconName.Info,
};

const TABS = 'settings';

const themeNames: Record<ThemeChoice, Theme> = {System: Theme.ThemeSystem, Dark: Theme.ThemeDark, Light: Theme.ThemeLight};
const names = Object.keys(themeNames) as ThemeChoice[];

/** The picker of the palette the Dark or the Light card is drawn in, under it in place of its name. */
function PalettePicker(props: {dark: boolean; onMore: () => void}) {
    const palettes = () => paletteChoices(props.dark, themes());
    return (
        <Dropdown
            label={props.dark ? 'Dark theme colours' : 'Light theme colours'}
            ghost
            size="sm"
            value={Object.keys(palettes()).find((name) => palettes()[name] === palette(props.dark))!}
            options={Object.keys(palettes()).map((value) => ({value}))}
            onChange={(name) => changeSettings(props.dark ? {darkPalette: palettes()[name]} : {lightPalette: palettes()[name]})}
            action={{label: 'More themes', icon: IconName.Blocks, run: props.onMore}}
        />
    );
}

const RETRY_CHOICES = ['0', '1', '2', '3', '5'];
const TIMEOUT_CHOICES = [10, 30, 60, 300, 0]; // seconds; 0 is no limit

/** One setting. When pointed at, it blinks, stays highlighted and its control takes the focus. */
function Setting(props: {id: SettingId; pointed?: SettingId; children: JSX.Element}) {
    return (
        <div class="py-1">
            <Highlight
                id={props.id}
                on={props.pointed === props.id}
                class="-mx-2 p-2"
                data-autofocus={props.pointed === props.id ? '' : undefined}
            >
                {props.children}
            </Highlight>
        </div>
    );
}

export function SettingsDialog(props: {open: boolean; setting?: SettingId; shortcuts?: boolean; onClose: () => void}) {
    // Worked out again each time Settings opens or closes, so the section last looked at is not kept.
    const [section, setSection] = createSignal<Section>(() => (props.shortcuts ? Section.Shortcuts : props.setting ? sectionOf[props.setting] : Section.Appearance));

    const [extensionFilter, setExtensionFilter] = createSignal(ExtensionFilter.Tools);

    const moreThemes = () => {
        setExtensionFilter(ExtensionFilter.Themes);
        setSection(Section.Extensions);
        // the dropdown that was pressed is hidden now, so the focus goes to the tab of what is shown
        requestAnimationFrame(() => document.querySelector<HTMLElement>(`[role="tab"][aria-controls="${panelId(TABS, Section.Extensions)}"]`)?.focus());
    };

    return (
        <Modal title="Settings" icon={IconName.Settings} size="lg" sidebar open={props.open} onClose={props.onClose}>
            <div class="flex h-120">
                <Bar edge="right" surface="surface" class="w-40 flex-none p-2">
                    <Tabs
                        name={TABS}
                        label="Settings sections"
                        vertical
                        value={section()}
                        onChange={setSection}
                        // what is not a setting of the app is a group at the foot
                        tabs={Object.values(Section).map((id) => ({id, label: id, icon: sectionIcons[id], end: id === Section.Extensions}))}
                    />
                </Bar>
                <Bar edge="none" surface="well-soft" class="min-w-0 flex-1 overflow-auto p-4">
                    <Show when={settingsError()}>
                        <ErrorText class="pb-3">{settingsError()}</ErrorText>
                    </Show>

                    <Divided id={panelId(TABS, Section.Appearance)} role="tabpanel" aria-label={Section.Appearance} hidden={section() !== Section.Appearance}>
                        <Setting id={SettingId.Theme} pointed={props.setting}>
                            <p>Theme</p>
                            {/* padded so that the chosen card's outline has room */}
                            <div class="p-1 pt-3">
                                <ThemeCards
                                    name="theme"
                                    label="Theme"
                                    value={names.find((name) => themeNames[name] === settings().theme) ?? 'Dark'}
                                    onChange={(name) => changeSettings({theme: themeNames[name]})}
                                    darkPalette={palette(true)}
                                    lightPalette={palette(false)}
                                    // System has no picker: it follows the other two
                                    below={(choice) => (choice === 'System' ? undefined : <PalettePicker dark={choice === 'Dark'} onMore={moreThemes}/>)}
                                />
                            </div>
                        </Setting>
                        <Setting id={SettingId.Animations} pointed={props.setting}>
                            <label class="flex items-center justify-between gap-4">
                                <span class="flex flex-col">
                                    Animations
                                    <Text variant="small" tone="muted">Short fades and movements. They are also off when your computer asks for reduced motion.</Text>
                                </span>
                                <Switch class="flex-none" checked={settings().animations} onChange={(e) => changeSettings({animations: e.currentTarget.checked})}/>
                            </label>
                        </Setting>
                        <Setting id={SettingId.ShowTiming} pointed={props.setting}>
                            <label class="flex items-center justify-between gap-4">
                                <span class="flex flex-col">
                                    Timing chart
                                    <Text variant="small" tone="muted">Shows where the time of a send went above the response body. The total time stays in the status line.</Text>
                                </span>
                                <Switch class="flex-none" checked={settings().showTiming} onChange={(e) => changeSettings({showTiming: e.currentTarget.checked})}/>
                            </label>
                        </Setting>
                    </Divided>

                    <Divided id={panelId(TABS, Section.Requests)} role="tabpanel" aria-label={Section.Requests} hidden={section() !== Section.Requests}>
                        <Setting id={SettingId.FollowRedirects} pointed={props.setting}>
                            <label class="flex items-center justify-between gap-4">
                                <span class="flex flex-col">
                                    Follow redirects
                                    <Text variant="small" tone="muted">When off, a 3xx response is shown as it arrives.</Text>
                                </span>
                                <Switch class="flex-none" checked={settings().followRedirects} onChange={(e) => changeSettings({followRedirects: e.currentTarget.checked})}/>
                            </label>
                        </Setting>
                        <Setting id={SettingId.ReuseConnections} pointed={props.setting}>
                            <label class="flex items-center justify-between gap-4">
                                <span class="flex flex-col">
                                    Reuse connections
                                    <Text variant="small" tone="muted">
                                        Keeps a server's connection open for the next request, as browsers do. DNS, TCP and TLS then do not happen, so are not timed.
                                    </Text>
                                </span>
                                <Switch class="flex-none" checked={settings().reuseConnections} onChange={(e) => changeSettings({reuseConnections: e.currentTarget.checked})}/>
                            </label>
                        </Setting>
                        <Setting id={SettingId.Cookies} pointed={props.setting}>
                            <label class="flex items-center justify-between gap-4">
                                <span class="flex flex-col">
                                    Cookies
                                    <Text variant="small" tone="muted">
                                        Keeps the cookies servers set, for each collection, and sends them back. They are gone when Wayfare quits.
                                    </Text>
                                </span>
                                <Switch class="flex-none" checked={settings().cookies} onChange={(e) => changeSettings({cookies: e.currentTarget.checked})}/>
                            </label>
                        </Setting>
                        <Setting id={SettingId.Timeout} pointed={props.setting}>
                            <div class="flex items-center justify-between gap-4">
                                <div>
                                    <p>Timeout</p>
                                    <Text as="p" variant="small" tone="muted">How long one send may take, redirects and body included.</Text>
                                </div>
                                <Dropdown
                                    label="Timeout"
                                    class="min-w-26 flex-none"
                                    value={formatLimit(settings().timeout)}
                                    options={TIMEOUT_CHOICES.map((seconds) => ({value: formatLimit(seconds)}))}
                                    onChange={(shown) => changeSettings({timeout: TIMEOUT_CHOICES.find((seconds) => formatLimit(seconds) === shown)!})}
                                />
                            </div>
                        </Setting>
                        <Setting id={SettingId.VerifyTls} pointed={props.setting}>
                            <label class="flex items-center justify-between gap-4">
                                <span class="flex flex-col">
                                    Verify TLS certificates
                                    <Text variant="small" tone="muted">
                                        Turn off only to reach a server with a self-signed certificate. Anyone on the way can then read what you send, tokens included.
                                    </Text>
                                </span>
                                <Switch class="flex-none" checked={settings().verifyTls} onChange={(e) => changeSettings({verifyTls: e.currentTarget.checked})}/>
                            </label>
                        </Setting>
                        <Setting id={SettingId.Retries} pointed={props.setting}>
                            <div class="flex items-center justify-between gap-4">
                                <div>
                                    <p>Retries</p>
                                    <Text as="p" variant="small" tone="muted">
                                        After no response or a 429, 502, 503 or 504. A retried POST may run twice.
                                    </Text>
                                </div>
                                <Dropdown
                                    label="Retries"
                                    class="min-w-18 flex-none"
                                    value={String(settings().retries)}
                                    options={RETRY_CHOICES.map((value) => ({value}))}
                                    onChange={(value) => changeSettings({retries: Number(value)})}
                                />
                            </div>
                        </Setting>
                    </Divided>

                    <div id={panelId(TABS, Section.Extensions)} role="tabpanel" aria-label={Section.Extensions} hidden={section() !== Section.Extensions}>
                        <ExtensionsPanel shown={props.open && section() === Section.Extensions} pointed={props.setting === SettingId.Extensions} filter={extensionFilter()} onFilter={setExtensionFilter}/>
                    </div>

                    <div id={panelId(TABS, Section.Shortcuts)} role="tabpanel" aria-label={Section.Shortcuts} hidden={section() !== Section.Shortcuts}>
                        <ShortcutSettings/>
                    </div>

                    <div id={panelId(TABS, Section.About)} role="tabpanel" aria-label={Section.About} hidden={section() !== Section.About}>
                        <AboutSettings/>
                    </div>
                </Bar>
            </div>
        </Modal>
    );
}
