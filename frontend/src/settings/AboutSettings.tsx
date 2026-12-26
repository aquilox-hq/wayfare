import {Browser, Clipboard, System} from "@wailsio/runtime";
import {createSignal, For, onSettled, Show} from "solid-js";
import {Bar, Button, ErrorText, Logo, Switch, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {RELEASES, REPORT_PROBLEM, SOURCE, WEBSITE} from "../lib/links";
import {systemText} from "../lib/system";
import {getsUpdates} from "../updates/updates";
import {VersionStatus} from "../updates/VersionStatus";
import {changeSettings, settings} from "./settings";

const UNKNOWN = '—';

const links = [
    {label: 'Website', url: WEBSITE},
    {label: 'Report a problem', url: REPORT_PROBLEM},
    {label: 'Release notes', url: RELEASES},
    {label: 'Source code', url: SOURCE},
];

/** What this copy of the app is: the things asked for in a bug report, and where to send one. */
export function AboutSettings() {
    const [platform, setPlatform] = createSignal(UNKNOWN);
    const [error, setError] = createSignal('');

    onSettled(() => {
        System.Environment().then(
            (environment) => setPlatform(systemText(environment)),
            () => setPlatform(UNKNOWN),
        );
    });

    const attempt = async (work: Promise<void>, problem: string) => {
        setError('');
        try {
            await work;
        } catch (reason) {
            setError(failedWith(problem, reason));
        }
    };
    const copy = () => void attempt(Clipboard.SetText(`Wayfare ${__APP_VERSION__}\nPlatform: ${platform()}`), 'Could not copy.');
    const open = (url: string) => void attempt(Browser.OpenURL(url), 'Could not open the page.');

    return (
        <div class="flex flex-col gap-4">
            <div class="flex items-start justify-between gap-4">
                <div class="flex flex-col items-start gap-2">
                    <Logo/>
                    <Text as="p" tone="muted">A desktop API client for macOS, Windows and Linux.</Text>
                </div>
                <Button size="sm" variant="outline" class="flex-none" title="Copy the version and platform, for a bug report" onClick={copy}>Copy details</Button>
            </div>
            <Show when={error()}>
                <ErrorText>{error()}</ErrorText>
            </Show>
            <Bar as="dl" edge="top" class="grid grid-cols-[80px_1fr] gap-y-2 pt-4">
                <Text as="dt" tone="muted">Version</Text>
                <dd class="min-w-0"><VersionStatus/></dd>
                <Text as="dt" tone="muted">Platform</Text>
                <Text as="dd" variant="code" select>{platform()}</Text>
                <Text as="dt" tone="muted">License</Text>
                <Text as="dd" variant="code" select>GPL-3.0-or-later</Text>
                <Text as="dt" tone="muted">Links</Text>
                <dd class="flex flex-wrap gap-x-4 gap-y-2">
                    <For each={links}>
                        {(link) => <Button variant="link" onClick={() => open(link.url)}>{link.label}</Button>}
                    </For>
                </dd>
            </Bar>
            <Show when={getsUpdates()}>
                <Bar edge="top" class="pt-4">
                    <label class="flex items-center justify-between gap-4">
                        <span class="flex flex-col">
                            Check for updates automatically
                            <Text variant="small" tone="muted">When Wayfare starts, and once a day while it stays open. Nothing is downloaded until you ask for it.</Text>
                        </span>
                        <Switch class="flex-none" checked={settings().checkForUpdates} onChange={(e) => changeSettings({checkForUpdates: e.currentTarget.checked})}/>
                    </label>
                </Bar>
            </Show>
        </div>
    );
}
