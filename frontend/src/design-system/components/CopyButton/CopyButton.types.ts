import type {ButtonProps} from "../Button/Button.types";

export type CopyButtonProps = {
    /** What it copies, for a screen reader and, with `iconOnly`, its tooltip: "Copy key 1". */
    label: string;
    /** What it says; "Copy" unless given. */
    text?: string;
    /** Its icon alone, in a row with several actions. */
    iconOnly?: boolean;
    variant?: ButtonProps['variant'];
    /** Copies, and says whether it did. */
    onCopy: () => Promise<boolean>;
};
