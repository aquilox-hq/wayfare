/** The states a result or an indicator can be in. Every Status* component and Pill-like chip takes one of these. */
export type StatusVariant = 'success' | 'warning' | 'danger' | 'info' | 'muted';

/** The variants that have a shape of their own (check, triangle, cross), for a pass, a warning or a fail. */
export type ResultVariant = 'success' | 'warning' | 'danger';

/** The text colour of each variant: the one place that says which colour a variant is. */
export const statusText: Record<StatusVariant, string> = {
    success: 'text-success',
    warning: 'text-warning',
    danger: 'text-danger',
    info: 'text-info',
    muted: 'text-muted',
};
