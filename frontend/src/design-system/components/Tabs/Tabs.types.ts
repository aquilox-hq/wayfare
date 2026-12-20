import type {IconName} from "../../icons/Icon";
import type {ResultVariant} from "../../tokens/status";

export type Tab<T extends string> = {
    id: T;
    label: string;
    count?: string;
    /** The icon drawn before the label. */
    icon?: IconName;
    /** Draws a tick at the end of the tab, and says what it stands for. */
    tick?: string;
    /** Tints the count's chip, which is otherwise neutral, green, amber or red (`lib/tests.ts`), and says what it stands for (read out, and shown as a tooltip). */
    status?: {variant: ResultVariant; label: string};
    /** Draws a green dot after the label, for a section that holds something, and says what it stands for. */
    dot?: string;
    /** In a column, starts a group pinned to the foot of it, below a divider. */
    end?: boolean;
};

export type TabsProps<T extends string> = {
    name: string;
    label: string;
    tabs: Tab<T>[];
    value: T;
    onChange: (id: T) => void;
    /** A column down the side, moved through with the up and down arrows. */
    vertical?: boolean;
    /** Boxes that share the width of a bar, as tall as the request tabs. */
    boxed?: boolean;
    /** Folder tabs on the top edge of the editor right below them, which the selected one joins. */
    attached?: boolean;
};
