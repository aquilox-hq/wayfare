import type {JSX} from "@solidjs/web";
import type {IconName} from "../../icons/Icon";

export type ModalProps = {
    open: boolean;
    title: string;
    onClose: () => void;
    /**
     * `lg` is wider, for content with its own sidebar. `full` fills the window but
     * for a margin. Both lay their content out edge to edge.
     */
    size?: 'md' | 'lg' | 'xl' | 'full';
    /** The content has a sidebar on `surface`: the header takes the same ground, so the two frame the work area. */
    sidebar?: boolean;
    /** The icon before the title, for a dialog that is a place of its own (Settings, Environments). */
    icon?: IconName;
    children: JSX.Element;
};
export type ModalActionsProps = {children: JSX.Element};
