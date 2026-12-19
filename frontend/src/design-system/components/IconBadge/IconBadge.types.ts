import type {JSX} from "@solidjs/web";
import type {sizes} from "./IconBadge.styles";

/** The colour of the badge: its icon in the tone, on that tone's wash. */
export type IconBadgeTone = 'muted' | 'neutral' | 'success' | 'warning' | 'danger';

export type IconBadgeProps = {tone: IconBadgeTone; size?: keyof typeof sizes; round?: boolean; children: JSX.Element};
