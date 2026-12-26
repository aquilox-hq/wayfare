// The list of extensions: what is installed, and what the catalogue has besides.
import {Type} from "../../bindings/wayfare/internal/core/catalogue";
import type {Listed} from "../../bindings/wayfare/internal/services/extensions";
import type {Installed} from "../../bindings/wayfare/internal/store/themes";

export {Type as ExtensionType};

/** The command line tool's ID in the catalogue. */
export const TOOL_ID = 'wayfare-cli';

/** One extension in the list. */
export type ExtensionRow = {
    id: string;
    type: Type;
    name: string;
    /** One line under the name. */
    about: string;
    /** The address of its icon, or empty. */
    icon: string;
    tags: string[];
    /** Its entry in the catalogue, when it has one and that could be read. */
    entry?: Listed;
    /** The theme on this computer. */
    installed?: Installed;
};

/** Is version `a` newer than `b`? Each is three numbers, as Go has checked. */
export function isNewer(a: string, b: string): boolean {
    const [first, second] = [a, b].map((version) => version.split('.').map(Number));
    const at = first.findIndex((n, i) => n !== second[i]);
    return at >= 0 && first[at] > second[at];
}

/** The version that an installed theme can be updated to, or empty. */
export function updateOf(row: ExtensionRow): string {
    const latest = row.entry?.version ?? '';
    const own = row.installed?.theme.meta.version ?? '';
    return latest && own && isNewer(latest, own) ? latest : '';
}

const themeLine = (mode: string | undefined, publisher: string) => `${mode === 'light' ? 'Light' : 'Dark'} theme · ${publisher}`;

function installedRow(installed: Installed, entries: Listed[]): ExtensionRow {
    const {id, theme, icon, problem} = installed;
    return {
        id,
        type: Type.TypeTheme,
        name: problem ? id : theme.name,
        about: problem ? 'Theme' : themeLine(theme.mode, theme.meta.publisher),
        icon,
        tags: theme.tags ?? [],
        entry: entries.find((entry) => entry.type === Type.TypeTheme && entry.id === id),
        installed,
    };
}

const entryRow = (entry: Listed): ExtensionRow => ({
    id: entry.id,
    type: entry.type,
    name: entry.name,
    about: entry.type === Type.TypeTheme ? themeLine(entry.mode, entry.publisher) : entry.description,
    icon: entry.iconAddress,
    tags: entry.tags ?? [],
    entry,
});

// known without the catalogue, as the app has all it needs to install it
const toolRow: ExtensionRow = {
    id: TOOL_ID, type: Type.TypeTool, name: 'Command line tool', about: 'Runs a saved collection in a terminal or a CI pipeline.', icon: '', tags: ['terminal', 'ci'],
};

/** Every extension, in two parts: those on this computer, and the others. */
export function extensionRows(entries: Listed[], themes: Installed[], toolInstalled: boolean): {installed: ExtensionRow[]; available: ExtensionRow[]} {
    const toolEntry = entries.find((entry) => entry.id === TOOL_ID && entry.type === Type.TypeTool);
    const tool = toolEntry ? entryRow(toolEntry) : toolRow;
    const others = entries.filter((entry) => entry.type === Type.TypeTheme && !themes.some((theme) => theme.id === entry.id)).map(entryRow);
    const own = themes.map((theme) => installedRow(theme, entries));
    return toolInstalled ? {installed: [tool, ...own], available: others} : {installed: own, available: [tool, ...others]};
}

/** Does a row hold every word of a search, in its name, line, tags or kind? */
export function matchesSearch(row: ExtensionRow, search: string): boolean {
    const text = [row.name, row.about, row.type, row.id, ...row.tags].join(' ').toLowerCase();
    return search.toLowerCase().split(/\s+/).every((word) => text.includes(word));
}
