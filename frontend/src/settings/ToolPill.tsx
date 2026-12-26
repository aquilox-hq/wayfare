import {Match, Switch as Choose} from "solid-js";
import {Pill} from "../design-system";
import {tool, toolError, ToolState, ToolWork, toolWork} from "./extensions";

/** How the command line tool is, in a word or two: in the list, and on its page. */
export function ToolPill() {
    const is = (state: ToolState) => tool()?.state === state;
    return (
        <Choose>
            <Match when={toolWork() === ToolWork.Installing}><Pill>Downloading…</Pill></Match>
            <Match when={toolWork() === ToolWork.Removing}><Pill>Uninstalling…</Pill></Match>
            <Match when={toolWork() === ToolWork.Deleting}><Pill>Deleting…</Pill></Match>
            <Match when={!tool() && !toolError()}><Pill>Loading…</Pill></Match>
            <Match when={is(ToolState.Absent)}><Pill>Not installed</Pill></Match>
            <Match when={is(ToolState.Installed)}><Pill variant="success">Installed</Pill></Match>
            <Match when={is(ToolState.Outdated)}><Pill variant="accent">Update available</Pill></Match>
            <Match when={is(ToolState.Foreign)}><Pill variant="warning">Another file in its place</Pill></Match>
            <Match when={is(ToolState.Unavailable)}><Pill>Not available</Pill></Match>
            <Match when={is(ToolState.Sandboxed)}><Pill>Separate download</Pill></Match>
        </Choose>
    );
}
