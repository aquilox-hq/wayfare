import {createSignal} from "solid-js";
import {idle, over, zone} from "./DropZone.styles";
import type {DropZoneProps} from "./DropZone.types";

/**
 * Where a file can be dropped, read in the webview. It is a help for the pointer
 * only, so give it a button that does the same.
 */
export function DropZone(props: DropZoneProps) {
    const [hovered, setHovered] = createSignal(false);

    // Wails's runtime refuses every file drag that reaches the document, as the
    // window does not take file drops itself, so none may get past here.
    const take = (e: DragEvent) => {
        if (!e.dataTransfer?.types.includes('Files')) return false;
        e.preventDefault(); // or the webview would open the file
        e.stopPropagation();
        e.dataTransfer.dropEffect = props.disabled ? 'none' : 'copy';
        return !props.disabled;
    };

    return (
        // biome-ignore lint/a11y/noStaticElementInteractions: dropping is a pointer's help only; the zone holds a button that does the same
        <div
            class={[zone, hovered() ? over : idle]}
            onDragEnter={(e) => { if (take(e)) setHovered(true); }}
            onDragOver={(e) => { if (take(e)) setHovered(true); }}
            // leaving for something inside the zone is not leaving it
            onDragLeave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setHovered(false); }}
            onDrop={(e) => {
                setHovered(false);
                if (!take(e)) return;
                const [file, ...others] = e.dataTransfer!.files;
                if (others.length) props.onMany();
                else if (file) props.onFile(file);
            }}
        >
            {props.children}
        </div>
    );
}
