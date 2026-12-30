import {createSignal, Show} from "solid-js";
import {Button, ErrorText, IconName, Spotlight, Text} from "../design-system";
import {NotesOf, openNotes} from "../dialogs/dialogs";
import {Command} from "../extensions/Command";
import {DownloadBar} from "./DownloadBar";
import {StepButton} from "./StepButton";
import {notes, update, UpdateState, view} from "./updates";

/** The new version, in About: its title, how far it is, and the button for the next step. */
export function UpdateNews() {
    const [copyError, setCopyError] = createSignal('');

    const about = () => (
        <Show when={!view().problem} fallback={<ErrorText>{view().problem}</ErrorText>}>
            <Show
                when={update().state === UpdateState.Downloading}
                fallback={<Text variant="small" tone="muted">{view().about ?? notes().title}</Text>}
            >
                <span class="flex items-center gap-2">
                    <DownloadBar wide/>
                    <Text variant="small" tone="muted">{update().percent}%</Text>
                </span>
            </Show>
        </Show>
    );

    return (
        <>
            <Spotlight icon={IconName.Upgrade} title={<span role="status">{view().text}</span>} about={about()}>
                <Button size="sm" variant="outline" onClick={() => openNotes(NotesOf.Update)}>What's new</Button>
                <Show when={view().button}><StepButton/></Show>
            </Spotlight>
            <Show when={view().note}><Text as="p" tone="muted">{view().note}</Text></Show>
            <Show when={view().command}>
                {(line) => <Command line={line()} copyLabel="Copy the command" onError={setCopyError}/>}
            </Show>
            <Show when={copyError()}><ErrorText>{copyError()}</ErrorText></Show>
        </>
    );
}
