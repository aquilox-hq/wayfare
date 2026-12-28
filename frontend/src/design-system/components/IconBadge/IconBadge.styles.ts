import type {IconBadgeTone} from "./IconBadge.types";

// Full class names, so Tailwind can find them.
export const tones: Record<IconBadgeTone, string> = {
    neutral: 'bg-selected text-muted',
    accent: 'bg-accent text-accent-ink',
    success: 'bg-success-wash text-success',
    warning: 'bg-warning-wash text-warning',
    danger: 'bg-danger-wash text-danger',
};
export const sizes = {md: 'size-9', lg: 'size-10'};
