import {Browser} from "@wailsio/runtime";
import {createSignal, Show} from "solid-js";
import {ThemeService, type Checked} from "../../bindings/wayfare/internal/services/themes";
import {Button, DropZone, ErrorText, Text} from "../design-system";
import {failedWith} from "../lib/errors";
import {THEME_GUIDE} from "../lib/links";
import {installThemeFile, setThemeError, themeBusy, themeError} from "./themeActions";

// as Go refuses it too, but before all of the file is read
const MAX_THEME = 256 * 1024;

const openGuide = () => void Browser.OpenURL(THEME_GUIDE).catch((error: unknown) => setThemeError(failedWith('Could not open the guide.', error)));

/** Install a theme from a file: drop it or choose one, and say so before it replaces another. */
export function ThemeFilePage(props: {onInstalled: (id: string) => void}) {
    const [found, setFound] = createSignal<{text: string; checked: Checked} | undefined>(undefined);

    const install = async (text: string, id: string) => {
        if (await installThemeFile(text)) props.onInstalled(id);
    };
    const take = async (read: () => Promise<string>) => {
        setThemeError('');
        setFound(undefined);
        try {
            const text = await read();
            if (!text) return; // none was chosen
            const checked = await ThemeService.Check(text);
            if (checked.taken) setFound({text, checked});
            else await install(text, checked.theme.id);
        } catch (error) {
            setThemeError(failedWith('Could not install the theme.', error));
        }
    };
    const dropped = async (file: File) => {
        if (file.size > MAX_THEME) throw new Error('the file is larger than 256 KB');
        return file.text();
    };

    return (
        <div class="flex w-full flex-col gap-3">
            <div class="flex items-center justify-between gap-4">
                <Text as="h3" variant="subtitle">Install a theme from a file</Text>
                <Button variant="link" external onClick={openGuide}>Theme guide</Button>
            </div>
            <Text as="p" variant="small" tone="muted">A theme changes only the colours of Wayfare. It cannot run anything.</Text>
            <DropZone
                disabled={themeBusy()}
                onFile={(file) => void take(() => dropped(file))}
                onMany={() => setThemeError('Drop one file at a time.')}
            >
                <Text as="p" tone="muted">Drop a theme.json here, or</Text>
                <Button variant={found() ? 'outline' : 'primary'} disabled={themeBusy()} onClick={() => void take(() => ThemeService.Choose())}>Choose file…</Button>
            </DropZone>
            <Show when={found()}>
                {(ask) => (
                    <div class="flex items-center gap-2">
                        <p class="min-w-0 flex-1 break-words" role="status">
                            {ask().checked.replaces
                                ? `Replace ${ask().checked.theme.name} ${ask().checked.replaces} with ${ask().checked.theme.meta.version}?`
                                : `Replace the theme in the folder “${ask().checked.theme.id}” with ${ask().checked.theme.name}?`}
                        </p>
                        <Button size="sm" onClick={() => setFound(undefined)}>Cancel</Button>
                        <Button size="sm" variant="primary" disabled={themeBusy()} onClick={() => void install(ask().text, ask().checked.theme.id)}>Replace</Button>
                    </div>
                )}
            </Show>
            <Show when={themeError()}><ErrorText>{themeError()}</ErrorText></Show>
        </div>
    );
}
