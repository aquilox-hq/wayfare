import {createSignal, onSettled, Show, untrack} from "solid-js";
import {currentCollection} from "../collections/collections";
import {rename} from "../collections/collectionFiles";
import {Button, ErrorText, Field, Input, ModalActions} from "../design-system";
import {closeDialog, type Question} from "./dialogs";
import {saveNew} from "../request/saving";
import {close, destination, state} from "../request/store";
import {focusShownTab} from "../shell/RequestTabs";
import {focusRequestRow} from "../collections/Sidebar";
import {createFolderChoice, FolderPicker} from "./FolderPicker";
import {createFormAction} from "./formAction";

/** Name a tab that has never been saved, and where it goes; or rename a request. */
export function NameForm(props: {question: Question<'save'> | Question<'rename'>}) {
    let input!: HTMLInputElement;
    // The form is built anew each time it opens, so these are read once.
    const [name, setName] = createSignal(untrack(() => props.question.name));
    const folder = createFolderChoice(untrack(() => {
        const question = props.question;
        const request = question.kind === 'save' ? state.open.find((r) => r.id === question.id) : undefined;
        return request && destination(request)?.folder;
    }));
    const action = createFormAction();
    const saving = () => props.question.kind === 'save';
    const missing = () => !name().trim() || (saving() && folder.missing());

    // For a dialog that was open already, asking something else.
    onSettled(() => input.select());

    const submit = (e: SubmitEvent) => {
        e.preventDefault();
        if (missing()) return;
        const question = props.question;
        void action.run(async () => {
            if (question.kind === 'save') {
                await saveNew(question.id, name().trim(), folder.folder());
                closeDialog();
                if (question.thenClose) {
                    close(question.id);
                    focusShownTab();
                }
            } else {
                const path = await rename(question, name().trim());
                closeDialog();
                if (question.id === undefined && path) focusRequestRow(path);
            }
        });
    };

    return (
        <form class="flex flex-col gap-3" onSubmit={submit}>
            <Field label="Name">
                <Input ref={input} data-autofocus value={name()} onInput={(e) => setName(e.currentTarget.value)}/>
            </Field>
            <Show when={saving()}>
                <FolderPicker value={folder} collection={currentCollection()}/>
            </Show>
            <Show when={action.error()}>
                <ErrorText>{action.error()}</ErrorText>
            </Show>
            <ModalActions>
                <Button onClick={closeDialog}>Cancel</Button>
                <Button type="submit" variant="primary" disabled={action.busy() || missing()}>{saving() ? 'Save' : 'Rename'}</Button>
            </ModalActions>
        </form>
    );
}
