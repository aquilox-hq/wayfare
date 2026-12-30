import {createEffect, Show} from "solid-js";
import {Button, createKeepingFocus, ErrorText, Icon, IconBadge, IconName, PageSection, Text} from "../design-system";
import {closeSettings, openMcp} from "../dialogs/dialogs";
import {toolIcons} from "../extensions/toolIcons";
import {MCP_ID} from "../lib/extensions";
import {CutOff} from "../lib/mcp";
import {SafetyGuide} from "./Advice";
import {createCutOff, CutOffQuestion} from "./CutOffQuestion";
import {enableMcp, mcp, mcpError} from "./mcp";
import {McpEnabledPill} from "./McpPill";

/** The page of the MCP server in Extensions, which enables and disables it. Its dialog turns it on. */
export function McpPage(props: {shown: boolean}) {
    let actions!: HTMLDivElement;
    const cutOff = createCutOff();
    // Enable and Disable take each other's place
    const keepingFocus = createKeepingFocus(() => props.shown, () => actions);
    createEffect(() => props.shown, () => cutOff.forget());

    const enable = () => void keepingFocus(() => enableMcp(true));
    const disable = (button: HTMLElement) => cutOff.ask({cut: CutOff.Disabling, action: 'Disable', run: () => void keepingFocus(() => enableMcp(false)), from: button});
    const manage = () => {
        closeSettings();
        openMcp();
    };

    return (
        <div class="flex w-full flex-col gap-4">
            <div class="flex items-center gap-3">
                <IconBadge tone="neutral" size="lg" picture={toolIcons[MCP_ID]}><Icon name={IconName.Plug} size="lg"/></IconBadge>
                <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                        <Text as="h3" variant="subtitle">MCP server</Text>
                        <span role="status"><McpEnabledPill/></span>
                    </div>
                    <Text as="p" variant="small" tone="muted">Lets AI agents use Wayfare.</Text>
                </div>
                <div ref={actions} class="flex flex-none gap-2">
                    <Show when={mcp()}>
                        <Show when={mcp()?.enabled} fallback={<Button size="sm" variant="primary" onClick={enable}>Enable</Button>}>
                            <Button size="sm" variant="primary" onClick={manage}>Manage</Button>
                            <Button size="sm" variant="outline" onClick={(e) => disable(e.currentTarget)}>Disable</Button>
                        </Show>
                    </Show>
                </div>
            </div>
            <CutOffQuestion of={cutOff}/>
            <Show when={mcpError()}><ErrorText>{mcpError()}</ErrorText></Show>
            <Show when={mcp()}>
                <Text as="p" tone="muted">
                    {mcp()?.enabled
                        ? 'It has a row in the sidebar. Press Manage to turn the server on or off, and to set up an agent.'
                        : 'Enable adds a row to the sidebar. The server stays off until you turn it on there.'}
                </Text>
            </Show>

            <PageSection title="Overview">
                <p>With it, an agent can build requests, send them, run collections, read the results and fix what fails.</p>
                <Text as="ul" tone="muted" class="flex list-disc flex-col gap-1 pl-5">
                    <li>Only programs on this computer that have its key can use it, and only while Wayfare is open.</li>
                    <li>What an agent sends is in the console and in History.</li>
                    <li>Turning it off, or disabling it, cuts off every agent at once.</li>
                </Text>
            </PageSection>

            <PageSection title="Information">
                <dl class="grid grid-cols-[80px_1fr] gap-y-2">
                    <Text as="dt" tone="muted">Publisher</Text>
                    <dd>Wayfare. It is part of the app, so there is nothing to install.</dd>
                    <Show when={mcp()}>
                        <Text as="dt" tone="muted">Address</Text>
                        <Text as="dd" variant="code" select class="break-all">{mcp()!.address}</Text>
                    </Show>
                    <Text as="dt" tone="muted">Guide</Text>
                    <dd><SafetyGuide/></dd>
                </dl>
            </PageSection>
        </div>
    );
}
