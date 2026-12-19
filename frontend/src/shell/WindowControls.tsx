import {Window} from "@wailsio/runtime";
import {Icon, IconName} from "../design-system";
import {createSignal, onSettled} from "solid-js";

const button = 'focus-ring flex h-full w-[46px] items-center justify-center text-muted';

/** Minimise, maximise and close, as the window has no frame to hold them. */
export function WindowControls() {
    const [maximised, setMaximised] = createSignal(false);

    onSettled(() => {
        // however the window changes size, by these or by the system, it is asked again
        const ask = () => void Window.IsMaximised().then(setMaximised);
        ask();
        window.addEventListener('resize', ask);
        return () => window.removeEventListener('resize', ask);
    });

    return (
        <div class="flex h-full flex-none [--wails-draggable:no-drag]">
            <button type="button" class={[button, 'hover:bg-selected hover:text-foreground']} aria-label="Minimise" title="Minimise" onClick={() => void Window.Minimise()}>
                <Icon name={IconName.Minus}/>
            </button>
            <button
                type="button"
                class={[button, 'hover:bg-selected hover:text-foreground']}
                aria-label={maximised() ? 'Restore' : 'Maximise'}
                title={maximised() ? 'Restore' : 'Maximise'}
                onClick={() => void Window.ToggleMaximise()}
            >
                <Icon name={maximised() ? IconName.Copy : IconName.Square}/>
            </button>
            <button type="button" class={[button, 'hover:bg-danger hover:text-ground']} aria-label="Close" title="Close" onClick={() => void Window.Close()}>
                <Icon name={IconName.Close}/>
            </button>
        </div>
    );
}
