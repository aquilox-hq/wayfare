import {createSignal, Show, untrack} from "solid-js";
import {Button, ErrorText, Field, Input, ModalActions} from "../design-system";
import {closeDialog} from "./dialogs";
import {createFormAction} from "./formAction";

/** Asks for one name: of a new collection or folder, or the new one of either. */
export function TextForm(props: {label: string; initial?: string; action: string; run: (name: string) => Promise<void>}) {
    const [name, setName] = createSignal(untrack(() => props.initial ?? ''));
    const action = createFormAction();
    const missing = () => !name().trim() || name().trim() === props.initial;

    const submit = (e: SubmitEvent) => {
        e.preventDefault();
        if (missing()) return;
        void action.run(() => props.run(name().trim()));
    };

    return (
        <form class="flex flex-col gap-3" onSubmit={submit}>
            <Field label={props.label}>
                <Input data-autofocus value={name()} onInput={(e) => setName(e.currentTarget.value)}/>
            </Field>
            <Show when={action.error()}>
                <ErrorText>{action.error()}</ErrorText>
            </Show>
            <ModalActions>
                <Button onClick={closeDialog}>Cancel</Button>
                <Button type="submit" variant="primary" disabled={action.busy() || missing()}>{props.action}</Button>
            </ModalActions>
        </form>
    );
}
