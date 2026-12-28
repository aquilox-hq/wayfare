import {createEffect, createSignal, Show} from "solid-js";
import {plural} from "../lib/format";
import {Bar, ErrorText, IconName, Modal, panelId, Tabs} from "../design-system";
import {ChangesPanel} from "./ChangesPanel";
import {ConnectPanel} from "./ConnectPanel";
import {mcp, mcpError, setMcpError} from "./mcp";
import {ServersPanel} from "./ServersPanel";
import {StatusPanel} from "./StatusPanel";

enum Section {
    Status = 'Status',
    Connect = 'Connect',
    Servers = 'Servers',
    Changes = 'Changes',
}

const sectionIcons: Record<Section, IconName> = {
    [Section.Status]: IconName.Info,
    [Section.Connect]: IconName.Terminal,
    [Section.Servers]: IconName.Globe,
    [Section.Changes]: IconName.History,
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

    // servers that agents were refused wait for the user, so the tab counts them
    const askedFor = () => {
        const count = mcp()?.asked?.length ?? 0;
        return count ? {count: String(count), status: {variant: 'warning' as const, label: `${plural(count, 'server')} asked for`}} : {};
    };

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
                        tabs={Object.values(Section).map((id) => ({id, label: id, icon: sectionIcons[id], ...(id === Section.Servers ? askedFor() : {})}))}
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
                    <div id={panelId(TABS, Section.Servers)} role="tabpanel" aria-label={Section.Servers} class="min-h-0 flex-1 overflow-auto p-4" hidden={section() !== Section.Servers}>
                        <ServersPanel shown={props.open && section() === Section.Servers}/>
                    </div>
                    <div id={panelId(TABS, Section.Changes)} role="tabpanel" aria-label={Section.Changes} class="min-h-0 flex-1 overflow-auto p-4" hidden={section() !== Section.Changes}>
                        <ChangesPanel shown={props.open && section() === Section.Changes}/>
                    </div>
                </Bar>
            </div>
        </Modal>
    );
}
