import {Dropdown} from "../Dropdown";
import {METHODS} from "../../../lib/method";
import {methodColor} from "../MethodTag";
import type {MethodDropdownProps} from "./MethodDropdown.types";

const options = METHODS.map((value) => ({value, class: `type-code font-semibold ${methodColor[value]}`}));

/** The button and each option take the colour of their method. */
export function MethodDropdown(props: MethodDropdownProps) {
    return (
        <Dropdown
            label="Method"
            class={props.class}
            joined={props.joined}
            buttonClass={props.joined ? undefined : 'bg-raised'}
            value={props.value}
            options={options}
            onChange={props.onChange}
        />
    );
}
