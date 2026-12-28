import {Match, Switch as Choose} from "solid-js";
import {Pill} from "../design-system";
import {mcp, mcpError} from "./mcp";

/** How the MCP server is, in a word or two: in the list of extensions, and on its page. */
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
