import {For, Show} from "solid-js";
import {Button} from "../design-system";
import {closeDialog, type Question} from "./dialogs";

/** Says what happened, with any notes to read, and waits for OK. */
export function Notice(props: {question: Question<'notice'>}) {
    return (
        <div class="flex flex-col gap-3">
            <p class="break-words select-text">{props.question.message}</p>
            <Show when={props.question.notes.length}>
                <ul class="flex list-disc flex-col gap-1 pl-4 type-small break-words text-warning select-text">
                    <For each={props.question.notes}>{(note) => <li>{note}</li>}</For>
                </ul>
            </Show>
            <div class="flex justify-end">
                <Button variant="primary" data-autofocus onClick={closeDialog}>OK</Button>
            </div>
        </div>
    );
}
