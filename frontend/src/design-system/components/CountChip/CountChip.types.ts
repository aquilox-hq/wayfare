import type {ResultVariant} from "../../tokens/status";

export type CountChipProps = {
    /** What it counts, such as "4" headers or "3/4" tests. */
    count: string;
    /** Tints it, which it otherwise is not, and says what it stands for (read out, and shown as a tooltip). */
    status?: {variant: ResultVariant; label: string};
};
