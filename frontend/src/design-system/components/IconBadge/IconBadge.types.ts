import type {JSX} from "@solidjs/web";
import type {sizes} from "./IconBadge.styles";

/** The colour of the badge: its icon in the tone, on that tone's wash. */
export type IconBadgeTone = 'neutral' | 'success' | 'warning' | 'danger';

export type IconBadgeProps = {
    tone: IconBadgeTone;
    size: keyof typeof sizes;
    round?: boolean;
    /** The address of the thing's own icon, shown in place of the child once it is given. */
    picture?: string;
    children: JSX.Element;
};
