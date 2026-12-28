import {Show} from "solid-js";
import {library} from "../collections/collections";
import {Button, ErrorText, ModalActions} from "../design-system";
import {closeDialog} from "./dialogs";
import {focusShownTab} from "../shell/RequestTabs";
import {createFormAction} from "./formAction";

/** Asks before something is deleted, or lost. */
export function ConfirmDelete(props: {message: string; action?: string; run: () => Promise<void>}) {
    const action = createFormAction();
    const confirm = () => action.run(async () => {
        await props.run();
        closeDialog();
        focusShownTab();
    });

    return (
        <div class="flex flex-col gap-3">
            <p class="break-words">{props.message}</p>
            <Show when={action.error()}>
                <ErrorText>{action.error()}</ErrorText>
            </Show>
            <ModalActions>
                <Button onClick={closeDialog}>Cancel</Button>
                <Button variant="danger" disabled={action.busy()} onClick={confirm}>{props.action ?? 'Delete'}</Button>
            </ModalActions>
        </div>
    );
}

const requestsIn = (count: number) => (count === 0 ? '' : count === 1 ? ' and the request in it' : ` and the ${count} requests in it`);

/** What deleting a folder removes, with the number of requests in it. */
export function deleteFolderMessage(path: string, name: string) {
    const count = library().requests?.filter((r) => r.path.startsWith(`${path}/`)).length ?? 0;
    return `Delete the folder “${name}”${requestsIn(count)}? Request files are removed for good; any other files in the folder are kept.`;
}

/** What deleting a collection removes, with the number of requests in it. */
export function deleteCollectionMessage(name: string) {
    const count = library().requests?.filter((r) => r.collection === name).length ?? 0;
    return `Delete the collection “${name}”${requestsIn(count)}? Its request files, history and runner history are removed for good; any other files in it are kept.`;
}
