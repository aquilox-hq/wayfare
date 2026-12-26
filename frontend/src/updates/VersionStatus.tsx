import {createSignal, Show} from "solid-js";
import {Button, ErrorText, Text} from "../design-system";
import {UpdateAction, updateView} from "../lib/updates";
import {Command} from "../settings/Command";
import {DownloadBar} from "./DownloadBar";
import {runUpdateAction, update, UpdateState} from "./updates";

/** The app's version in About, how an update to it is, and the button for what can be done. */
export function VersionStatus() {
    const view = () => updateView(update());
    const [copyError, setCopyError] = createSignal('');
    // the step that leads to the new version stands out
    const leads = () => view().button?.action === UpdateAction.Download || view().button?.action === UpdateAction.Restart;
    const press = () => {
        const action = view().button?.action;
        if (action) runUpdateAction(action);
    };

    return (
        <div class="flex flex-col gap-2">
            <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
                <Text variant="code" select>{__APP_VERSION__}</Text>
                <Show when={update().state === UpdateState.Downloading}><DownloadBar/></Show>
                <Show when={view().text}><Text role="status">{view().text}</Text></Show>
                {/* one button for every step, so that it keeps the focus as its label changes */}
                <Show when={view().button}>
                    {(button) => (
                        <Button size="xs" variant={leads() ? 'primary' : 'outline'} aria-disabled={button().action ? undefined : 'true'} onClick={press}>
                            {button().label}
                        </Button>
                    )}
                </Show>
            </div>
            <Show when={view().problem}><ErrorText>{view().problem}</ErrorText></Show>
            <Show when={view().note}><Text as="p" tone="muted">{view().note}</Text></Show>
            <Show when={view().command}>
                {(line) => <Command line={line()} copyLabel="Copy the command" onError={setCopyError}/>}
            </Show>
            <Show when={copyError()}><ErrorText>{copyError()}</ErrorText></Show>
        </div>
    );
}
