import {createSignal, Show} from "solid-js";
import {foldersOf} from "../collections/collections";
import {Dropdown, Field, Input, Text} from "../design-system";

const NO_FOLDER = 'No folder';
const NEW_FOLDER = 'New folder…';

/** The folder being picked: one there is, a new one by name, or none (""). */
export function createFolderChoice(initial = '') {
    const [choice, setChoice] = createSignal(initial || NO_FOLDER);
    const [typed, setTyped] = createSignal('');
    return {
        choice,
        setChoice,
        typed,
        setTyped,
        isNew: () => choice() === NEW_FOLDER,
        folder: () => (choice() === NEW_FOLDER ? typed().trim() : choice() === NO_FOLDER ? '' : choice()),
        /** A new folder was asked for and has no name yet. */
        missing: () => choice() === NEW_FOLDER && !typed().trim(),
    };
}

export function FolderPicker(props: {value: ReturnType<typeof createFolderChoice>; collection: string}) {
    return (
        <>
            <div class="flex flex-col gap-2">
                <Text variant="small" tone="muted">Folder in {props.collection}</Text>
                <Dropdown
                    label="Folder"
                    value={props.value.choice()}
                    options={[NO_FOLDER, ...foldersOf(props.collection), NEW_FOLDER].map((value) => ({value}))}
                    onChange={props.value.setChoice}
                />
            </div>
            <Show when={props.value.isNew()}>
                <Field label="Folder name">
                    <Input value={props.value.typed()} onInput={(e) => props.value.setTyped(e.currentTarget.value)}/>
                </Field>
            </Show>
        </>
    );
}
