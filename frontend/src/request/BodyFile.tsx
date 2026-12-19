import {Show} from "solid-js";
import {Button, Card, Icon, IconName, Text} from "../design-system";
import {chooseBodyFile, setFile} from "./editing";
import {fileName} from "../lib/rows";
import {Menu} from "../shell/menus";
import {active} from "./store";

/** A binary body: the file it is sent from, chosen with the system's picker. */
export function BodyFile() {
    return (
        <Card surface="none" class="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 p-6 text-center">
            <Show
                when={active().file}
                fallback={
                    <>
                        <Icon name={IconName.FileUp} size="lg" tone="muted"/>
                        <Text as="p" tone="muted">Choose a file to send as the body.</Text>
                        <Button size="xs" regular onClick={chooseBodyFile}>Choose file…</Button>
                    </>
                }
            >
                {(file) => (
                    <>
                        <Icon name={IconName.File} size="lg" tone="muted"/>
                        <div class="flex max-w-full min-w-0 flex-col gap-0.5">
                            <Text as="code" variant="code" tone="default" class="truncate" data-menu={Menu.Text}>{fileName(file())}</Text>
                            <Text as="code" variant="code-sm" tone="faint" class="truncate" title={file()} data-menu={Menu.Text}>{file()}</Text>
                        </div>
                        <div class="flex gap-2">
                            <Button size="xs" regular onClick={chooseBodyFile}>Replace…</Button>
                            <Button size="xs" variant="ghost" onClick={() => setFile('')}>Remove</Button>
                        </div>
                    </>
                )}
            </Show>
        </Card>
    );
}
