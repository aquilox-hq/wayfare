import type {Method} from "../../../lib/method";
import type {widths} from "./MethodTag.styles";

export type MethodTagProps = {method: Method; width?: keyof typeof widths; class?: string};
