import {createSignal} from "solid-js";
import {Field, IconName, RowAction, Text, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {keptSecret} from "../lib/variables";
import {active} from "./store";

/** A field whose value is hidden until it is asked for: a token, a password or a key. */
export function SecretField(props: {label: string; value: string; onInput: (value: string) => void}) {
    // the tab whose value is shown, so that another tab's starts hidden
    const [shownFor, setShownFor] = createSignal<number>();
    const shown = () => shownFor() === active().id;

    return (
        <div class="flex flex-col gap-1">
            <Field label={props.label}>
                <div class="relative">
                    <VariableInput
                        type={shown() ? 'text' : 'password'}
                        aria-label={props.label}
                        spellcheck="false"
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
                        onClick={() => setShownFor(shown() ? undefined : active().id)}
                    />
                </div>
            </Field>
            {/* said only once there is something that would be lost */}
            <Text variant="small" tone="muted" class={{hidden: !props.value || keptSecret(props.value) !== ''}}>
                A typed value is not saved. Use a {'{{variable}}'} to keep it.
            </Text>
        </div>
    );
}
