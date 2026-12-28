import {Show} from "solid-js";
import {Icon, IconName, MethodTag, StatusDot} from "../design-system";
import {holdsWork} from "../request/store";
import {Phase} from "../runner/runner";
import type {StripTab} from "./tabStrip";

/** Before a tab's name: its request's method, or the runner's icon. */
export function TabLead(props: {tab: StripTab; column?: boolean}) {
    return (
        <Show
            when={props.tab.request}
            // in the strip, its margin makes up the 6px a method tag's own width leaves; in a list, it is in the tags' column
            fallback={<span class={props.column ? 'flex w-10 flex-none' : 'mr-0.5 flex'}><Icon name={IconName.Play} size="xs" tone="accent"/></span>}
        >
            {(request) => <MethodTag method={request().method} width={props.column ? 'sm' : undefined}/>}
        </Show>
    );
}

/** After a tab's name: a dot for unsaved work, or for a run going on. */
export function TabStatus(props: {tab: StripTab}) {
    return (
        <>
            <Show when={props.tab.request && holdsWork(props.tab.request)}><StatusDot variant="muted" label="Unsaved changes"/></Show>
            <Show when={props.tab.runner?.phase === Phase.Running}><StatusDot variant="info" label={props.tab.runner?.paused ? 'Paused' : 'Running'}/></Show>
        </>
    );
}
