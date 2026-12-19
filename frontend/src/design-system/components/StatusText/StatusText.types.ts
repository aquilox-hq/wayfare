import type {JSX} from "@solidjs/web";
import type {ResultVariant} from "../../tokens/status";

export type StatusTextProps = {variant: ResultVariant; small?: boolean; class?: string; children: JSX.Element};
