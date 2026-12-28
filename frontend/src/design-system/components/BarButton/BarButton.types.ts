import type {JSX} from "@solidjs/web";

export type BarButtonProps = JSX.ButtonHTMLAttributes<HTMLButtonElement> & {
    /** A state to put right, such as TLS certificates not verified. */
    warning?: boolean;
    /** News to act on, such as a new version of the app: filled with the accent. */
    accent?: boolean;
};
