// What the screen says of the MCP server: what agents do, what turning it off would
// cut short, and how an agent is set up.
import type {Activity, Status} from "../../bindings/wayfare/internal/services/agents";
import {plural} from "./format";

/** An agent thinks between its calls, so one heard from this lately may be in the middle of a job. */
const LATELY = 60_000;

/** What cuts off every agent, as the start of a sentence. */
export enum CutOff {
    TurningOff = 'Turning it off',
    NewKey = 'A new key',
    Port = 'Another port',
}

const raised = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

/** How far a run is, or '' for a call that is not one. */
export const progressOf = (call: Activity) => (call.total ? `${call.done} of ${call.total} requests sent` : '');

/** What a call does, and on what: "Run a collection · Shop". */
export const workOf = (call: Activity) => [call.what, call.on].filter(Boolean).join(' · ');

/** The calls going on, as a sentence, or '' if there is none. A run is named before the others. */
export function workingText(active: Activity[] | null): string {
    const calls = active ?? [];
    const first = calls.find((call) => call.total) ?? calls[0];
    if (!first) return '';
    const doing = first.total ? `is running ${first.on} (${progressOf(first)})` : `is working (${workOf(first)})`;
    const others = calls.length > 1 ? `, and ${plural(calls.length - 1, 'other call')} ${calls.length === 2 ? 'is' : 'are'} going on` : '';
    return `${raised(first.agent)} ${doing}${others}.`;
}

/** What to ask before agents are cut off, or '' if none is at work. */
export function cutOffText(status: Status, cut: CutOff, now = Date.now()): string {
    const working = workingText(status.active);
    if (working) {
        const running = status.active?.some((call) => call.total);
        return `${working} ${cut} stops ${running ? 'the run. Requests already sent cannot be taken back.' : 'that.'}`;
    }
    if (status.last.agent && now - status.last.at < LATELY) {
        return `${raised(status.last.agent)} was at work less than a minute ago. ${cut} cuts it off, perhaps in the middle of a job.`;
    }
    return '';
}

/** The port typed, or undefined if it cannot be one: those below 1024 belong to the system. */
export function readPort(text: string): number | undefined {
    const port = /^\d+$/.test(text.trim()) ? Number(text) : 0;
    return port >= 1024 && port <= 65535 ? port : undefined;
}

/** How one agent is set up. */
type AgentSetup = {
    /** Where the text goes. */
    how: string;
    /** What to copy. */
    text: (address: string, key: string) => string;
};

const HEADER = 'Authorization';
const bearer = (key: string) => `Bearer ${key}`;
const json = (value: unknown) => JSON.stringify(value, null, 2);
const httpServer = (address: string, key: string) => ({type: 'http', url: address, headers: {[HEADER]: bearer(key)}});

/** The agents whose setup is known, by name: one that suits most, then the others in the order of the alphabet. */
export const agentSetups = {
    'Any agent': {
        how: 'Most agents list their MCP servers in a JSON file like this one. The guide of yours says where it is, and if it needs another form.',
        text: (address, key) => json({mcpServers: {wayfare: httpServer(address, key)}}),
    },
    'Claude Code': {
        how: 'Run this once in a terminal.',
        text: (address, key) => `claude mcp add --scope user --transport http wayfare ${address} --header "${HEADER}: ${bearer(key)}"`,
    },
    'Codex': {
        how: 'Add this to ~/.codex/config.toml.',
        text: (address, key) => `[mcp_servers.wayfare]\nurl = "${address}"\nhttp_headers = { "${HEADER}" = "${bearer(key)}" }`,
    },
    'Gemini CLI': {
        how: 'Run this once in a terminal.',
        text: (address, key) => `gemini mcp add --scope user --transport http --header "${HEADER}: ${bearer(key)}" wayfare ${address}`,
    },
    'VS Code': {
        how: 'Run “MCP: Open User Configuration” from its command palette, and add this server there.',
        text: (address, key) => json({servers: {wayfare: httpServer(address, key)}}),
    },
} satisfies Record<string, AgentSetup>;

export type AgentName = keyof typeof agentSetups;
export const agentNames = Object.keys(agentSetups) as AgentName[];
