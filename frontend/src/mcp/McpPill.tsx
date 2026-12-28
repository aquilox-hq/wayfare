import {Match, Switch as Choose} from "solid-js";
import {Pill} from "../design-system";
import {mcp, mcpError} from "./mcp";

/** Whether the MCP server is enabled: in the list of extensions, and on its page. */
export function McpEnabledPill() {
    return (
        <Choose>
            <Match when={!mcp() && !mcpError()}><Pill>Loading…</Pill></Match>
            <Match when={mcp()?.enabled}><Pill variant="success">Enabled</Pill></Match>
            <Match when={mcp()}><Pill>Disabled</Pill></Match>
        </Choose>
    );
}

/** How the server itself is, in a word or two: in its dialog. */
export function McpPill() {
    return (
        <Choose>
            <Match when={!mcp() && !mcpError()}><Pill>Loading…</Pill></Match>
            <Match when={mcp()?.on && mcp()?.problem}><Pill variant="warning">Not working</Pill></Match>
            <Match when={mcp()?.on}><Pill variant="success">On</Pill></Match>
            <Match when={mcp()}><Pill>Off</Pill></Match>
        </Choose>
    );
}
