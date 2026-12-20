import {Match, Switch} from "solid-js";
import {Dropdown, Field, Text, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {AuthType, KeyIn, type SignInValues} from "./request";
import {SecretField} from "./SecretField";

/** A field for what is not a secret: a user name, or a key's name. */
function NameField(props: {label: string; value: string; onInput: (value: string) => void}) {
    return (
        <Field label={props.label}>
            <VariableInput
                aria-label={props.label}
                spellcheck="false"
                variables={[...variableNames()]}
                value={props.value}
                onInput={(e) => props.onInput(e.currentTarget.value)}
            />
        </Field>
    );
}

/** The type of a sign-in and what it sends, for a request, a folder or a collection. */
export function AuthFields(props: {
    value: SignInValues;
    /** The types that can be picked. */
    types: AuthType[];
    /** Whose values these are: a secret shown for one is hidden again for another. */
    owner: string;
    onChange: (change: Partial<SignInValues>) => void;
}) {
    return (
        <>
            <div class="flex flex-col gap-2">
                <Text variant="small" tone="muted">Type</Text>
                <Dropdown
                    label="Auth type"
                    value={props.value.auth}
                    options={props.types.map((value) => ({value}))}
                    onChange={(auth) => props.onChange({auth})}
                />
            </div>
            <Switch>
                <Match when={props.value.auth === AuthType.Bearer}>
                    <SecretField label="Token" owner={props.owner} value={props.value.token} onInput={(token) => props.onChange({token})}/>
                </Match>
                <Match when={props.value.auth === AuthType.Basic}>
                    <NameField label="Username" value={props.value.username} onInput={(username) => props.onChange({username})}/>
                    <SecretField label="Password" owner={props.owner} value={props.value.password} onInput={(password) => props.onChange({password})}/>
                </Match>
                <Match when={props.value.auth === AuthType.ApiKey}>
                    <NameField label="Key name" value={props.value.keyName} onInput={(keyName) => props.onChange({keyName})}/>
                    <SecretField label="Value" owner={props.owner} value={props.value.keyValue} onInput={(keyValue) => props.onChange({keyValue})}/>
                    <div class="flex flex-col gap-2">
                        <Text variant="small" tone="muted">Send in</Text>
                        <Dropdown
                            label="Send the key in"
                            value={props.value.keyIn}
                            options={Object.values(KeyIn).map((value) => ({value}))}
                            onChange={(keyIn) => props.onChange({keyIn})}
                        />
                        <Text variant="small" tone="muted" class={{hidden: props.value.keyIn !== KeyIn.Query}}>
                            A key in the query shows in the address, and servers often log it.
                        </Text>
                    </div>
                </Match>
            </Switch>
        </>
    );
}
