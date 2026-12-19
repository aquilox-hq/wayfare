import type {JSX} from "@solidjs/web";
import type {Method} from "../../../lib/method";

/** What the line along the top of a shown tab is coloured by: its request's method, or a runner. */
export type StripMark = Method | 'runner';

export type StripButtonProps = JSX.ButtonHTMLAttributes<HTMLButtonElement> & {edge: 'left' | 'right'; ready?: boolean};
