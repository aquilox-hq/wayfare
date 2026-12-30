import {Browser, System} from "@wailsio/runtime";
import {createSignal, For, onSettled, Show} from "solid-js";
import {ActionList, ActionRow, Button, createKeepingFocus, Dropdown, ErrorText, Icon, IconName, ListRowButton, Logo, PageSection, Text} from "../design-system";
import {NotesOf, openNotes, settingsDialog} from "../dialogs/dialogs";
import {failedWith} from "../lib/errors";
import {PRIVACY_POLICY, RELEASES, REPORT_PROBLEM, SOURCE, WEBSITE} from "../lib/links";
import {systemText} from "../lib/system";
import {changeChannel, channelLocked, getsUpdates, view} from "../updates/updates";
import {UpdateNews} from "../updates/UpdateNews";
import {UpdateRow} from "../updates/UpdateRow";
import {Channel, changeSettings, settings} from "./settings";
import {SwitchSetting} from "./SwitchSetting";

const UNKNOWN = '—';

const channels = {Stable: Channel.Stable, Beta: Channel.Beta};
type ChannelName = keyof typeof channels;
const channelNames = Object.keys(channels) as ChannelName[];

const links = [
    {label: 'Website', url: WEBSITE},
    {label: 'Release notes', url: RELEASES},
    {label: 'Privacy policy', url: PRIVACY_POLICY},
    {label: 'Source code', url: SOURCE},
    {label: 'Report a problem', url: REPORT_PROBLEM},
];

/** What this copy of the app is, whether it is up to date, and its pages on the web. */
export function AboutSettings() {
    const [platform, setPlatform] = createSignal(UNKNOWN);
    const [error, setError] = createSignal('');
    let updates!: HTMLDivElement;
    const keepingFocus = createKeepingFocus(() => settingsDialog() !== null, () => updates);

    onSettled(() => {
        System.Environment().then(
            (environment) => setPlatform(systemText(environment)),
            () => setPlatform(UNKNOWN),
        );
    });

    const open = async (url: string) => {
        setError('');
        try {
            await Browser.OpenURL(url);
        } catch (reason) {
            setError(failedWith('Could not open the page.', reason));
        }
    };

    return (
        <div class="flex flex-col gap-4">
            <div class="flex flex-col items-start gap-1">
                <Logo large/>
                <Text as="p" tone="muted">A desktop API client for macOS, Windows and Linux.</Text>
            </div>
            <dl class="grid grid-cols-[80px_1fr] gap-y-1">
                <Text as="dt" tone="muted">Version</Text>
                <dd class="flex items-center gap-3">
                    <Text variant="code" select>{__APP_VERSION__}</Text>
                    {/* named with its version, as a new version has a What's new of its own */}
                    <Button variant="link" aria-label={`What's new in ${__APP_VERSION__}`} onClick={() => openNotes(NotesOf.Current)}>What's new</Button>
                </dd>
                <Text as="dt" tone="muted">Platform</Text>
                <Text as="dd" variant="code" select>{platform()}</Text>
                <Text as="dt" tone="muted">License</Text>
                <Text as="dd" variant="code" select>GPL-3.0-or-later</Text>
            </dl>
            <PageSection title="Updates">
                <Show when={getsUpdates()} fallback={<Text as="p" tone="muted">{view().note}</Text>}>
                    <div ref={updates} class="flex flex-col gap-2">
                        <Show when={view().news}><UpdateNews/></Show>
                        <ActionList label="Updates">
                            <Show when={!view().news}><UpdateRow keepingFocus={keepingFocus}/></Show>
                            <ActionRow as="li" title="Update channel" about="Beta gets new versions earlier, and they may have more faults.">
                                <Dropdown
                                    label="Update channel"
                                    size="sm"
                                    class="min-w-26"
                                    value={channelNames.find((name) => channels[name] === settings().updateChannel)!}
                                    options={channelNames.map((value) => ({value}))}
                                    disabled={channelLocked()}
                                    onChange={(name) => void changeChannel(channels[name])}
                                />
                            </ActionRow>
                            <li>
                                <SwitchSetting
                                    label="Check for updates automatically"
                                    hint="When Wayfare starts, and once a day. Nothing is downloaded until you ask."
                                    on={settings().checkForUpdates}
                                    onChange={(checkForUpdates) => changeSettings({checkForUpdates})}
                                />
                            </li>
                        </ActionList>
                    </div>
                </Show>
            </PageSection>
            <PageSection title="Links">
                {/* wider than the text by a row's padding, so that the labels line up with the rest */}
                <div class="-mx-3 grid grid-cols-2">
                    <For each={links}>
                        {(link) => (
                            <ListRowButton size="item" class="flex items-center justify-between" onClick={() => void open(link.url)}>
                                {link.label}
                                <Icon name={IconName.ArrowOut} size="sm"/>
                            </ListRowButton>
                        )}
                    </For>
                </div>
                <Show when={error()}><ErrorText>{error()}</ErrorText></Show>
            </PageSection>
        </div>
    );
}
