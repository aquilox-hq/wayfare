import {createEffect, createSignal, Show} from "solid-js";
import {Bar, ErrorText, IconName, Modal, panelId, Tabs} from "../design-system";
import {ConnectPanel} from "./ConnectPanel";
import {mcpError, setMcpError} from "./mcp";
import {StatusPanel} from "./StatusPanel";

enum Section {
    Status = 'Status',
    Connect = 'Connect',
}

const sectionIcons: Record<Section, IconName> = {
    [Section.Status]: IconName.Info,
    [Section.Connect]: IconName.Terminal,
};

const TABS = 'mcp';

/** The MCP server: how it is and what agents do, and how one is set up. */
export function McpDialog(props: {open: boolean; onClose: () => void}) {
    const [section, setSection] = createSignal(Section.Status);
    // it starts at Status each time, with no error of the time before
    createEffect(() => props.open, () => {
        setSection(Section.Status);
        setMcpError('');
    });

    return (
        <Modal title="MCP server" icon={IconName.Plug} size="lg" sidebar open={props.open} onClose={props.onClose}>
            <div class="flex h-120">
                <Bar edge="right" surface="surface" class="w-40 flex-none p-2">
                    <Tabs
                        name={TABS}
                        label="MCP server sections"
                        vertical
                        value={section()}
                        onChange={setSection}
                        tabs={Object.values(Section).map((id) => ({id, label: id, icon: sectionIcons[id]}))}
                    />
                </Bar>
                <Bar edge="none" surface="well-soft" class="flex min-w-0 flex-1 flex-col">
                    {/* each section scrolls by itself, so that it opens at its top */}
                    <Show when={mcpError()}><ErrorText class="flex-none px-4 pt-4">{mcpError()}</ErrorText></Show>
                    <div id={panelId(TABS, Section.Status)} role="tabpanel" aria-label={Section.Status} class="min-h-0 flex-1 overflow-auto p-4" hidden={section() !== Section.Status}>
                        <StatusPanel shown={props.open && section() === Section.Status}/>
                    </div>
                    <div id={panelId(TABS, Section.Connect)} role="tabpanel" aria-label={Section.Connect} class="min-h-0 flex-1 overflow-auto p-4" hidden={section() !== Section.Connect}>
                        <ConnectPanel shown={props.open && section() === Section.Connect}/>
                    </div>
                </Bar>
            </div>
        </Modal>
    );
}
