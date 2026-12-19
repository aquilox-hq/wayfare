import {Show, untrack} from "solid-js";
import {move} from "../collections/collectionFiles";
import {Button, ErrorText, ModalActions} from "../design-system";
import {closeDialog, type Question} from "./dialogs";
import {focusRequestRow} from "../collections/Sidebar";
import {createFolderChoice, FolderPicker} from "./FolderPicker";
import {createFormAction} from "./formAction";

/** Move a saved request to another folder. */
export function MoveForm(props: {question: Question<'move'>}) {
    const folder = createFolderChoice(untrack(() => props.question.folder));
    const action = createFormAction();
    // nowhere new to go yet
    const missing = () => folder.missing() || (!folder.isNew() && folder.folder() === props.question.folder);

    const submit = (e: SubmitEvent) => {
        e.preventDefault();
        if (missing()) return;
        void action.run(async () => {
            const path = await move(props.question.path, folder.folder());
            closeDialog();
            focusRequestRow(path);
        });
    };

    return (
        <form class="flex flex-col gap-3" onSubmit={submit}>
            <p class="break-words">Move “{props.question.name}” to:</p>
            <FolderPicker value={folder} collection={props.question.collection}/>
            <Show when={action.error()}>
                <ErrorText>{action.error()}</ErrorText>
            </Show>
            <ModalActions>
                <Button onClick={closeDialog}>Cancel</Button>
                <Button type="submit" variant="primary" disabled={action.busy() || missing()}>Move</Button>
            </ModalActions>
        </form>
    );
}
