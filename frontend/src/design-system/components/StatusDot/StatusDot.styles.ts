import type {StatusVariant} from "../../tokens/status";

// text-* too, as the glow is drawn in the current colour
export const variants: Record<StatusVariant | 'accent', string> = {
    success: 'bg-success text-success',
    warning: 'bg-warning text-warning',
    danger: 'bg-danger text-danger',
    info: 'bg-info text-info',
    muted: 'bg-muted text-muted',
    // something going on, such as a run: the colour of what is in hand, not a result
    accent: 'bg-accent text-accent',
};

export const sizes = {sm: 'size-1.5', md: 'size-2'};
