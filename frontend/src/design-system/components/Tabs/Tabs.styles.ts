import type {ResultVariant} from "../../tokens/status";

// the tint of the count's chip
export const statusLooks: Record<ResultVariant, string> = {
    success: 'bg-success-wash text-success',
    warning: 'bg-warning-wash text-warning',
    danger: 'bg-danger-wash text-danger',
};
