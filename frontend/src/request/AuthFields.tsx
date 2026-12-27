import {Match, Show, Switch} from "solid-js";
import {Dropdown, Field, Hint, IconName, Text, VariableInput} from "../design-system";
import {variableNames} from "../environments/environments";
import {AuthType, ClientIn, KeyIn, type SignInValues} from "./request";
import {SecretField, type SecretKeeping} from "./SecretField";

const typeIcons: Record<AuthType, IconName> = {
    [AuthType.Inherit]: IconName.Folder,
    [AuthType.None]: IconName.Ban,
    [AuthType.Bearer]: IconName.Ticket,
    [AuthType.Basic]: IconName.User,
    [AuthType.ApiKey]: IconName.Key,
    [AuthType.OAuth2]: IconName.ShieldCheck,
};

/** A field for what is not a secret: a user name, or a key's name. */
function NameField(props: {label: string; placeholder: string; value: string; onInput: (value: string) => void}) {
    return (
        <Field label={props.label}>
            <VariableInput
                aria-label={props.label}
                spellcheck="false"
                placeholder={props.placeholder}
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
    /** What becomes of a typed secret when it is saved. */
    keeping: SecretKeeping;
    onChange: (change: Partial<SignInValues>) => void;
}) {
    return (
        <>
            <div class="flex flex-col gap-2">
                <Text variant="small" tone="muted">Type</Text>
                <Dropdown
                    label="Auth type"
                    value={props.value.auth}
                    options={props.types.map((value) => ({value, icon: typeIcons[value]}))}
                    onChange={(auth) => props.onChange({auth})}
                />
            </div>
            <Switch>
                <Match when={props.value.auth === AuthType.Bearer}>
                    <SecretField label="Token" placeholder="Token or {{token}}" owner={props.owner} keeping={props.keeping} value={props.value.token} onInput={(token) => props.onChange({token})}/>
                </Match>
                <Match when={props.value.auth === AuthType.Basic}>
                    <NameField label="Username" placeholder="Username or {{username}}" value={props.value.username} onInput={(username) => props.onChange({username})}/>
                    <SecretField label="Password" placeholder="Password or {{password}}" owner={props.owner} keeping={props.keeping} value={props.value.password} onInput={(password) => props.onChange({password})}/>
                </Match>
                <Match when={props.value.auth === AuthType.ApiKey}>
                    <NameField label="Key name" placeholder="X-Api-Key" value={props.value.keyName} onInput={(keyName) => props.onChange({keyName})}/>
                    <SecretField label="Value" placeholder="Key or {{apiKey}}" owner={props.owner} keeping={props.keeping} value={props.value.keyValue} onInput={(keyValue) => props.onChange({keyValue})}/>
                    <div class="flex flex-col gap-2">
                        <Text variant="small" tone="muted">Send in</Text>
                        <Dropdown
                            label="Send the key in"
                            value={props.value.keyIn}
                            options={Object.values(KeyIn).map((value) => ({value}))}
                            onChange={(keyIn) => props.onChange({keyIn})}
                        />
                        <Show when={props.value.keyIn === KeyIn.Query}>
                            <Hint>A key in the query shows in the address, and servers often log it.</Hint>
                        </Show>
                    </div>
                </Match>
                <Match when={props.value.auth === AuthType.OAuth2}>
                    <Hint>Client credentials. A token is fetched when you send, and kept until it expires.</Hint>
                    <NameField label="Token URL" placeholder="https://example.com/oauth/token" value={props.value.tokenUrl} onInput={(tokenUrl) => props.onChange({tokenUrl})}/>
                    <NameField label="Client ID" placeholder="Client ID from your provider" value={props.value.clientId} onInput={(clientId) => props.onChange({clientId})}/>
                    <SecretField label="Client secret" placeholder="Secret or {{clientSecret}}" owner={props.owner} keeping={props.keeping} value={props.value.clientSecret} onInput={(clientSecret) => props.onChange({clientSecret})}/>
                    <NameField label="Scope (optional)" placeholder="read write" value={props.value.scope} onInput={(scope) => props.onChange({scope})}/>
                    <div class="flex flex-col gap-2">
                        <Text variant="small" tone="muted">Send client credentials in</Text>
                        <Dropdown
                            label="Send client credentials in"
                            value={props.value.clientIn}
                            options={Object.values(ClientIn).map((value) => ({value}))}
                            onChange={(clientIn) => props.onChange({clientIn})}
                        />
                    </div>
                </Match>
            </Switch>
        </>
    );
}
