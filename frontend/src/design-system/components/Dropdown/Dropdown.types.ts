import type {IconName} from "../../icons/Icon";
import type {sizes} from "./Dropdown.styles";

/** An icon, where one is given, is drawn before the value, in the list and on the button once picked. */
export type Option<T extends string> = {value: T; class?: string; icon?: IconName};

export type DropdownProps<T extends string> = {
    label: string;
    value: T;
    options: Option<T>[];
    onChange: (value: T) => void;
    size?: keyof typeof sizes;
    /** The left part of a field that draws the border: full height, divider on the right. */
    joined?: boolean;
    /** No border or fill until the pointer is on it, for a choice that doubles as a heading. */
    ghost?: boolean;
    /** The value in `text-muted`, for a picker that sits quietly in a bar. */
    soft?: boolean;
    /** The icon before the value, naming what is picked; the label becomes its tooltip. */
    icon?: IconName;
    class?: string;
    buttonClass?: string;
};
