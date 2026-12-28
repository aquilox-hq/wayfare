import {createSignal, For, Match, Show, Switch as Choose} from "solid-js";
import {AgentService, type Done} from "../../bindings/wayfare/internal/services/agents";
import {Button, Divided, EmptyState, ErrorText, Loading, Pill, Text} from "../design-system";
import {createKeepingFocus} from "../extensions/keepFocus";
import {ago} from "../lib/format";
import {createLoad} from "../load";
import {agentChanges, undoChange} from "./mcp";

/** What agents changed in the saved work, the newest first, to be undone. */
export function ChangesPanel(props: {shown: boolean}) {
    let panel!: HTMLDivElement;
    const keepingFocus = createKeepingFocus(() => props.shown, () => panel);
    const [undoing, setUndoing] = createSignal(false);
    const [tries, setTries] = createSignal(0);
    const changes = createLoad({
        // read only while it is on screen
        key: () => (props.shown ? 'changes' : undefined),
        ask: async () => await AgentService.Changes() ?? [],
        empty: [] as Done[],
        failure: 'What agents changed could not be read.',
        again: () => [agentChanges(), tries()],
    });

    const undo = async (id: number) => {
        setUndoing(true);
        await undoChange(id);
        setUndoing(false);
    };

    return (
        <div ref={panel} class="flex flex-col gap-3">
            <Text as="p" tone="muted">What agents changed in your saved work, the newest 200. Undo is refused if you changed the same thing since, and cannot itself be undone. Requests that were sent cannot be taken back.</Text>
            <Choose>
                <Match when={changes.error()}>
                    <div class="flex items-center gap-3">
                        <ErrorText class="min-w-0 flex-1">{changes.error()}</ErrorText>
                        <Button size="sm" variant="outline" class="flex-none" onClick={() => setTries((n) => n + 1)}>Try again</Button>
                    </div>
                </Match>
                <Match when={changes.loading()}><Loading>Loading the changes…</Loading></Match>
                <Match when={!changes.value().length}><EmptyState>Agents have not changed anything.</EmptyState></Match>
                <Match when={true}>
                    <Divided as="ul">
                        <For each={changes.value()} keyed={(change) => change.id}>
                            {(change) => (
                                <li class="flex items-center gap-3 py-2">
                                    <span class="flex min-w-0 flex-1 flex-col">
                                        <span class="truncate" title={change().on}>{change().what} · {change().on}</span>
                                        <Text variant="small" tone="muted" class="truncate">By {change().agent}, {ago(change().at)}</Text>
                                    </span>
                                    <Show
                                        when={!change().undone}
                                        fallback={<Pill>Undone</Pill>}
                                    >
                                        <Button
                                            size="sm"
                                            variant="outline"
                                            class="flex-none"
                                            disabled={undoing()}
                                            aria-label={`Undo: ${change().what} · ${change().on}`}
                                            onClick={() => void keepingFocus(() => undo(change().id))}
                                        >
                                            Undo
                                        </Button>
                                    </Show>
                                </li>
                            )}
                        </For>
                    </Divided>
                </Match>
            </Choose>
        </div>
    );
}
