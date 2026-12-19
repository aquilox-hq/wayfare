import type {StatusVariant} from "../../tokens/status";
import type {sizes} from "./StatusDot.styles";

export type StatusDotProps = {variant: StatusVariant | 'accent'; size?: keyof typeof sizes; label?: string; dim?: boolean; glow?: boolean};
