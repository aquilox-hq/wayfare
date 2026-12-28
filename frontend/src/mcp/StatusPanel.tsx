import {createEffect, For, Show} from "solid-js";
import {Button, EmptyState, ErrorText, Text} from "../design-system";
import {PageSection} from "../extensions/PageSection";
import {errorSentence} from "../lib/errors";
import {clock, dayOf} from "../lib/format";
import {progressOf, workOf} from "../lib/mcp";
import {Advice, SafetyGuide} from "./Advice";
import {createCutOff, CutOffQuestion} from "./CutOffQuestion";
import {mcp, stopCall} from "./mcp";
import {McpPill} from "./McpPill";
import {McpSwitch} from "./McpSwitch";

/** How the server is, what agents do now, and what they can and cannot do. */
export function StatusPanel(props: {shown: boolean}) {
    const cutOff = createCutOff();
    createEffect(() => props.shown, () => cutOff.forget());
    const active = () => mcp()?.active ?? [];
    const heard = () => {
        const last = mcp()?.last;
        return last?.agent ? `Last heard from ${last.agent}: ${dayOf(last.at)}, ${clock(last.at)}.` : 'No agent has used it since Wayfare started.';
    };

    return (
        <div class="flex flex-col gap-4">
            <div class="flex items-center justify-between gap-4">
                <div class="min-w-0">
                    <div class="flex items-center gap-2">
                        <Text as="h3" variant="subtitle">Server</Text>
                        <span role="status"><McpPill/></span>
                    </div>
                    <Text as="p" variant="small" tone="muted" class="truncate">{heard()}</Text>
                </div>
                <McpSwitch cutOff={cutOff}/>
            </div>
            <CutOffQuestion of={cutOff}/>
            <Show when={mcp()?.on && mcp()?.problem}><ErrorText>{errorSentence(mcp()!.problem)}</ErrorText></Show>

            <PageSection title="Now">
                <Show when={active().length} fallback={<EmptyState>{mcp()?.on ? 'No agent is working.' : 'It is off, so no agent can connect.'}</EmptyState>}>
                    <ul class="flex flex-col gap-2">
                        <For each={active()} keyed={(call) => call.id}>
                            {(call) => (
                                <li class="flex items-center gap-3">
                                    <span class="flex min-w-0 flex-1 flex-col">
                                        <span class="truncate">{call().agent}</span>
                                        <Text variant="small" tone="muted" class="truncate">{[workOf(call()), progressOf(call())].filter(Boolean).join(' · ')}</Text>
                                    </span>
                                    <Button size="sm" variant="outline" class="flex-none" aria-label={`Stop: ${workOf(call())}`} onClick={() => void stopCall(call().id)}>Stop</Button>
                                </li>
                            )}
                        </For>
                    </ul>
                </Show>
            </PageSection>

            <PageSection title="What agents can do">
                <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
                    <li>Read, make, change and delete saved requests, collections and environments. What they change is kept, so that it can be undone.</li>
                    <li>Send requests and run collections, to this computer and to servers you allowed.</li>
                </Text>
            </PageSection>
            <PageSection title="What they cannot do">
                <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
                    <li>Read the value of a Secret variable, or of a token, password or key typed in a request.</li>
                    <li>Use or change a protected environment.</li>
                    <li>Choose a file on your computer, or change Wayfare's settings.</li>
                </Text>
            </PageSection>
            <PageSection title="Keep in mind">
                <Advice/>
                <p><SafetyGuide/></p>
            </PageSection>
        </div>
    );
}
