import {createEffect, createSignal, Show} from "solid-js";
import {Button, Dropdown, ErrorText, Modal, ModalActions, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {MenuIcon} from "../shell/menus";
import {exportCollection} from "./collectionFiles";
import {choiceOf, EXPORTS} from "./formats";

/** Export a collection: pick the format, then where to write it. Open while `collection` is not empty. */
export function ExportDialog(props: {collection: string; onClose: () => void}) {
    const [label, setLabel] = createSignal(EXPORTS[0].label);
    const choice = () => choiceOf(EXPORTS, label());
    const [busy, setBusy] = createSignal(false);
    const [error, setError] = createSignal('');
    createEffect(() => props.collection, () => { setError(''); });

    const submit = async () => {
        if (busy()) return;
        setBusy(true);
        setError('');
        try {
            if (await exportCollection(props.collection, choice().format)) props.onClose();
        } catch (failure) {
            setError(failedWith('Could not export.', failure));
        } finally {
            setBusy(false);
        }
    };

    return (
        <Modal open={props.collection !== ''} title={`Export “${props.collection}”`} icon={MenuIcon.export} onClose={props.onClose}>
            <div class="flex flex-col gap-3">
                <div class="flex items-center gap-2">
                    <Text variant="small" tone="muted">Format</Text>
                    <Dropdown label="Format" size="sm" class="w-48" value={label()} options={EXPORTS.map((c) => ({value: c.label}))} onChange={setLabel}/>
                </div>
                <Text as="p" variant="small" tone="faint">{choice().note}</Text>
                <Show when={error()}><ErrorText>{error()}</ErrorText></Show>
                <ModalActions>
                    <Button onClick={() => props.onClose()}>Cancel</Button>
                    <Button variant="primary" disabled={busy()} data-autofocus onClick={() => void submit()}>Export…</Button>
                </ModalActions>
            </div>
        </Modal>
    );
}
