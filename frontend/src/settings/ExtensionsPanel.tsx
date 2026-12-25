import {createEffect, createSignal, Show} from "solid-js";
import {Button, ErrorText, Icon, IconBadge, IconName, ListRowButton, Text} from "../design-system";
import {SettingId} from "../dialogs/dialogs";
import {CommandLineToolPage} from "./CommandLineToolPage";
import {loadTool, setToolError, toolError} from "./extensions";
import {ToolPill} from "./ToolPill";

/** Extensions: the list of them, and the page of the one opened. */
export function ExtensionsPanel(props: {shown: boolean; pointed?: SettingId}) {
    let row!: HTMLButtonElement;
    let back!: HTMLButtonElement;
    const pointed = () => props.pointed === SettingId.CommandLineTool;
    // the command line tool is the only one, so its page is open or none is; the one last looked at stays
    const [opened, setOpened] = createSignal<boolean>((last) => pointed() || (last ?? false));

    // looked at each time it is shown, as its file can be deleted outside the app
    // an error has been read by the time it is left; one that comes while it is hidden waits to be
    createEffect(() => props.shown, (shown) => {
        if (shown) void loadTool();
        else setToolError('');
    });

    // what was pressed is gone, so the focus goes to its counterpart on the other page
    const open = () => {
        setOpened(true);
        requestAnimationFrame(() => back.focus());
    };
    const close = () => {
        setOpened(false);
        requestAnimationFrame(() => row.focus());
    };

    return (
        <Show
            when={opened()}
            fallback={
                <div class="flex flex-col gap-3">
                    <Text as="p" variant="small" tone="muted">Parts of Wayfare that you install only if you need them.</Text>
                    {/* out by the row's own padding, so that its tile lines up with the text above */}
                    <ul class="-mx-3">
                        <li>
                            <ListRowButton ref={row} size="item" class="flex items-center gap-3" onClick={open}>
                                <IconBadge tone="neutral" size="md"><Icon name={IconName.Terminal} size="lg"/></IconBadge>
                                <span class="flex min-w-0 flex-1 flex-col">
                                    <Text tone="default">Command line tool</Text>
                                    <Text variant="small" tone="muted">Runs a saved collection in a terminal or a CI pipeline.</Text>
                                </span>
                                <ToolPill/>
                                <Icon name={IconName.CaretRight} size="xs" class="flex-none"/>
                            </ListRowButton>
                        </li>
                    </ul>
                    <Show when={toolError()}>
                        <ErrorText>{toolError()}</ErrorText>
                    </Show>
                </div>
            }
        >
            <div class="flex flex-col items-start gap-3">
                <Button ref={back} size="sm" variant="ghost" class="-ml-2" onClick={close}>
                    <Icon name={IconName.CaretLeft} size="xs"/>
                    Extensions
                </Button>
                <CommandLineToolPage shown={props.shown} pointed={pointed()}/>
            </div>
        </Show>
    );
}
