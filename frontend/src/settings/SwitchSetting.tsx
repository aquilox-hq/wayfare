import {ActionRow, Switch} from "../design-system";

/** A setting that is on or off: its name, what it does in a sentence or two, and its switch. */
export function SwitchSetting(props: {label: string; hint: string; on: boolean; onChange: (on: boolean) => void}) {
    return (
        <ActionRow as="label" title={props.label} about={props.hint}>
            <Switch class="flex-none" checked={props.on} onChange={(e) => props.onChange(e.currentTarget.checked)}/>
        </ActionRow>
    );
}
