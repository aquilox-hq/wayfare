import {Match, Switch} from "solid-js";
import {Dropdown, Field, Text, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {setAuth, setKeyIn, setKeyName, setKeyValue, setPassword, setToken, setUsername} from "./editing";
import {AuthType, KeyIn} from "./request";
import {SecretField} from "./SecretField";
import {active} from "./store";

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

/** How the active request signs in. */
export function AuthPanel() {
    return (
        <>
            <div class="flex flex-col gap-2">
                <Text variant="small" tone="muted">Type</Text>
                <Dropdown
                    label="Auth type"
                    value={active().auth}
                    options={Object.values(AuthType).map((value) => ({value}))}
                    onChange={setAuth}
                />
            </div>
            <Switch>
                <Match when={active().auth === AuthType.Bearer}>
                    <SecretField label="Token" value={active().token} onInput={setToken}/>
                </Match>
                <Match when={active().auth === AuthType.Basic}>
                    <NameField label="Username" value={active().username} onInput={setUsername}/>
                    <SecretField label="Password" value={active().password} onInput={setPassword}/>
                </Match>
                <Match when={active().auth === AuthType.ApiKey}>
                    <NameField label="Key name" value={active().keyName} onInput={setKeyName}/>
                    <SecretField label="Value" value={active().keyValue} onInput={setKeyValue}/>
                    <div class="flex flex-col gap-2">
                        <Text variant="small" tone="muted">Send in</Text>
                        <Dropdown
                            label="Send the key in"
                            value={active().keyIn}
                            options={Object.values(KeyIn).map((value) => ({value}))}
                            onChange={setKeyIn}
                        />
                        <Text variant="small" tone="muted" class={{hidden: active().keyIn !== KeyIn.Query}}>
                            A key in the query shows in the address, and servers often log it.
                        </Text>
                    </div>
                </Match>
            </Switch>
        </>
    );
}
