import {createSignal, Show} from "solid-js";
import {Button, ErrorText, Icon, IconName, StatusIcon, Text} from "../design-system";
import {UpdateAction, updateView} from "../lib/updates";
import {Command} from "../extensions/Command";
import {DownloadBar} from "./DownloadBar";
import {runUpdateAction, update, UpdateState} from "./updates";

/** How an update to the app is, in About, and the button for what can be done. */
export function UpdateStatus() {
    const view = () => updateView(update());
    const is = (state: UpdateState) => update().state === state;
    const [copyError, setCopyError] = createSignal('');
    // the step that leads to the new version stands out
    const leads = () => view().button?.action === UpdateAction.Download || view().button?.action === UpdateAction.Restart;
    const press = () => {
        const action = view().button?.action;
        if (action) runUpdateAction(action);
    };

    return (
        <div class="flex flex-col gap-2">
            <div class="flex min-h-9 items-center justify-between gap-6">
                <div class="flex min-w-0 items-center gap-2">
                    <Show when={is(UpdateState.Checking)}>
                        <Icon name={IconName.Spinner} size="sm" tone="muted" class="animate-spin motion-reduce:animate-none"/>
                    </Show>
                    <Show when={is(UpdateState.Latest)}><StatusIcon variant="success"/></Show>
                    <Show when={is(UpdateState.Downloading)}><DownloadBar/></Show>
                    <Show when={view().text}>
                        <Text role="status" variant="strong" tone={is(UpdateState.Latest) ? 'success' : is(UpdateState.Checking) ? 'muted' : 'default'}>{view().text}</Text>
                    </Show>
                    <Show when={view().problem}><ErrorText>{view().problem}</ErrorText></Show>
                </div>
                {/* one button for every step, so that it keeps the focus as its label changes */}
                <Show when={view().button}>
                    {(button) => (
                        <Button class="flex-none" variant={leads() ? 'primary' : 'outline'} external={button().action === UpdateAction.Releases} aria-disabled={button().action ? undefined : 'true'} onClick={press}>
                            {button().label}
                        </Button>
                    )}
                </Show>
            </div>
            <Show when={view().note}><Text as="p" tone="muted">{view().note}</Text></Show>
            <Show when={view().command}>
                {(line) => <Command line={line()} copyLabel="Copy the command" onError={setCopyError}/>}
            </Show>
            <Show when={copyError()}><ErrorText>{copyError()}</ErrorText></Show>
        </div>
    );
}
