import {Browser} from "@wailsio/runtime";
import {Button, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {AGENT_SAFETY} from "../lib/links";
import {setMcpError} from "./mcp";

const openGuide = () => void Browser.OpenURL(AGENT_SAFETY).catch((error: unknown) => setMcpError(failedWith('Could not open the guide.', error)));

/** Opens docs/agent-safety.md, which has it all. */
export function SafetyGuide() {
    return <Button variant="link" onClick={openGuide}>Read the safety guide</Button>;
}

/** What Wayfare cannot prevent, so what the user should do first. */
export function Advice() {
    return (
        <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
            <li>Mark production as Protected in Environments. Agents cannot use it, or send to its servers.</li>
            <li>Use test accounts. On a server they may send to, agents can do all that your sign-in can, and a DELETE sent there cannot be undone.</li>
            <li>Mark tokens and passwords as Secret. Agents can use them, but are not shown their values.</li>
            <li>Responses go to the agent, and so to the company that runs it.</li>
        </Text>
    );
}
