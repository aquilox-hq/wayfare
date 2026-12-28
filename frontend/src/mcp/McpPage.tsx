import {createEffect, createSignal, For, Match, Show, Switch as Choose} from "solid-js";
import {AgentService} from "../../bindings/wayfare/internal/services/agents";
import {Button, Card, ErrorText, Icon, IconBadge, IconName, Loading, Text} from "../design-system";
import {closeSettings, openMcp} from "../dialogs/dialogs";
import {PageSection} from "../extensions/PageSection";
import {errorSentence} from "../lib/errors";
import {createLoad} from "../load";
import {Advice, SafetyGuide} from "./Advice";
import {createCutOff, CutOffQuestion} from "./CutOffQuestion";
import {mcp, mcpError} from "./mcp";
import {McpPill} from "./McpPill";
import {McpSwitch} from "./McpSwitch";

/** The page of the MCP server in Extensions, where it is first turned on. */
export function McpPage(props: {shown: boolean}) {
    const cutOff = createCutOff();
    const [tries, setTries] = createSignal(0);
    const first = () => mcp()?.listed === false;
    const servers = createLoad({
        key: () => props.shown && first(),
        ask: async (wanted: boolean) => (wanted ? await AgentService.Suggested() ?? [] : []),
        empty: [] as string[],
        failure: 'The servers of your saved requests could not be listed.',
        again: tries,
    });
    createEffect(() => props.shown, () => cutOff.forget());

    const manage = () => {
        closeSettings();
        openMcp();
    };

    return (
        <div class="flex w-full flex-col gap-4">
            <div class="flex items-center gap-3">
                <IconBadge tone="neutral" size="lg"><Icon name={IconName.Plug} size="lg"/></IconBadge>
                <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                        <Text as="h3" variant="subtitle">MCP server</Text>
                        <span role="status"><McpPill/></span>
                    </div>
                    <Text as="p" variant="small" tone="muted">Lets AI agents use Wayfare.</Text>
                </div>
                <Show when={mcp()?.on}>
                    <Button size="sm" variant="primary" class="flex-none" onClick={manage}>Manage</Button>
                </Show>
                <McpSwitch cutOff={cutOff}/>
            </div>
            <CutOffQuestion of={cutOff}/>
            <Show when={mcpError()}><ErrorText>{mcpError()}</ErrorText></Show>
            <Show when={mcp()?.on && mcp()?.problem}><ErrorText>{errorSentence(mcp()!.problem)}</ErrorText></Show>
            <Show when={mcp()?.on && !mcp()?.problem}>
                <Text as="p" tone="muted">It is on, and has a row in the sidebar. Press Manage to set up an agent.</Text>
            </Show>

            <Show when={first()}>
                <PageSection title="Before you turn it on">
                    <p>An agent works without asking you at each step.</p>
                    <Advice/>
                </PageSection>
                <PageSection title="Servers that agents may send to">
                    <Text as="p" tone="muted">This computer, and those your saved requests use. Any other server is refused until you allow it.</Text>
                    <Choose>
                        <Match when={servers.error()}>
                            <div class="flex items-center gap-3">
                                <ErrorText class="min-w-0 flex-1">{servers.error()}</ErrorText>
                                <Button size="sm" variant="outline" class="flex-none" onClick={() => setTries((n) => n + 1)}>Try again</Button>
                            </div>
                        </Match>
                        <Match when={servers.loading()}><Loading>Looking at your saved requests…</Loading></Match>
                        <Match when={servers.value().length}>
                            <Card as="ul" surface="field" class="flex max-h-40 flex-col gap-1 overflow-auto p-3">
                                <For each={servers.value()}>
                                    {(server) => <Text as="li" variant="code-sm" select class="break-all">{server}</Text>}
                                </For>
                            </Card>
                        </Match>
                    </Choose>
                </PageSection>
            </Show>

            <PageSection title="Overview">
                <p>With it, an agent can build requests, send them, run collections, read the results and fix what fails.</p>
                <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
                    <li>Only programs on this computer that have its key can use it, and only while Wayfare is open.</li>
                    <li>What an agent sends is in the console and in History.</li>
                    <li>Turning it off cuts off every agent at once.</li>
                </Text>
            </PageSection>

            <PageSection title="Information">
                <dl class="grid grid-cols-[80px_1fr] gap-y-2">
                    <Text as="dt" tone="muted">Publisher</Text>
                    <dd>Wayfare. It is part of the app, so there is nothing to install.</dd>
                    <Show when={mcp()}>
                        <Text as="dt" tone="muted">Address</Text>
                        <Text as="dd" variant="code" select class="break-all">{mcp()!.address}</Text>
                    </Show>
                    <Text as="dt" tone="muted">Guide</Text>
                    <dd><SafetyGuide/></dd>
                </dl>
            </PageSection>
        </div>
    );
}
