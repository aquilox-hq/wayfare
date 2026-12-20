import type {ResultVariant} from "../../tokens/status";

// the count's chip, in small mono
export const chip = 'ml-0.5 rounded-full px-1 type-code-sm';
// a count that reports no result; it has to show on a selected tab's ground too
export const plainLook = 'bg-border-strong/60';

// the tint of the chip of a count that reports a result
export const statusLooks: Record<ResultVariant, string> = {
    success: 'bg-success-wash text-success',
    warning: 'bg-warning-wash text-warning',
    danger: 'bg-danger-wash text-danger',
};
