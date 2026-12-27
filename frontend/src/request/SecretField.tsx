import {createSignal, Show} from "solid-js";
import {ErrorText, Field, Hint, IconName, RowAction, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {keptSecret} from "../lib/variables";

/** What becomes of a typed secret when what it is typed in is saved. */
export enum SecretKeeping {
    /** A request's is encrypted, on this computer alone. */
    Encrypted,
    /** One was kept so, but cannot be decrypted. */
    Locked,
    /** A folder's or a collection's cannot be saved: only a {{variable}} can. */
    Refused,
}

/** A field whose value is hidden until it is asked for: a token, a password or a key. */
export function SecretField(props: {label: string; placeholder: string; owner: string; keeping: SecretKeeping; value: string; onInput: (value: string) => void}) {
    // whose value is shown, so that another owner's starts hidden
    const [shownFor, setShownFor] = createSignal<string>();
    const shown = () => shownFor() === props.owner;

    return (
        <div class="flex flex-col gap-1">
            <Field label={props.label}>
                <div class="relative">
                    <VariableInput
                        type={shown() ? 'text' : 'password'}
                        aria-label={props.label}
                        spellcheck="false"
                        placeholder={props.placeholder}
                        endRoom
                        // nothing is suggested for text that cannot be seen
                        variables={shown() ? [...variableNames()] : []}
                        value={props.value}
                        onInput={(e) => props.onInput(e.currentTarget.value)}
                    />
                    <RowAction
                        icon={shown() ? IconName.EyeSlash : IconName.Eye}
                        label={`${shown() ? 'Hide' : 'Show'} ${props.label.toLowerCase()}`}
                        reveal="always"
                        class="absolute inset-y-0 right-2 my-auto"
                        onClick={() => setShownFor(shown() ? undefined : props.owner)}
                    />
                </div>
            </Field>
            <Show when={props.value && !keptSecret(props.value)}>
                <Hint>
                    {props.keeping === SecretKeeping.Refused
                        ? 'A typed value cannot be saved here. Use a {{variable}} instead.'
                        : 'Save encrypts this value on this computer. It is not in the request’s file: to share the request, use a {{variable}}.'}
                </Hint>
            </Show>
            <Show when={!props.value && props.keeping === SecretKeeping.Locked}>
                <ErrorText>The saved value could not be decrypted on this computer. Type it again.</ErrorText>
            </Show>
        </div>
    );
}
