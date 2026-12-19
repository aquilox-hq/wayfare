import {Show} from "solid-js";
import {Button, Icon, IconName} from "../design-system";
import {chooseBodyFile, setFile} from "./editing";
import {fileName} from "../lib/rows";
import {Menu} from "../shell/menus";
import {active} from "./store";

/** A binary body: the file it is sent from, chosen with the system's picker. */
export function BodyFile() {
    return (
        <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 rounded-md border border-border p-6 text-center">
            <Show
                when={active().file}
                fallback={
                    <>
                        <Icon name={IconName.FileUp} size="lg" class="text-muted"/>
                        <p class="text-muted">Choose a file to send as the body.</p>
                        <Button size="xs" regular onClick={chooseBodyFile}>Choose file…</Button>
                    </>
                }
            >
                {(file) => (
                    <>
                        <Icon name={IconName.File} size="lg" class="text-muted"/>
                        <div class="flex max-w-full min-w-0 flex-col gap-0.5">
                            <code class="truncate type-code text-foreground" data-menu={Menu.Text}>{fileName(file())}</code>
                            <code class="truncate type-code-sm text-faint" title={file()} data-menu={Menu.Text}>{file()}</code>
                        </div>
                        <div class="flex gap-2">
                            <Button size="xs" regular onClick={chooseBodyFile}>Replace…</Button>
                            <Button size="xs" variant="ghost" onClick={() => setFile('')}>Remove</Button>
                        </div>
                    </>
                )}
            </Show>
        </div>
    );
}
