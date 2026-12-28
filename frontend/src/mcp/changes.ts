// What agents changed in the saved work, which is kept on disk: the list of it, and the
// newest of it in Status.
import {type Accessor, createSignal} from "solid-js";
import {AgentService, type Done} from "../../bindings/wayfare/internal/services/agents";
import {createLoad} from "../load";
import {agentChanges} from "./mcp";

/** The changes, the newest first, read while `shown` and again as an agent changes something. Call it in a component. */
export function createChanges(shown: Accessor<boolean>) {
    const [tries, setTries] = createSignal(0);
    const changes = createLoad({
        // read only while it is on screen
        key: () => (shown() ? 'changes' : undefined),
        ask: async () => await AgentService.Changes() ?? [],
        empty: [] as Done[],
        failure: 'What agents changed could not be read.',
        again: () => [agentChanges(), tries()],
    });
    return {...changes, retry: () => setTries((n) => n + 1)};
}
