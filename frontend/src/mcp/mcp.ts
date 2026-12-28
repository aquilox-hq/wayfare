// The MCP server, with which AI agents use the app. Go runs it; this holds how it is,
// for its row in the sidebar, its dialog and its page in Extensions, and has the
// screen read again what an agent changed.
import {Clipboard, Events} from "@wailsio/runtime";
import {createSignal} from "solid-js";
import {McpChanged, McpStatus} from "../../bindings/events";
import {AgentService, type Status} from "../../bindings/wayfare/internal/services/agents";
import {currentCollection, loadCollections} from "../collections/collections";
import {loadScriptVariables, refreshEnvironments} from "../environments/environments";
import {historyChanged} from "../history/history";
import {failedWith} from "../lib/errors";
import {keptRunsChanged} from "../runner/keptRuns";

const [mcp, setMcp] = createSignal<Status | undefined>(undefined);
/** Counts what agents changed in the saved work, for the list of it to be read again. */
const [agentChanges, setAgentChanges] = createSignal(0);
const [mcpError, setMcpError] = createSignal('');
export {agentChanges, mcp, mcpError, setMcpError};

let loading: Promise<void> | undefined;
let outdated = false; // it changed while it was being read

async function read() {
    try {
        do {
            outdated = false;
            setMcp(await AgentService.Status());
        } while (outdated);
    } catch (error) {
        setMcpError(failedWith('Could not read how the MCP server is.', error));
    } finally {
        loading = undefined;
    }
}

/** Ask Go how the server is. A run pushes many changes, so one read at a time answers for all that came meanwhile. */
export function loadMcp(): Promise<void> {
    outdated = true;
    loading ??= read();
    return loading;
}

Events.On(McpStatus, () => { void loadMcp(); });
Events.On(McpChanged, ({data}) => {
    if (data.collections || data.environments) setAgentChanges((n) => n + 1);
    if (data.collections) void loadCollections();
    if (data.environments) {
        void refreshEnvironments();
        void loadScriptVariables(currentCollection());
    }
    if (data.history) historyChanged();
    if (data.runs) keptRunsChanged();
});

/** Have Go change something, and say whether it did; why not is shown. */
async function change(call: () => Promise<void>, failure: string) {
    setMcpError('');
    let done = true;
    try {
        await call();
    } catch (error) {
        done = false;
        setMcpError(failedWith(failure, error));
    }
    await loadMcp();
    return done;
}

export const enableMcp = (enabled: boolean) => change(() => AgentService.Enable(enabled), `Could not ${enabled ? 'enable' : 'disable'} the MCP server.`);
export const turnMcp = (on: boolean) => change(() => AgentService.Turn(on), `Could not turn the MCP server ${on ? 'on' : 'off'}.`);
export const setMcpPort = (port: number) => change(() => AgentService.SetPort(port), 'Could not change the port.');
export const deleteMcpKey = (id: number) => change(() => AgentService.DeleteKey(id), 'Could not delete the key.');
export const stopCall = (id: number) => change(() => AgentService.Stop(id), 'Could not stop it.');

export const allowServer = (server: string) => change(() => AgentService.Allow(server), 'Could not allow the server.');
export const removeServer = (server: string) => change(() => AgentService.Disallow(server), 'Could not remove the server.');
export const allowMoreSends = () => change(() => AgentService.AllowMore(), 'Could not allow more requests.');
export const undoChange = (id: number) => change(() => AgentService.Undo(id), 'Could not undo.');

/** Make one more key. It throws why it could not, for the form that asked for the name to show. */
export async function addMcpKey(name: string) {
    await AgentService.AddKey(name);
    await loadMcp();
}

/** A key itself, asked for only as the user shows or copies it; '' if it could not be read. */
export async function readKey(id: number): Promise<string> {
    setMcpError('');
    try {
        return await AgentService.Key(id);
    } catch (error) {
        setMcpError(failedWith('Could not read the key.', error));
        return '';
    }
}

/** Copy a text made with a key, and say whether that was done. */
async function copyWith(id: number, text: (key: string) => string): Promise<boolean> {
    const key = await readKey(id);
    if (!key) return false;
    try {
        await Clipboard.SetText(text(key));
        return true;
    } catch (error) {
        setMcpError(failedWith('Could not copy.', error));
        return false;
    }
}
export const copyKey = (id: number) => copyWith(id, (key) => key);
/** Copy how an agent is set up, with a key. */
export const copySetup = (id: number, setup: (address: string, key: string) => string) => copyWith(id, (key) => setup(mcp()?.address ?? '', key));
