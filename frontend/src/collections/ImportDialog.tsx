import {createEffect, createSignal, Show} from "solid-js";
import {Button, Dropdown, DropZone, ErrorText, Modal, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {MenuIcon} from "../shell/menus";
import {importDropped, importFile} from "./collectionFiles";
import {choiceOf, IMPORTS} from "./formats";

/** Import a collection or an environment: pick the format, then drop a file or choose one. */
export function ImportDialog(props: {open: boolean; onClose: () => void}) {
    const [label, setLabel] = createSignal(IMPORTS[0].label);
    const choice = () => choiceOf(IMPORTS, label());
    const [busy, setBusy] = createSignal(false);
    const [error, setError] = createSignal('');

    // an old error would be about an earlier file
    createEffect(() => props.open, (open) => { if (open) setError(''); });

    const run = async (work: () => Promise<boolean>) => {
        if (busy()) return;
        setBusy(true);
        setError('');
        try {
            // closed first, as the notice that says what was imported is a dialog too
            if (await work()) props.onClose();
        } catch (failure) {
            setError(failedWith('Could not import.', failure));
        } finally {
            setBusy(false);
        }
    };

    return (
        <Modal open={props.open} title="Import" icon={MenuIcon.import} onClose={props.onClose}>
            <div class="flex flex-col gap-3">
                <div class="flex items-center gap-2">
                    <Text variant="small" tone="muted">Format</Text>
                    <Dropdown label="Format" size="sm" class="w-48" value={label()} options={IMPORTS.map((c) => ({value: c.label}))} onChange={(next) => { setLabel(next); setError(''); }}/>
                </div>
                <Text as="p" variant="small" tone="faint">{choice().note}</Text>
                <DropZone
                    disabled={busy()}
                    onFile={(file) => void run(() => importDropped(choice().format, file))}
                    onMany={() => setError('Drop one file at a time.')}
                >
                    <Text as="p" tone="muted">{choice().drop}</Text>
                    <Button variant="primary" disabled={busy()} data-autofocus onClick={() => void run(() => importFile(choice().format))}>Choose file…</Button>
                </DropZone>
                <Show when={error()}><ErrorText>{error()}</ErrorText></Show>
            </div>
        </Modal>
    );
}
