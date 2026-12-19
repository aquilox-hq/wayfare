import type {JSX} from "@solidjs/web";
import type {IconName} from "../../icons/Icon";

export type RowActionProps = JSX.ButtonHTMLAttributes<HTMLButtonElement> & {
    icon: IconName;
    /** What it does, said by a screen reader: "Remove header". The tooltip too, unless `title` is given. */
    label: string;
    /**
     * hover: hidden until its row (the nearest `group`) is under the pointer or
     * has the focus, or the button itself has it. always: always there, as on
     * the selected tab.
     */
    reveal?: 'hover' | 'always';
    /** A toggle that is on, such as sending a file: drawn in `accent`. */
    pressed?: boolean;
};
