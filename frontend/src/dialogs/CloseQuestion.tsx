import {Show} from "solid-js";
import {showCollection} from "../collections/collectionFiles";
import {Button, ModalActions} from "../design-system";
import {closeDialog, type Question} from "./dialogs";
import {closingLoses} from "../lib/leaving";
import {saveAndClose} from "../request/saving";
import {close, closeOthers} from "../request/store";
import {focusShownTab} from "../shell/RequestTabs";

/** Asks before closing tabs with unsaved work: discard it, or save it first. */
export function CloseQuestion(props: {question: Question<'close'>}) {
    const discard = () => {
        const {ids, keep, switchTo} = props.question;
        closeDialog();
        if (switchTo !== undefined) showCollection(switchTo);
        else if (keep === undefined) close(ids[0]);
        else closeOthers(keep);
        focusShownTab();
    };

    return (
        <div class="flex flex-col gap-3">
            <p class="break-words">
                {closingLoses(props.question.name, props.question.ids.length)}
                <Show when={props.question.switchTo}>{(name) => ` Switching to “${name()}” closes every tab.`}</Show>
            </p>
            <ModalActions>
                <Button variant="danger" class="mr-auto" onClick={discard}>Discard changes</Button>
                <Button onClick={closeDialog}>Cancel</Button>
                {/* several tabs, or those asked about by Close Other Tabs or a switch, are saved one by one by hand */}
                <Show when={props.question.keep === undefined && props.question.switchTo === undefined}>
                    <Button variant="primary" onClick={() => saveAndClose(props.question.ids[0])}>Save</Button>
                </Show>
            </ModalActions>
        </div>
    );
}
