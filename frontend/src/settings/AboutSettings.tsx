import {Browser, System} from "@wailsio/runtime";
import {createSignal, For, onSettled, Show} from "solid-js";
import {ActionRow, Bar, ErrorText, Icon, IconName, ListRowButton, Logo, PageSection, Segmented, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {AGENT_SAFETY, CLI_GUIDE, LICENSE, MCP_GUIDE, PRIVACY_POLICY, RELEASES, REPORT_PROBLEM, SCRIPTS_GUIDE, SOURCE, WEBSITE} from "../lib/links";
import {systemText} from "../lib/system";
import {changeChannel, channelLocked, getsUpdates} from "../updates/updates";
import {UpdateStatus} from "../updates/UpdateStatus";
import {Channel, changeSettings, settings} from "./settings";
import {SwitchSetting} from "./SwitchSetting";

const UNKNOWN = '—';

const channels = {Stable: Channel.Stable, Beta: Channel.Beta};
type ChannelName = keyof typeof channels;
const channelNames = Object.keys(channels) as ChannelName[];

const sections = [
    {title: 'Privacy and safety', links: [
        {label: 'Privacy policy', url: PRIVACY_POLICY},
        {label: 'What AI agents can and cannot do', url: AGENT_SAFETY},
        {label: 'License', url: LICENSE},
    ]},
    {title: 'Guides', links: [
        {label: 'Write scripts', url: SCRIPTS_GUIDE},
        {label: 'Let an AI agent use Wayfare', url: MCP_GUIDE},
        {label: 'Run collections from the command line', url: CLI_GUIDE},
    ]},
    {title: 'Wayfare', links: [
        {label: 'Website', url: WEBSITE},
        {label: 'Release notes', url: RELEASES},
        {label: 'Source code', url: SOURCE},
        {label: 'Report a problem', url: REPORT_PROBLEM},
    ]},
];

/** What this copy of the app is, whether it is up to date, and its pages on the web. */
export function AboutSettings() {
    const [platform, setPlatform] = createSignal(UNKNOWN);
    const [error, setError] = createSignal('');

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
            <Bar as="dl" edge="top" class="grid grid-cols-[80px_1fr] gap-y-1 pt-4">
                <Text as="dt" tone="muted">Version</Text>
                <Text as="dd" variant="code" select>{__APP_VERSION__}</Text>
                <Text as="dt" tone="muted">Platform</Text>
                <Text as="dd" variant="code" select>{platform()}</Text>
                <Text as="dt" tone="muted">License</Text>
                <Text as="dd" variant="code" select>GPL-3.0-or-later</Text>
            </Bar>
            <Bar edge="top" class="flex flex-col gap-2 pt-4">
                <UpdateStatus/>
                <Show when={getsUpdates()}>
                    <ActionRow title="Update channel" about="Beta gets new versions earlier, and they may have more faults.">
                        <Segmented
                            name="update-channel"
                            label="Update channel"
                            value={channelNames.find((name) => channels[name] === settings().updateChannel)!}
                            options={channelNames}
                            grouped
                            disabled={channelLocked()}
                            onChange={(name) => void changeChannel(channels[name])}
                        />
                    </ActionRow>
                    <SwitchSetting
                        label="Check for updates automatically"
                        hint="When Wayfare starts, and once a day while it stays open. Nothing is downloaded until you ask for it."
                        on={settings().checkForUpdates}
                        onChange={(checkForUpdates) => changeSettings({checkForUpdates})}
                    />
                </Show>
            </Bar>
            <For each={sections}>
                {(section) => (
                    <PageSection title={section.title}>
                        {/* wider than the text by a row's padding, so that the labels line up with the rest */}
                        <div class="-mx-3 flex flex-col">
                            <For each={section.links}>
                                {(link) => (
                                    <ListRowButton size="item" class="flex items-center justify-between" onClick={() => void open(link.url)}>
                                        {link.label}
                                        <Icon name={IconName.ArrowOut} size="sm"/>
                                    </ListRowButton>
                                )}
                            </For>
                        </div>
                    </PageSection>
                )}
            </For>
            <Show when={error()}><ErrorText>{error()}</ErrorText></Show>
        </div>
    );
}
