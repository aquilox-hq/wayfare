// What the command palette offers for what has been typed.
import {collectionNames, currentCollection, foldersOf, library} from "../collections/collections";
import {consoleToggleLabel, toggleConsole} from "../console/console";
import {IconName} from "../design-system";
import type {Method} from "../lib/method";
import {openEnvironments, openSettings, SettingId, openImport} from "../dialogs/dialogs";
import {activeEnvironment, environments} from "../environments/environments";
import {formatLimit} from "../lib/format";
import {search, searchGroups} from "../lib/search";
import {MenuIcon} from "./menus";
import {Key} from "./shortcuts";
import {readPlace} from "../lib/savedPath";
import {openRunner, runners, runnerTitle} from "../runner/runner";
import {changeSettings, settings, Theme} from "../settings/settings";
import {loadTool} from "../settings/extensions";
import {switchCollection} from "../collections/collectionFiles";
import {copyCurl} from "../request/curl";
import {save} from "../request/saving";
import {active, nameOf, openNew, openSaved, placeOf, show, showRunner, state} from "../request/store";

export type CommandGroup = 'Requests' | 'Tabs' | 'Switch' | 'Actions' | 'Settings' | 'Groups';

// "/requests users" looks only among the requests
const PREFIX = '/';

// Saved requests and open tabs can be many, and would bury the commands
const MOST_REQUESTS = 5;
const MOST_TABS = 5;

export type Command = {
    /** Tells one from another; two requests can share a name. */
    id: string;
    group: CommandGroup;
    label: string;
    /** Shown at the end: a folder or a shortcut. */
    hint?: string;
    /** What starts the row: a request's method, or else an icon. */
    method?: Method;
    icon?: IconName;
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

/** The open tabs: requests, then runners. */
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
        icon: MenuIcon.run,
        label: runnerTitle(runner),
        run: () => showRunner(runner.id),
    })),
];

/** The id of the tab on screen, as `tabs` gives it. */
const shownTab = () => (state.runner === undefined ? `tab:${state.activeId}` : `runner:${state.runner}`);

const switches = (): Command[] => {
    const used = activeEnvironment();
    return [
        ...collectionNames().filter((name) => name !== currentCollection()).map((name): Command => ({
            id: `collection:${name}`,
            group: 'Switch',
            icon: IconName.Library,
            label: `Switch to collection ${name}`,
            run: () => switchCollection(name),
        })),
        ...environments().filter((e) => e.id !== used?.id).map((e): Command => ({
            id: `environment:${e.id}`,
            group: 'Switch',
            icon: IconName.Layers,
            label: `Use environment ${e.name}`,
            run: () => changeSettings({environment: e.id}),
        })),
        ...(used ? [{id: 'environment:', group: 'Switch' as const, icon: IconName.Ban, label: 'Use no environment', run: () => changeSettings({environment: ''})}] : []),
    ];
};

const actions = (): Command[] => {
    const all: (Command | false)[] = [
        {id: 'new', group: 'Actions', icon: MenuIcon.newTab, label: 'New tab', hint: Key.NewTab, run: openNew},
        {id: 'save', group: 'Actions', icon: MenuIcon.save, label: 'Save request', hint: Key.Save, run: () => void save()},
        // only what would work
        !!active().url.trim() && {id: 'curl', group: 'Actions', icon: MenuIcon.curl, label: 'Copy as cURL', run: () => void copyCurl(active())},
        !!currentCollection() && {id: 'run', group: 'Actions', icon: MenuIcon.run, label: 'Run collection', also: 'test runner', run: () => openRunner(currentCollection())},
        ...foldersOf(currentCollection()).map((folder): Command => ({
            id: `run:${folder}`, group: 'Actions', icon: MenuIcon.run, label: `Run folder ${folder}`, also: 'test runner', run: () => openRunner(currentCollection(), folder),
        })),
        {id: 'import', group: 'Actions', icon: MenuIcon.import, label: 'Import collection', run: openImport},
        {id: 'environments', group: 'Actions', icon: IconName.Layers, label: 'Environments', also: 'variables', run: openEnvironments},
        {id: 'console', group: 'Actions', icon: IconName.Terminal, label: consoleToggleLabel(), hint: Key.Console, also: 'log network', run: toggleConsole},
        {id: 'settings', group: 'Actions', icon: IconName.Settings, label: 'Settings', hint: Key.Settings, also: 'preferences theme', run: () => openSettings()},
    ];
    return all.filter((c) => c !== false);
};

// The settings changed often enough to be worth a command; the rest are in Settings.
const preferences = (): Command[] => {
    const now = settings();
    const state = (on: boolean) => (on ? 'On' : 'Off');
    const toggle = (id: 'followRedirects' | 'verifyTls' | 'cookies', icon: IconName, what: string, also: string): Command => ({
        id: `setting:${id}`,
        group: 'Settings',
        icon,
        label: `Turn ${now[id] ? 'off' : 'on'} ${what}`,
        hint: `Now ${state(now[id]).toLowerCase()}`,
        also,
        run: () => changeSettings({[id]: !now[id]}),
    });
    const themes = [[Theme.ThemeDark, 'dark', IconName.Moon], [Theme.ThemeLight, 'light', IconName.Sun], [Theme.ThemeSystem, 'system', IconName.Sliders]] as const;
    return [
        {
            id: 'setting:theme',
            group: 'Settings',
            icon: IconName.Settings,
            label: 'Change theme',
            also: 'appearance colours palette',
            run: () => openSettings(SettingId.Theme),
        },
        ...themes.filter(([theme]) => theme !== now.theme).map(([theme, name, icon]): Command => ({
            id: `theme:${name}`,
            group: 'Settings',
            icon,
            label: `Use ${name} theme`,
            also: 'appearance',
            run: () => changeSettings({theme}),
        })),
        toggle('followRedirects', IconName.Move, 'redirect following', 'follow redirects'),
        toggle('verifyTls', IconName.ShieldCheck, 'TLS verification', 'certificates ssl'),
        toggle('cookies', IconName.Globe, 'cookies', ''),
        {
            id: 'setting:timeout',
            group: 'Settings',
            icon: IconName.History,
            label: 'Change timeout',
            hint: formatLimit(now.timeout),
            run: () => openSettings(SettingId.Timeout),
        },
        {
            id: 'setting:tool',
            group: 'Settings',
            icon: IconName.Blocks,
            label: 'Install or uninstall the command line tool',
            also: 'extension wayfare-cli terminal ci pipeline update remove',
            // loaded first, so that its button is there to take the focus
            run: () => void loadTool().then(() => openSettings(SettingId.CommandLineTool)),
        },
    ];
};

const groups = {Requests: requests, Tabs: tabs, Switch: switches, Actions: actions, Settings: preferences};
type Searched = keyof typeof groups;

const groupIcons: Record<Searched, IconName> = {
    Requests: IconName.Library,
    Tabs: IconName.PanelTop,
    Switch: IconName.Layers,
    Actions: IconName.Terminal,
    Settings: IconName.Settings,
};

/** What looks only in one group, and is what its name completes to. */
const inGroup = (name: Searched, text = '') => `${PREFIX}${name.toLowerCase()} ${text}`;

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

/** The first few of the requests found, then a row that lists them all, if there are more. */
function firstRequests(found: Command[], query: string): Command[] {
    if (found.length <= MOST_REQUESTS) return found;
    return [
        ...found.slice(0, MOST_REQUESTS),
        {id: 'requests:all', group: 'Requests', icon: IconName.Search, label: `Show all ${found.length} requests`, complete: inGroup('Requests', query.trim())},
    ];
}

/**
 * With nothing typed, the other open tabs and then the commands. Switching comes
 * after the actions, so that Enter pressed at once never changes the environment.
 * What is typed looks in the saved requests and the commands, the closest match
 * first. After "/group " only that group is looked in, and all that match are
 * listed; while the group is being typed, the groups are offered.
 */
export function findCommands(query: string): Command[] {
    const parsed = parse(query);
    if (parsed && !parsed.chosen) {
        return parsed.names.map((name) => ({
            id: `group:${name}`,
            group: 'Groups',
            label: `${PREFIX}${name.toLowerCase()}`,
            icon: groupIcons[name],
            complete: inGroup(name),
        }));
    }
    if (parsed?.chosen) return search(groups[parsed.chosen](), parsed.text);
    if (!query.trim()) {
        const others = tabs().filter((tab) => tab.id !== shownTab());
        return [...others.slice(0, MOST_TABS), ...actions(), ...switches(), ...preferences()];
    }
    return searchGroups([requests(), switches(), actions(), preferences()], query)
        .flatMap((found) => (found[0].group === 'Requests' ? firstRequests(found, query) : found));
}
