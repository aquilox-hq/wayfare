import {type StatusVariant, statusText} from "../../tokens/status";

// the text colour, except that `info` is also drawn as a pill
export const variants: Record<StatusVariant, string> = {
    ...statusText,
    info: 'rounded-full bg-selected px-2 py-0.5 text-info',
};
