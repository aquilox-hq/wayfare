import type {JSX} from "@solidjs/web";

export type DropZoneProps = {
    /** The one file that was dropped. */
    onFile: (file: File) => void;
    /** More than one was dropped, so none was taken. */
    onMany: () => void;
    disabled?: boolean;
    children: JSX.Element;
};
