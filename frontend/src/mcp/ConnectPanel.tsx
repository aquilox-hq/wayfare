import {createEffect, createSignal, For, onSettled, Show} from "solid-js";
import type {JSX} from "@solidjs/web";
import {
    ActionList, ActionRow, Button, Card, CopyButton, CountChip, createKeepingFocus, Dropdown, ErrorText, Hint, Icon, IconName, Input, onEscape, PageSection, Segmented, Text,
} from "../design-system";
import {createFormAction} from "../dialogs/formAction";
import {type AgentName, agentNames, agentSetups, CutOff, readPort} from "../lib/mcp";
import {createCutOff, CutOffQuestion} from "./CutOffQuestion";
import type {KeyName} from "../../bindings/wayfare/internal/services/agents";
import {addMcpKey, copyKey, copySetup, mcp, deleteMcpKey, readKey, setMcpPort} from "./mcp";

// what is shown in place of a key until the user shows it
const HIDDEN_KEY = `wf_${'•'.repeat(12)}`;

/** How an agent is set up, in three steps, and the keys and the port it connects with. */
export function ConnectPanel(props: {shown: boolean}) {
    let field!: HTMLInputElement;
    let keyList!: HTMLDivElement;
    let addButton!: HTMLButtonElement;
    // one for each section, so that it asks where the button was pressed
    const keyCutOff = createCutOff();
    const portCutOff = createCutOff();
    const keepingFocus = createKeepingFocus(() => props.shown, () => keyList);
    const [agent, setAgent] = createSignal<AgentName>(agentNames[0]);
    const [chosen, setChosen] = createSignal(0);
    const [adding, setAdding] = createSignal(false);
    const [visible, setVisible] = createSignal<Record<number, string>>({});
    const [portError, setPortError] = createSignal('');
    // the keys are hidden again each time the page is left
    createEffect(() => props.shown, () => {
        keyCutOff.forget();
        portCutOff.forget();
        setPortError('');
        setVisible({});
        setAdding(false);
    });
    const keys = () => mcp()?.keys ?? [];
    // the newest, until another is picked: it was most likely made for the agent to set up now
    const key = () => keys().find(({id}) => id === chosen()) ?? keys().at(-1);
    const setup = () => agentSetups[agent()];

    const changePort = () => {
        const now = mcp()?.port;
        const port = readPort(field.value);
        setPortError(port === undefined ? 'Enter a port from 1024 to 65535.' : '');
        if (port === undefined || port === now) return;
        field.value = String(now); // until it has changed
        portCutOff.ask({cut: CutOff.Port, action: 'Change port', run: () => void setMcpPort(port), from: field});
    };
    const hide = (id: number) => setVisible(({[id]: _, ...others}) => others);
    const toggle = async (id: number) => {
        if (visible()[id]) {
            hide(id);
            return;
        }
        const text = await readKey(id);
        // the page may have been left meanwhile
        if (text && props.shown) setVisible((all) => ({...all, [id]: text}));
    };
    const closeForm = () => void keepingFocus(() => {
        setAdding(false);
        addButton.focus(); // which cannot take it once there are as many keys as there can be
    });
    const added = () => {
        setChosen(0); // the new one is then the one to copy
        closeForm();
    };
    const askToDelete = ({id, name}: KeyName, button: HTMLElement) => keyCutOff.ask({
        cut: CutOff.DeletedKey,
        action: 'Delete key',
        key: id,
        always: `Delete the key “${name}”? An agent set up with it can no longer connect.`,
        run: () => {
            hide(id); // its number may be given to another
            void keepingFocus(() => deleteMcpKey(id));
        },
        from: button,
    });

    return (
        <div class="flex flex-col gap-4">
            <Show when={!mcp()?.on}><Hint>The server is off, so an agent cannot connect until you turn it on.</Hint></Show>
            <ol class="flex flex-col gap-4">
                <Step number={1} title="Choose your agent">
                    <Segmented name="mcp-agent" label="Agent" value={agent()} options={agentNames} onChange={setAgent}/>
                </Step>
                <Step number={2} title="Copy its setup">
                    <Text as="p" tone="muted">{setup().how}</Text>
                    <Card surface="field" class="flex flex-col gap-3 p-3">
                        <Text as="code" variant="code-sm" class="block whitespace-pre-wrap break-all">{setup().text(mcp()?.address ?? '', HIDDEN_KEY)}</Text>
                        <div class="flex items-center justify-between gap-3">
                            <span class="flex min-w-0 items-center gap-2">
                                <Show when={keys().length > 1}>
                                    <Dropdown
                                        label="The key to copy"
                                        size="sm"
                                        class="max-w-40 min-w-0 flex-none"
                                        value={key()?.name ?? ''}
                                        options={keys().map(({name}) => ({value: name}))}
                                        onChange={(name) => setChosen(keys().find((k) => k.name === name)?.id ?? 0)}
                                    />
                                </Show>
                                <Text variant="small" tone="muted">The copy holds the real key, so do not share it.</Text>
                            </span>
                            <CopyButton variant="primary" text="Copy setup" label={`Copy the setup, with the key: ${agent()}`} onCopy={() => copySetup(key()?.id ?? 0, setup().text)}/>
                        </div>
                    </Card>
                </Step>
                <Step number={3} title="Start the agent again, and try it">
                    <Text as="p" tone="muted">Ask it, for example: “List my Wayfare collections.”</Text>
                </Step>
            </ol>

            <PageSection
                title="Keys"
                action={
                    <Button
                        ref={(el: HTMLButtonElement) => { addButton = el; }}
                        size="sm"
                        variant="outline"
                        disabled={keys().length >= (mcp()?.maxKeys ?? 0)}
                        onClick={() => setAdding(true)}
                    >
                        <Icon name={IconName.Plus} size="sm"/>
                        Add key
                    </Button>
                }
            >
                <CutOffQuestion of={keyCutOff}/>
                <div ref={keyList}>
                    <ActionList>
                        <For each={keys()} keyed={(key) => key.id}>
                            {(key) => (
                                <KeyRow
                                    name={key().name}
                                    text={visible()[key().id]}
                                    last={keys().length < 2}
                                    onToggle={() => void toggle(key().id)}
                                    onCopy={() => copyKey(key().id)}
                                    onDelete={(button) => askToDelete(key(), button)}
                                />
                            )}
                        </For>
                        <Show when={adding()}><NewKeyRow onAdded={added} onCancel={closeForm}/></Show>
                    </ActionList>
                </div>
                <Hint>Give each agent a key of its own, {mcp()?.maxKeys ?? 0} at most. Deleting one then cuts off that agent alone.</Hint>
            </PageSection>

            <PageSection title="Port">
                <CutOffQuestion of={portCutOff}/>
                <ActionList>
                    <ActionRow as="li" lead={<Icon name={IconName.Plug} tone="muted"/>} title={<label for="mcp-port">Port number</label>} about="Change it only if another program uses it. Every agent must then be set up again.">
                        <form class="flex items-center gap-2" onSubmit={(e) => { e.preventDefault(); changePort(); }}>
                            <Input ref={(el: HTMLInputElement) => { field = el; }} id="mcp-port" short class="w-18" inputmode="numeric" value={String(mcp()?.port ?? '')}/>
                            <Button type="submit" size="sm" variant="outline">Change</Button>
                        </form>
                    </ActionRow>
                </ActionList>
                <Show when={portError()}><ErrorText>{portError()}</ErrorText></Show>
            </PageSection>
        </div>
    );
}

/** A key: its name, its text once it is shown, and what can be done with it. */
function KeyRow(props: {name: string; text?: string; last: boolean; onToggle: () => void; onCopy: () => Promise<boolean>; onDelete: (button: HTMLElement) => void}) {
    const toggleLabel = () => `${props.text ? 'Hide' : 'Show'} the key ${props.name}`;
    return (
        <ActionRow
            as="li"
            lead={<Icon name={IconName.Key} tone="muted"/>}
            title={<span class="break-words">{props.name}</span>}
            about={<Text variant="code-sm" select={!!props.text} class="break-all">{props.text ?? HIDDEN_KEY}</Text>}
        >
            <Button size="icon" variant="outline" aria-label={toggleLabel()} title={toggleLabel()} onClick={() => props.onToggle()}>
                <Icon name={props.text ? IconName.EyeSlash : IconName.Eye} size="sm"/>
            </Button>
            <CopyButton iconOnly label={`Copy the key ${props.name}`} onCopy={() => props.onCopy()}/>
            <Button
                size="sm"
                variant="outline"
                aria-label={`Delete the key ${props.name}`}
                disabled={props.last}
                title={props.last ? 'The last key cannot be deleted. Add another first.' : undefined}
                onClick={(e) => props.onDelete(e.currentTarget)}
            >
                Delete
            </Button>
        </ActionRow>
    );
}

/** Asks for the name of a new key, as the last row of the list it will be in. */
function NewKeyRow(props: {onAdded: () => void; onCancel: () => void}) {
    let input!: HTMLInputElement;
    const action = createFormAction();
    const [name, setName] = createSignal('');
    onSettled(() => {
        input.focus();
        return onEscape(() => props.onCancel()); // closes the row, not the dialog
    });
    const submit = (e: SubmitEvent) => {
        e.preventDefault();
        if (!name().trim()) return;
        void action.run(async () => {
            await addMcpKey(name());
            props.onAdded();
        });
    };
    return (
        <ActionRow
            as="li"
            lead={<Icon name={IconName.Key} tone="muted"/>}
            title={<label for="mcp-key-name">Key name</label>}
            about={<Show when={action.error()} fallback="Such as the agent it is for."><ErrorText>{action.error()}</ErrorText></Show>}
        >
            <form class="flex items-center gap-2" onSubmit={submit}>
                <Input ref={(el: HTMLInputElement) => { input = el; }} id="mcp-key-name" short class="w-40" maxlength={mcp()?.maxKeyName} value={name()} onInput={(e) => setName(e.currentTarget.value)}/>
                <Button type="submit" size="sm" variant="outline" disabled={action.busy() || !name().trim()}>Add</Button>
                <Button size="sm" onClick={() => props.onCancel()}>Cancel</Button>
            </form>
        </ActionRow>
    );
}

/** One step of the setup, under its number. */
function Step(props: {number: number; title: string; children: JSX.Element}) {
    return (
        <li class="flex items-start gap-3">
            {/* as high as the title's line, so that it is centred on it */}
            <span class="flex h-5 w-5 flex-none items-center justify-center"><CountChip count={String(props.number)}/></span>
            <div class="flex min-w-0 flex-1 flex-col gap-2">
                <Text as="h4" variant="strong">{props.title}</Text>
                {props.children}
            </div>
        </li>
    );
}
