import type {JSX} from "@solidjs/web";
import type {IconName} from "../../icons/Icon";

export type SpotlightProps = {
    icon: IconName;
    title: JSX.Element;
    /** What stands under the title: a line about it, or how far it is. */
    about?: JSX.Element;
    /** The head of a dialog: from edge to edge, with a line under it alone. */
    band?: boolean;
    /** What can be done with it, at the right. */
    children?: JSX.Element;
};
