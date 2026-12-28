import {Browser} from "@wailsio/runtime";
import {For} from "solid-js";
import {Button, Icon, IconName, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {AGENT_SAFETY} from "../lib/links";
import {setMcpError} from "./mcp";

const openGuide = () => void Browser.OpenURL(AGENT_SAFETY).catch((error: unknown) => setMcpError(failedWith('Could not open the guide.', error)));

/** Opens docs/agent-safety.md, which has it all. */
export function SafetyGuide() {
    return <Button variant="link" onClick={openGuide}>Read the safety guide</Button>;
}

const advice = [
    {icon: IconName.ShieldCheck, title: 'Protect production', why: 'Mark it as Protected in Environments. Agents cannot use it, or send to its servers.'},
    {icon: IconName.User, title: 'Use test accounts', why: 'Agents can do all that your sign-in can. A DELETE they send cannot be undone.'},
    {icon: IconName.Lock, title: 'Mark secrets as Secret', why: 'Agents can use tokens and passwords, but are not shown their values.'},
    {icon: IconName.Globe, title: 'Responses are shared', why: 'They go to the agent, and so to the company that runs it.'},
];

/** What Wayfare cannot prevent, so what the user should do first. */
export function Advice() {
    return (
        <ul class="grid grid-cols-2 gap-3">
            <For each={advice}>
                {(item) => (
                    <li class="flex items-start gap-3">
                        {/* as high as the title's line, so that it is centred on it */}
                        <span class="flex h-5 items-center"><Icon name={item.icon} tone="muted"/></span>
                        <span class="flex min-w-0 flex-col">
                            {item.title}
                            <Text variant="small" tone="muted">{item.why}</Text>
                        </span>
                    </li>
                )}
            </For>
        </ul>
    );
}
