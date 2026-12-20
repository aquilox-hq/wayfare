import {createSignal, Show} from "solid-js";
import {Field, Hint, IconName, RowAction, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {keptSecret} from "../lib/variables";

/** A field whose value is hidden until it is asked for: a token, a password or a key. */
export function SecretField(props: {label: string; placeholder: string; owner: string; value: string; onInput: (value: string) => void}) {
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
            {/* said only once there is something that would be lost */}
            <Show when={props.value && !keptSecret(props.value)}>
                <Hint>A typed value is not saved. Use a {'{{variable}}'} to keep it.</Hint>
            </Show>
        </div>
    );
}
