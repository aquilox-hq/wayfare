import {Switch} from "../design-system";
import {CutOff} from "../lib/mcp";
import type {createCutOff} from "./CutOffQuestion";
import {mcp, turnMcp} from "./mcp";

/** Turns the MCP server on and off, through the question of the place it is in. */
export function McpSwitch(props: {cutOff: ReturnType<typeof createCutOff>}) {
    const flip = (box: HTMLInputElement) => {
        const on = box.checked;
        // it shows how the server is, so it moves only once that has changed
        box.checked = mcp()?.on ?? false;
        if (on) void turnMcp(true);
        else props.cutOff.ask({cut: CutOff.TurningOff, action: 'Turn off', run: () => void turnMcp(false), from: box});
    };
    return <Switch class="flex-none" aria-label="MCP server" disabled={!mcp()} checked={mcp()?.on ?? false} onChange={(e) => flip(e.currentTarget)}/>;
}
