import {Switch, Text} from "../design-system";

/** A setting that is on or off: its name, what it does in a sentence or two, and its switch. */
export function SwitchSetting(props: {label: string; hint: string; on: boolean; onChange: (on: boolean) => void}) {
    return (
        <label class="flex items-center justify-between gap-4">
            <span class="flex flex-col">
                {props.label}
                <Text variant="small" tone="muted">{props.hint}</Text>
            </span>
            <Switch class="flex-none" checked={props.on} onChange={(e) => props.onChange(e.currentTarget.checked)}/>
        </label>
    );
}
