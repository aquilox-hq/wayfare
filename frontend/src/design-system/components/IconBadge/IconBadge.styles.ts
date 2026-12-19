import type {IconBadgeTone} from "./IconBadge.types";

// Full class names, so Tailwind can find them.
export const tones: Record<IconBadgeTone, string> = {
    muted: 'bg-muted-wash text-muted',
    neutral: 'bg-selected text-muted',
    success: 'bg-success-wash text-success',
    warning: 'bg-warning-wash text-warning',
    danger: 'bg-danger-wash text-danger',
};
export const sizes = {sm: 'size-7', md: 'size-9', lg: 'size-10'};
