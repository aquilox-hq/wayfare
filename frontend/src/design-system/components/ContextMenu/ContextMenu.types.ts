import type {IconName} from "../../icons/Icon";

export const SEPARATOR = 'separator';

export type MenuItem =
    /** `danger` marks an action that destroys something. */
    | {label: string; /** drawn before the label */ icon?: IconName; shortcut?: string; disabled?: boolean; danger?: boolean; run: () => void}
    /** Names the group of items under it; it cannot be picked. */
    | {heading: string}
    | typeof SEPARATOR;
