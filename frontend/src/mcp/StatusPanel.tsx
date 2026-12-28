import {createEffect, For, Show} from "solid-js";
import {ActionList, ActionRow, Button, Card, EmptyState, ErrorText, Icon, IconName, PageSection, StatusDot, Text, type TextTone} from "../design-system";
import {errorSentence} from "../lib/errors";
import {ago, raised} from "../lib/format";
import {progressOf, workOf} from "../lib/mcp";
import {Advice, SafetyGuide} from "./Advice";
import {createChanges} from "./changes";
import {createCutOff, CutOffQuestion} from "./CutOffQuestion";
import {mcp, stopCall} from "./mcp";
import {McpPill} from "./McpPill";
import {McpSwitch} from "./McpSwitch";

const can = [
    'Read, create, edit and delete requests, collections and environments',
    'Send requests and run collections, on servers you allowed',
    'Undo what they changed, as you can in Changes',
];
const cannot = [
    'Read Secret values, or tokens, passwords and keys typed in requests',
    'Use or change a protected environment',
    "Pick files on your computer, or change Wayfare's settings",
];

/** How the server is, what agents do now, and what they can and cannot do. */
export function StatusPanel(props: {shown: boolean}) {
    const cutOff = createCutOff();
    createEffect(() => props.shown, () => cutOff.forget());
    const changes = createChanges(() => props.shown);
    // the newest is kept on disk, so it is known after a restart too
    const lastChange = () => {
        const [last] = changes.value();
        return last ? `Last activity · ${last.what} · ${last.on} · ${ago(last.at)}` : '';
    };
    const first = () => mcp()?.started === false;
    const active = () => mcp()?.active ?? [];
    const meaning = () => (mcp()?.on && !mcp()?.problem ? 'Agents on this computer can connect with a key.' : 'No agent can connect.');

    return (
        <div class="flex flex-col gap-4">
            <div class="flex items-center justify-between gap-4">
                <div class="min-w-0">
                    <div class="flex items-center gap-2">
                        <Text as="h3" variant="subtitle">Server</Text>
                        <span role="status"><McpPill/></span>
                    </div>
                    <Text as="p" variant="small" tone="muted" class="truncate">{mcp() ? meaning() : ''}</Text>
                </div>
                <McpSwitch cutOff={cutOff}/>
            </div>
            <CutOffQuestion of={cutOff}/>
            <Show when={mcp()?.on && mcp()?.problem}><ErrorText>{errorSentence(mcp()!.problem)}</ErrorText></Show>

            <Show when={first()}>
                <PageSection title="Before you turn it on">
                    <p>An agent works without asking you at each step.</p>
                    <Advice/>
                </PageSection>
                <PageSection title="Servers that agents may send to">
                    <Text as="p" tone="muted">The list starts with this computer and the servers of your saved requests. Change it under Servers. Any other server is refused until you allow it.</Text>
                    <Show when={mcp()?.servers?.length} fallback={<EmptyState>No servers, so agents cannot send anything.</EmptyState>}>
                        <Card as="ul" surface="field" class="flex max-h-40 flex-col gap-1 overflow-auto p-3">
                            <For each={mcp()?.servers ?? []}>
                                {(server) => <Text as="li" variant="code-sm" select class="break-all">{server}</Text>}
                            </For>
                        </Card>
                    </Show>
                </PageSection>
            </Show>

            <PageSection title="Now">
                <ActionList>
                    <For
                        each={active()}
                        keyed={(call) => call.id}
                        fallback={
                            <ActionRow
                                as="li"
                                lead={<StatusDot variant="muted" dim/>}
                                title={mcp()?.on ? 'No agent is working.' : 'The server is off.'}
                                about={lastChange() && <span class="block truncate" title={lastChange()}>{lastChange()}</span>}
                            />
                        }
                    >
                        {(call) => (
                            <ActionRow
                                as="li"
                                lead={<StatusDot variant="accent"/>}
                                title={<span class="truncate">{raised(call().agent)}</span>}
                                about={<span class="block truncate">{[workOf(call()), progressOf(call())].filter(Boolean).join(' · ')}</span>}
                            >
                                <Button size="sm" variant="outline" aria-label={`Stop: ${workOf(call())}`} onClick={() => void stopCall(call().id)}>Stop</Button>
                            </ActionRow>
                        )}
                    </For>
                </ActionList>
                <Show when={changes.error()}><ErrorText>{changes.error()}</ErrorText></Show>
            </PageSection>

            <div class="grid grid-cols-2 gap-3">
                <Abilities title="Agents can" icon={IconName.Check} tone="success" items={can}/>
                <Abilities title="Agents cannot" icon={IconName.Close} tone="danger" items={cannot}/>
            </div>

            {/* the advice is at the top until it is first turned on */}
            <Show when={!first()} fallback={<p><SafetyGuide/></p>}>
                <PageSection title="Stay safe" action={<SafetyGuide/>}><Advice/></PageSection>
            </Show>
        </div>
    );
}

/** What agents can do, or cannot: a line for each. */
function Abilities(props: {title: string; icon: IconName; tone: TextTone; items: string[]}) {
    return (
        <Card as="section" class="flex flex-col gap-2 p-3">
            <Text as="h4" variant="label" tone="muted">{props.title}</Text>
            <ul class="flex flex-col gap-2">
                <For each={props.items}>
                    {(item) => (
                        <li class="flex items-start gap-2">
                            {/* as high as a line of text, so that it is centred on the first */}
                            <span class="flex h-5 items-center"><Icon name={props.icon} size="sm" tone={props.tone}/></span>
                            <span>{item}</span>
                        </li>
                    )}
                </For>
            </ul>
        </Card>
    );
}
