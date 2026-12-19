import {Method} from "../../../lib/method";

/**
 * The widths that line methods up in a column, "DELETE" the longest: `sm` in a
 * list row (sidebar, history, command palette), `md` in a runner table.
 */
export const widths = {
    sm: 'w-10 flex-none',
    md: 'w-13 flex-none',
};

// Full class names, so Tailwind can find them. The colours are fixed.
export const methodColor: Record<Method, string> = {
    [Method.Get]: 'text-method-get',
    [Method.Post]: 'text-method-post',
    [Method.Put]: 'text-method-put',
    [Method.Patch]: 'text-method-patch',
    [Method.Delete]: 'text-method-delete',
    // only the five above have colours of their own
    [Method.Query]: 'text-muted',
};
