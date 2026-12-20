import {createSignal, Show, untrack} from "solid-js";
import {setSignIn} from "../collections/collectionFiles";
import {library} from "../collections/collections";
import {Button, ErrorText, ModalActions, Text} from "../design-system";
import {keptSecret} from "../lib/variables";
import {AuthFields} from "../request/AuthFields";
import {AuthType, type SignInValues} from "../request/request";
import {fromSignIn, noSignIn} from "../request/saved";
import {closeDialog, type Question} from "./dialogs";
import {createFormAction} from "./formAction";

/** How a collection or a folder signs in, for the requests that inherit it. */
export function SignInForm(props: {question: Question<'signIn'>}) {
    const isFolder = untrack(() => props.question.path.includes('/'));
    const [values, setValues] = createSignal<SignInValues>(untrack(() => {
        const set = library().signIns?.[props.question.path];
        // a folder that sets nothing takes its collection's, and a collection has nothing to take
        return set ? fromSignIn(set) : {...noSignIn(), auth: isFolder ? AuthType.Inherit : AuthType.None};
    }));
    const action = createFormAction();
    const types = Object.values(AuthType).filter((type) => isFolder || type !== AuthType.Inherit);
    // saving would drop it, and the dialog closes on saving
    const typedSecret = () => {
        const {auth, token, password, keyValue, clientSecret} = values();
        const secret = {[AuthType.Inherit]: '', [AuthType.None]: '', [AuthType.Bearer]: token, [AuthType.Basic]: password, [AuthType.ApiKey]: keyValue, [AuthType.OAuth2]: clientSecret}[auth];
        return secret !== '' && keptSecret(secret) === '';
    };

    const submit = (e: SubmitEvent) => {
        e.preventDefault();
        if (typedSecret()) return;
        void action.run(async () => {
            await setSignIn(props.question.path, values());
            closeDialog();
        });
    };

    return (
        <form class="flex flex-col gap-3" onSubmit={submit}>
            <Text variant="small" tone="muted">Requests in “{props.question.name}” that inherit their auth use this.</Text>
            <AuthFields
                value={values()}
                types={types}
                owner={props.question.path}
                onChange={(change) => setValues((was) => ({...was, ...change}))}
            />
            <Show when={action.error()}>
                <ErrorText>{action.error()}</ErrorText>
            </Show>
            <ModalActions>
                <Button onClick={closeDialog}>Cancel</Button>
                <Button type="submit" variant="primary" disabled={action.busy() || typedSecret()}>Save</Button>
            </ModalActions>
        </form>
    );
}
