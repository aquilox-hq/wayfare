import type {ResultVariant} from "../../tokens/status";

// a small pill in mono, inline so it sits on the line of the label it follows
export const chip = 'flex-none rounded-full px-1 type-code-sm';
// a count that reports no result; it has to show on a selected tab's ground too
export const plainLook = 'bg-border-strong/60';

// Full class names, so Tailwind can find them: the tint of a count that reports a result.
export const statusLooks: Record<ResultVariant, string> = {
    success: 'bg-success-wash text-success',
    warning: 'bg-warning-wash text-warning',
    danger: 'bg-danger-wash text-danger',
};
