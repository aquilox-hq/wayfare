import type {IconName} from "../../icons/Icon";
import type {sizes} from "./Dropdown.styles";

/** An icon, where one is given, is drawn before the value, in the list and on the button once picked. */
export type Option<T extends string> = {
    value: T;
    class?: string;
    icon?: IconName;
    /** An icon in `danger` after the value, for a choice to be careful with; the label says it in words to a screen reader. */
    alert?: {icon: IconName; label: string};
    /** The choice of nothing, such as "No environment": in `text-muted`, and ruled off from the real ones, which it comes after. */
    none?: boolean;
};

/** What the menu offers besides its options, such as managing the list they come from. */
export type DropdownAction = {label: string; icon: IconName; run: () => void};

export type DropdownProps<T extends string> = {
    label: string;
    value: T;
    options: Option<T>[];
    onChange: (value: T) => void;
    /** A button at the foot of the menu, ruled off from the options. */
    action?: DropdownAction;
    /** It shows the choice, which cannot be changed for now. */
    disabled?: boolean;
    size?: keyof typeof sizes;
    /** The left part of a field that draws the border: full height, divider on the right. */
    joined?: boolean;
    /** No border or fill until the pointer is on it, for a choice that doubles as a heading. */
    ghost?: boolean;
    /** The icon before the value, naming what is picked; the label becomes its tooltip. */
    icon?: IconName;
    class?: string;
    buttonClass?: string;
};
