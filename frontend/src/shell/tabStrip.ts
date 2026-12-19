// The order of the tab strip, where request tabs and runner tabs may be mixed. The store keeps
// the request tabs and runner.ts the runner tabs, each in a list of its own; this module keeps
// how the two lists interleave, as the user has dragged them.
import {createMemo, createRoot, createSignal} from "solid-js";
import type {OpenRequest} from "../request/request";
import {orderRunnerTabs, runners, runnerTitle, type Runner} from "../runner/runner";
import {nameOf, orderTabs, state} from "../request/store";

/** A tab of the strip: a request's, or a runner's. */
export type StripTab = {request: OpenRequest; runner?: undefined} | {runner: Runner; request?: undefined};

/** Tells tabs apart: request and runner ids are counted separately, so they may be equal. */
export const stripKey = (tab: StripTab) => (tab.request ? `request:${tab.request.id}` : `runner:${tab.runner.id}`);

export const stripName = (tab: StripTab) => (tab.request ? nameOf(tab.request) : runnerTitle(tab.runner));

// The strip's order as the user left it, by key. A tab opened since is not in it yet.
const [order, setOrder] = createSignal<string[]>([]);

/** The tabs in the order the strip shows them. */
export const stripTabs = createRoot(() => createMemo(() => {
    // the order they would have if never moved: request tabs, then runner tabs
    const natural: StripTab[] = [...state.open.map((request) => ({request})), ...runners.open.map((runner) => ({runner}))];
    const byKey = new Map(natural.map((tab) => [stripKey(tab), tab]));
    const keys = order().filter((key) => byKey.has(key));
    // A tab not placed yet goes right after the one before it in the natural order, which has
    // been placed by then: a duplicate lands beside its original, a new tab after the last of
    // its kind, and the first tab of all at the start.
    natural.forEach((tab, i) => {
        const key = stripKey(tab);
        if (keys.includes(key)) return;
        const after = i === 0 ? -1 : keys.indexOf(stripKey(natural[i - 1]));
        keys.splice(after + 1, 0, key);
    });
    return keys.map((key) => byKey.get(key)!);
}));

/** Move the tab at one place in the strip to another. */
export function moveStripTab(from: number, to: number) {
    const tabs = [...stripTabs()];
    if (from === to || to < 0 || to >= tabs.length) return;
    const [tab] = tabs.splice(from, 1);
    tabs.splice(to, 0, tab);
    setOrder(tabs.map(stripKey));
    // Each list keeps the strip's order too, so that closing a tab shows the neighbour beside it
    // and the command palette lists the tabs as they are.
    orderTabs(tabs.flatMap((t) => (t.request ? [t.request.id] : [])));
    orderRunnerTabs(tabs.flatMap((t) => (t.runner ? [t.runner.id] : [])));
}
