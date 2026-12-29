import {Method} from "../../../lib/method";

/**
 * The widths that line methods up in a column, "DELETE" the longest that fits:
 * `sm` in a list row (sidebar, history, command palette), `md` in a runner table.
 */
const widths = {
    sm: 'w-10 flex-none',
    md: 'w-13 flex-none',
};
// The same for a longer method, such as OPTIONS: it widens its own row's, so it never runs into the name.
const longWidths: typeof widths = {
    sm: 'min-w-10 flex-none',
    md: 'min-w-13 flex-none',
};

export type MethodWidth = keyof typeof widths;

/** The class of a method's column. DELETE keeps the fixed one, which it overruns by a pixel, so that its name lines up. */
export const widthOfMethod = (method: string, width: MethodWidth) =>
    (method.length > Method.Delete.length ? longWidths : widths)[width];

// Full class names, so Tailwind can find them. The colours are fixed.
export const methodColor: Record<Method, string> = {
    [Method.Get]: 'text-method-get',
    [Method.Post]: 'text-method-post',
    [Method.Put]: 'text-method-put',
    [Method.Patch]: 'text-method-patch',
    [Method.Delete]: 'text-method-delete',
    [Method.Options]: 'text-method-options',
    // only the six above have colours of their own
    [Method.Head]: 'text-muted',
    [Method.Query]: 'text-muted',
};

/** A method's colour. A file may hold any method, so one without a colour is muted. */
export const colorOfMethod = (method: string) => (methodColor as Record<string, string | undefined>)[method] ?? 'text-muted';
