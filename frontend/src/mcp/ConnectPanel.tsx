import {createEffect, createSignal, Show} from "solid-js";
import {Button, Card, ErrorText, Hint, Input, Segmented, Text} from "../design-system";
import {PageSection} from "../extensions/PageSection";
import {type AgentName, agentNames, agentSetups, CutOff, readPort} from "../lib/mcp";
import {createCutOff, CutOffQuestion} from "./CutOffQuestion";
import {copySetup, makeMcpKey, mcp, setMcpPort} from "./mcp";

// what is shown in place of the key; the real one is only copied
const HIDDEN_KEY = '••••••••';

/** How an agent is set up: what to copy, the port and the key. */
export function ConnectPanel(props: {shown: boolean}) {
    let field!: HTMLInputElement;
    const cutOff = createCutOff();
    const [agent, setAgent] = createSignal<AgentName>(agentNames[0]);
    const [portError, setPortError] = createSignal('');
    createEffect(() => props.shown, () => {
        cutOff.forget();
        setPortError('');
    });
    const address = () => mcp()?.address ?? '';

    const changePort = () => {
        const now = mcp()?.port;
        const port = readPort(field.value);
        setPortError(port === undefined ? 'Enter a port from 1024 to 65535.' : '');
        if (port === undefined || port === now) return;
        field.value = String(now); // until it has changed
        cutOff.ask(CutOff.Port, 'Change port', () => void setMcpPort(port), field);
    };

    return (
        <div class="flex flex-col gap-4">
            <Show when={!mcp()?.on}><Hint>The server is off, so an agent cannot connect until you turn it on.</Hint></Show>
            <section class="flex flex-col gap-2">
                <Text as="h4" variant="label" tone="muted">Set up an agent</Text>
                <Segmented name="mcp-agent" label="Agent" value={agent()} options={agentNames} onChange={setAgent}/>
                <Text as="p" tone="muted">{agentSetups[agent()].how}</Text>
                <Setup text={agentSetups[agent()].text(address(), HIDDEN_KEY)} label={`Copy the setup, with the key: ${agent()}`} onCopy={() => void copySetup(agentSetups[agent()].text)}/>
                <Hint>What you copy holds the key. Whoever has it can use the server while it is on, from this computer.</Hint>
            </section>
            <PageSection title="Port and key">
                <CutOffQuestion of={cutOff}/>
                <form class="flex items-center gap-2" onSubmit={(e) => { e.preventDefault(); changePort(); }}>
                    <Text as="label" for="mcp-port" class="min-w-0 flex-1">Port</Text>
                    <Input ref={(el: HTMLInputElement) => { field = el; }} id="mcp-port" class="max-w-26" inputmode="numeric" value={String(mcp()?.port ?? '')}/>
                    <Button type="submit" class="flex-none">Change</Button>
                </form>
                <Show when={portError()}><ErrorText>{portError()}</ErrorText></Show>
                <div class="flex items-center justify-between gap-4">
                    <span>Key</span>
                    <Button class="flex-none" onClick={(e) => cutOff.ask(CutOff.NewKey, 'Make a new key', () => void makeMcpKey(), e.currentTarget)}>New key</Button>
                </div>
                <Text as="p" variant="small" tone="muted">A new key or port cuts off every agent, until you set it up again with what is above.</Text>
            </PageSection>
        </div>
    );
}

/** What sets up an agent, and a button that copies it. */
function Setup(props: {text: string; label: string; onCopy: () => void}) {
    return (
        <Card surface="field" class="flex w-full items-start gap-3 p-2 pl-3">
            <Text as="code" variant="code-sm" class="min-w-0 flex-1 whitespace-pre-wrap break-all">{props.text}</Text>
            <Button size="sm" variant="outline" class="flex-none" aria-label={props.label} onClick={props.onCopy}>Copy</Button>
        </Card>
    );
}
