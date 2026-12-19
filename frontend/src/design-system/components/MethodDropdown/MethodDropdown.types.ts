import type {Method} from "../../../lib/method";

export type MethodDropdownProps = {value: Method; onChange: (method: Method) => void; joined?: boolean; class?: string};
