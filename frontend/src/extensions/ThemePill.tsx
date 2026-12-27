import {Match, Switch as Choose} from "solid-js";
import {Pill} from "../design-system";
import {type ExtensionRow, updateOf} from "../lib/extensions";
import {themeInUse} from "./themeActions";

/** How a theme is, in a word or two: in the list, and on its page. One that can be installed has none. */
export function ThemePill(props: {row: ExtensionRow}) {
    const needs = () => props.row.entry?.needs;
    return (
        <Choose>
            <Match when={props.row.installed?.problem}><Pill variant="warning">Cannot be used</Pill></Match>
            <Match when={updateOf(props.row) && !needs()}><Pill variant="accent">Update available</Pill></Match>
            <Match when={props.row.installed && themeInUse(props.row.installed.theme)}><Pill variant="success">In use</Pill></Match>
            <Match when={props.row.installed}><Pill>Installed</Pill></Match>
            <Match when={needs()}><Pill>Needs Wayfare {needs()}</Pill></Match>
        </Choose>
    );
}
