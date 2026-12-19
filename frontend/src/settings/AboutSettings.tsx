import {System} from "@wailsio/runtime";
import {createSignal, onSettled} from "solid-js";
import {Logo} from "../design-system";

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
                <p class="text-muted">A desktop API client for macOS, Windows and Linux.</p>
            </div>
            <dl class="grid grid-cols-[80px_1fr] gap-y-2 border-t border-border pt-4">
                <dt class="text-muted">Version</dt>
                <dd class="type-code select-text">{__APP_VERSION__}</dd>
                <dt class="text-muted">Platform</dt>
                <dd class="type-code select-text">{platform()}</dd>
                <dt class="text-muted">License</dt>
                <dd class="type-code select-text">GPL-3.0-or-later</dd>
            </dl>
        </div>
    );
}
