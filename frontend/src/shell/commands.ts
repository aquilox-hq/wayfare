// What the command palette offers for what has been typed.
import {collectionNames, currentCollection, foldersOf, library} from "../collections/collections";
import {consoleToggleLabel, toggleConsole} from "../console/console";
import type {Method} from "../lib/method";
import {openEnvironments, openSettings, SettingId, openImport} from "../dialogs/dialogs";
import {activeEnvironment, environments} from "../environments/environments";
import {formatLimit} from "../lib/format";
import {Key} from "./shortcuts";
import {readPlace} from "../lib/savedPath";
import {openRunner, runners, runnerTitle} from "../runner/runner";
import {changeSettings, settings, Theme} from "../settings/settings";
import {switchCollection} from "../collections/collectionFiles";
import {copyCurl} from "../request/curl";
import {save} from "../request/saving";
import {active, nameOf, openNew, openSaved, placeOf, show, showRunner, state} from "../request/store";

export type CommandGroup = 'Requests' | 'Tabs' | 'Switch' | 'Actions' | 'Settings' | 'Groups';

// "/requests users" looks only among the requests
const PREFIX = '/';

export type Command = {
    /** Tells one from another; two requests can share a name. */
    id: string;
    group: CommandGroup;
    label: string;
    /** Shown at the end: a folder or a shortcut. */
    hint?: string;
    method?: Method;
    /** Searched as well as the label. */
    also?: string;
} & (
    | {run: () => void; complete?: undefined}
    /** Not run: picking it puts this in the field. */
    | {complete: string; run?: undefined}
);

const requests = (): Command[] => (library().requests ?? [])
    .filter((r) => r.collection === currentCollection())
    .map((saved) => ({
        id: `request:${saved.path}`,
        group: 'Requests',
        label: saved.request.name,
        hint: saved.folder || undefined,
        method: saved.request.method as Method,
        also: `${saved.request.method} ${saved.request.url} ${saved.folder}`,
        run: () => openSaved(saved),
    }));

/** The open tabs, in the order the strip shows them: requests, then runners. */
const tabs = (): Command[] => [
    ...state.open.map((request): Command => ({
        id: `tab:${request.id}`,
        group: 'Tabs',
        label: nameOf(request),
        hint: readPlace(placeOf(request) ?? '').folder || undefined, // its folder, if it is in one
        method: request.method,
        also: `${request.method} ${request.url}`,
        run: () => show(request.id),
    })),
    ...runners.open.map((runner): Command => ({
        id: `runner:${runner.id}`,
        group: 'Tabs',
        label: runnerTitle(runner),
        run: () => showRunner(runner.id),
    })),
];

const switches = (): Command[] => {
    const used = activeEnvironment();
    return [
        ...collectionNames().filter((name) => name !== currentCollection()).map((name): Command => ({
            id: `collection:${name}`,
            group: 'Switch',
            label: `Switch to collection ${name}`,
            run: () => switchCollection(name),
        })),
        ...environments().filter((e) => e.id !== used?.id).map((e): Command => ({
            id: `environment:${e.id}`,
            group: 'Switch',
            label: `Use environment ${e.name}`,
            run: () => changeSettings({environment: e.id}),
        })),
        ...(used ? [{id: 'environment:', group: 'Switch' as const, label: 'Use no environment', run: () => changeSettings({environment: ''})}] : []),
    ];
};

const actions = (): Command[] => {
    const all: (Command | false)[] = [
        {id: 'new', group: 'Actions', label: 'New tab', hint: Key.NewTab, run: openNew},
        {id: 'save', group: 'Actions', label: 'Save request', hint: Key.Save, run: () => void save()},
        // only what would work
        !!active().url.trim() && {id: 'curl', group: 'Actions', label: 'Copy as cURL', run: () => void copyCurl(active())},
        !!currentCollection() && {id: 'run', group: 'Actions', label: 'Run collection', also: 'test runner', run: () => openRunner(currentCollection())},
        ...foldersOf(currentCollection()).map((folder): Command => ({
            id: `run:${folder}`, group: 'Actions', label: `Run folder ${folder}`, also: 'test runner', run: () => openRunner(currentCollection(), folder),
        })),
        {id: 'import', group: 'Actions', label: 'Import collection', run: openImport},
        {id: 'environments', group: 'Actions', label: 'Environments', also: 'variables', run: openEnvironments},
        {id: 'console', group: 'Actions', label: consoleToggleLabel(), hint: Key.Console, also: 'log network', run: toggleConsole},
        {id: 'settings', group: 'Actions', label: 'Settings', hint: Key.Settings, also: 'preferences theme', run: () => openSettings()},
    ];
    return all.filter((c) => c !== false);
};

// The settings changed often enough to be worth a command; the rest are in Settings.
const preferences = (): Command[] => {
    const now = settings();
    const state = (on: boolean) => (on ? 'On' : 'Off');
    const toggle = (id: 'followRedirects' | 'verifyTls' | 'cookies', what: string, also: string): Command => ({
        id: `setting:${id}`,
        group: 'Settings',
        label: `Turn ${now[id] ? 'off' : 'on'} ${what}`,
        hint: `Now ${state(now[id]).toLowerCase()}`,
        also,
        run: () => changeSettings({[id]: !now[id]}),
    });
    const themes = [[Theme.ThemeDark, 'dark'], [Theme.ThemeLight, 'light'], [Theme.ThemeSystem, 'system']] as const;
    return [
        ...themes.filter(([theme]) => theme !== now.theme).map(([theme, name]): Command => ({
            id: `theme:${name}`,
            group: 'Settings',
            label: `Use ${name} theme`,
            also: 'appearance',
            run: () => changeSettings({theme}),
        })),
        toggle('followRedirects', 'redirect following', 'follow redirects'),
        toggle('verifyTls', 'TLS verification', 'certificates ssl'),
        toggle('cookies', 'cookies', ''),
        {
            id: 'setting:timeout',
            group: 'Settings',
            label: 'Change timeout',
            hint: formatLimit(now.timeout),
            run: () => openSettings(SettingId.Timeout),
        },
    ];
};

const groups = {Requests: requests, Tabs: tabs, Switch: switches, Actions: actions, Settings: preferences};
type Searched = keyof typeof groups;

/** A query that names a group, or is on its way to naming one, taken apart. */
function parse(query: string) {
    if (!query.startsWith(PREFIX)) return undefined;
    const space = query.indexOf(' ');
    const typed = query.slice(PREFIX.length, space < 0 ? undefined : space).toLowerCase();
    const names = (Object.keys(groups) as Searched[]).filter((name) => name.toLowerCase().startsWith(typed));
    // a path such as /users names no group, and is searched for like any other text
    if (!names.length) return undefined;
    // once a space follows, enough of a name to mean one group will do
    const chosen = space < 0 ? undefined : names.length === 1 ? names[0] : names.find((name) => name.toLowerCase() === typed);
    if (space >= 0 && !chosen) return undefined;
    return {names, chosen, text: space < 0 ? '' : query.slice(space + 1)};
}

/** What of a query the sidebar should be filtered by. */
export const searchText = (query: string) => parse(query)?.text ?? query;

/**
 * Those holding every word typed. Saved requests and open tabs can be many, and
 * would bury the commands, so they are listed only after "/requests " or "/tabs ".
 * After "/group " only that group's are listed; while the group is being typed,
 * the groups are offered.
 */
export function findCommands(query: string): Command[] {
    const parsed = parse(query);
    if (parsed && !parsed.chosen) {
        return parsed.names.map((name) => ({
            id: `group:${name}`,
            group: 'Groups',
            label: `${PREFIX}${name.toLowerCase()}`,
            complete: `${PREFIX}${name.toLowerCase()} `,
        }));
    }
    const words = (parsed?.text ?? query).toLowerCase().split(/\s+/).filter(Boolean);
    const matching = (commands: Command[]) => commands.filter((c) => {
        const text = `${c.label} ${c.also ?? ''}`.toLowerCase();
        return words.every((word) => text.includes(word));
    });
    if (parsed?.chosen) return matching(groups[parsed.chosen]());
    return [
        ...matching(switches()),
        ...matching(actions()),
        ...matching(preferences()),
    ];
}
