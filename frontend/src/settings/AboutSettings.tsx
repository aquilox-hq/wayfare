import {System} from "@wailsio/runtime";
import {createSignal, onSettled} from "solid-js";
import {Bar, Logo, Text} from "../design-system";

const systemNames: Record<string, string> = {darwin: 'macOS', windows: 'Windows', linux: 'Linux'};
const UNKNOWN = '—';

/** What this copy of the app is: the things asked for in a bug report. */
export function AboutSettings() {
    const [platform, setPlatform] = createSignal(UNKNOWN);

    onSettled(() => {
        System.Environment().then(
            (environment) => setPlatform(`${systemNames[environment.OS] ?? environment.OS} (${environment.Arch})`),
            () => setPlatform(UNKNOWN),
        );
    });

    return (
        <div class="flex flex-col gap-4">
            <div class="flex flex-col items-start gap-2">
                <Logo/>
                <Text as="p" tone="muted">A desktop API client for macOS, Windows and Linux.</Text>
            </div>
            <Bar as="dl" edge="top" class="grid grid-cols-[80px_1fr] gap-y-2 pt-4">
                <Text as="dt" tone="muted">Version</Text>
                <Text as="dd" variant="code" select>{__APP_VERSION__}</Text>
                <Text as="dt" tone="muted">Platform</Text>
                <Text as="dd" variant="code" select>{platform()}</Text>
                <Text as="dt" tone="muted">License</Text>
                <Text as="dd" variant="code" select>GPL-3.0-or-later</Text>
            </Bar>
        </div>
    );
}
