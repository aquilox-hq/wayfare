import type {Method} from "../../../lib/method";
import type {widths} from "./MethodTag.styles";

export type MethodTagProps = {
    method: Method;
    width?: keyof typeof widths;
    /** On a 16px line (`code-dense`), not 18px, for a row of a dense log such as the console's. */
    dense?: boolean;
    class?: string;
};
