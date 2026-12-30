import {Browser} from "@wailsio/runtime";
import {createSignal, For, Show} from "solid-js";
import {Bar, Button, Code, ErrorText, IconName, Modal, Spotlight, StatusDot, Text} from "../design-system";
import {closeNotes, NotesOf, notesDialog} from "../dialogs/dialogs";
import {failedWith} from "../lib/errors";
import {dayOf} from "../lib/format";
import {releasePage} from "../lib/links";
import type {Piece} from "../lib/releaseNotes";
import {UpdateAction} from "../lib/updates";
import {StepButton} from "./StepButton";
import {currentNotes, notes as updateNotes, update, view} from "./updates";

/** What is new in the version in use, or in the one that the app can be updated to. */
export function NotesDialog() {
    const [error, setError] = createSignal('');
    const current = () => notesDialog() === NotesOf.Current;
    const version = () => (current() ? __APP_VERSION__ : update().version);
    const notes = () => (current() ? currentNotes : updateNotes());
    const name = () => `Wayfare ${version()}`;
    const about = () => {
        const parts = current() ? ['The version you have'] : [update().published && dayOf(update().published), `You have ${__APP_VERSION__}`];
        return [notes().title && name(), ...parts].filter(Boolean).join(' · ');
    };

    const open = async (url: string) => {
        setError('');
        try {
            await Browser.OpenURL(url);
        } catch (reason) {
            setError(failedWith('Could not open the page.', reason));
        }
    };

    // The version in use has no next step. Cancel is left to About, as here it would read as closing the dialog.
    const step = () => !current() && view().button?.action !== UpdateAction.Cancel && view().button;

    // the notes come from outside the app, so they are drawn as text, never as markup
    const drawn = (piece: Piece) => {
        if (piece.url) return <Button variant="link" onClick={() => void open(piece.url!)}>{piece.text}</Button>;
        if (piece.code) return <Code code={piece.text}/>;
        return piece.bold ? <Text variant="strong" tone="default">{piece.text}</Text> : piece.text;
    };

    return (
        <Modal title="What's new" icon={IconName.Upgrade} size="lg" open={notesDialog() !== null && version() !== ''} onClose={closeNotes}>
            <Spotlight band icon={IconName.Upgrade} title={notes().title || name()} about={<Text variant="small" tone="muted">{about()}</Text>}/>
            <div class="flex max-h-[min(400px,50vh)] flex-col gap-3 overflow-auto p-4 select-text">
                <Show when={notes().news.length} fallback={<Text as="p" tone="muted">Read what is new in the full notes, on GitHub.</Text>}>
                    <Text as="h3" variant="label" tone="muted">{notes().heading}</Text>
                    <ul class="flex flex-col gap-3">
                        <For each={notes().news}>
                            {(item) => (
                                <li class="flex gap-3">
                                    <span class="flex h-5 flex-none items-center"><StatusDot variant="accent"/></span>
                                    <span class="flex min-w-0 flex-col">
                                        <Show when={item.title}><Text variant="strong">{item.title}</Text></Show>
                                        <Text tone="muted"><For each={item.text}>{drawn}</For></Text>
                                    </span>
                                </li>
                            )}
                        </For>
                    </ul>
                </Show>
            </div>
            <Bar edge="top" class="flex items-center gap-2 p-4">
                <span class="mr-auto flex min-w-0 flex-col items-start">
                    <Button variant="link" external onClick={() => void open(releasePage(version()))}>Full notes</Button>
                    <Show when={error()}><ErrorText>{error()}</ErrorText></Show>
                </span>
                <Button onClick={closeNotes}>{step() ? 'Later' : 'Close'}</Button>
                <Show when={step()}><StepButton onPress={closeNotes}/></Show>
            </Bar>
        </Modal>
    );
}
