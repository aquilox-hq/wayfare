import {Browser} from "@wailsio/runtime";
import {createEffect, createSignal, For, Show} from "solid-js";
import {Mode} from "../../bindings/wayfare/internal/core/themes";
import {ThemeService} from "../../bindings/wayfare/internal/services/themes";
import {Button, ErrorText, Icon, IconBadge, IconName, Loading, Screenshot, Text, ThemePreview} from "../design-system";
import {errorSentence, failedWith} from "../lib/errors";
import {type ExtensionRow, updateOf} from "../lib/extensions";
import {createLoad} from "../load";
import {outdateCatalogue} from "./catalogue";
import {PageSection} from "./PageSection";
import {ThemePill} from "./ThemePill";
import {installTheme, removeTheme, setThemeError, themeBusy, themeError, themeInUse, useTheme} from "./themeActions";
import {PREVIEW, previewTheme} from "./themes";

/** The page of a theme: how it looks, what its file says of it, and what can be done with it. */
export function ThemePage(props: {row: ExtensionRow; shown: boolean; onGone: () => void}) {
    let actions!: HTMLDivElement;
    const [asking, setAsking] = createSignal(false); // whether to uninstall it
    const [tries, setTries] = createSignal(0);

    // Installed or not, the catalogue is asked: only it has the images.
    const opened = createLoad({
        key: () => (props.row.entry ? props.row.id : undefined),
        ask: (id) => ThemeService.Open(id),
        empty: undefined,
        failure: 'Could not load the theme.',
        again: tries,
    });
    // it may have been taken out since the list was read, so the list is read again on the way back
    createEffect(opened.error, (error) => { if (error) outdateCatalogue(); });
    const usable = () => (props.row.installed?.problem ? undefined : props.row.installed?.theme);
    const theme = () => usable() ?? opened.value()?.theme;
    createEffect(theme, (now) => { if (now) previewTheme(now); });

    const update = () => updateOf(props.row);
    const needs = () => props.row.entry?.needs ?? '';
    const description = () => theme()?.meta.description || props.row.entry?.description;

    /** Do something that takes the button pressed away, then focus the one in its place, if the focus was not moved. */
    const keepingFocus = async (work: () => unknown) => {
        const refocus = () => requestAnimationFrame(() => {
            if (props.shown && document.activeElement === document.body) actions.querySelector('button')?.focus();
        });
        const done = work();
        refocus();
        await done;
        refocus();
    };
    const install = () => void keepingFocus(() => installTheme(props.row.id));
    const uninstall = () => void keepingFocus(async () => {
        // One that is not in the catalogue has no row once it is gone, so its props are read
        // before. This page is then gone too, and the list is back.
        const {id, entry} = props.row;
        const {onGone} = props;
        if (!(await removeTheme(id))) return;
        if (entry) setAsking(false);
        else onGone();
    });
    const openHomepage = () => void Browser.OpenURL(theme()!.meta.homepage).catch((error: unknown) => setThemeError(failedWith('Could not open the page.', error)));

    return (
        <div class="flex w-full flex-col gap-4">
            <div class="flex items-center gap-3">
                <IconBadge tone="neutral" size="lg" picture={props.row.icon}><Icon name={IconName.Palette} size="lg"/></IconBadge>
                <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                        <Text as="h3" variant="subtitle" class="truncate">{props.row.name}</Text>
                        <span role="status" class="flex-none"><ThemePill row={props.row}/></span>
                    </div>
                    <Text as="p" variant="small" tone="muted">{props.row.about}</Text>
                </div>
                <div ref={actions} class="flex flex-none items-center gap-2">
                    <Show
                        when={!asking()}
                        fallback={
                            <>
                                <Text variant="small" tone="muted">Delete this theme?</Text>
                                <Button size="sm" onClick={() => void keepingFocus(() => setAsking(false))}>Cancel</Button>
                                <Button size="sm" variant="danger" disabled={themeBusy()} onClick={uninstall}>Uninstall</Button>
                            </>
                        }
                    >
                        <Show when={!props.row.installed && !needs()}>
                            <Button size="sm" variant="primary" disabled={themeBusy()} onClick={install}>{themeBusy() ? 'Installing…' : 'Install'}</Button>
                        </Show>
                        <Show when={update() && !needs()}>
                            <Button size="sm" variant="primary" disabled={themeBusy()} onClick={install}>{themeBusy() ? 'Updating…' : 'Update'}</Button>
                        </Show>
                        <Show when={usable() && !themeInUse(usable()!)}>
                            <Button size="sm" variant={update() && !needs() ? 'outline' : 'primary'} disabled={themeBusy()} onClick={() => void keepingFocus(() => useTheme(usable()!))}>Use theme</Button>
                        </Show>
                        <Show when={props.row.installed}>
                            <Button size="sm" variant="outline" disabled={themeBusy()} onClick={() => void keepingFocus(() => setAsking(true))}>Uninstall</Button>
                        </Show>
                    </Show>
                </div>
            </div>

            <Show when={themeError()}><ErrorText>{themeError()}</ErrorText></Show>
            <Show when={props.row.installed?.problem}>
                {(problem) => <ErrorText>This theme cannot be used. {errorSentence(problem())}</ErrorText>}
            </Show>
            <Show when={needs() && (!props.row.installed || update())}>
                <Text as="p" tone="muted">
                    {update() ? `Version ${update()} needs` : 'It needs'} Wayfare {needs()} or later. Look for a new version of Wayfare in About.
                </Text>
            </Show>
            <Show when={update() && !needs()}>
                <Text as="p" tone="muted">Version {usable()?.meta.version} is installed. Version {update()} is available.</Text>
            </Show>
            {/* an installed theme needs nothing from the catalogue but its images */}
            <Show when={!theme() && !props.row.installed}>
                <Show when={opened.error()} fallback={<Loading>Loading the theme…</Loading>}>
                    <div class="flex items-center gap-3">
                        <ErrorText class="min-w-0 flex-1">{opened.error()}</ErrorText>
                        <Button size="sm" variant="outline" onClick={() => setTries((n) => n + 1)}>Try again</Button>
                    </div>
                </Show>
            </Show>

            <Show when={theme()}>
                {(shown) => (
                    <>
                        <div class="flex items-center gap-4">
                            <ThemePreview palette={PREVIEW}/>
                            <div class="flex min-w-0 flex-1 flex-col gap-2">
                                <Show when={description()}><p class="break-words">{description()}</p></Show>
                                <Text as="p" variant="small" tone="muted">
                                    {shown().mode === Mode.Light ? 'It is offered for the light theme in Appearance.' : 'It is offered for the dark theme in Appearance.'}
                                </Text>
                                <Show when={shown().unused?.length}>
                                    <Text as="p" variant="small" tone="warning" class="break-words">Not used, as Wayfare has no colour of this name: {shown().unused!.join(', ')}.</Text>
                                </Show>
                            </div>
                        </div>
                        <For each={opened.value()?.images ?? []}>
                            {(image) => <Screenshot src={image} alt={`Wayfare in ${props.row.name}`}/>}
                        </For>
                        <PageSection title="Information">
                            <dl class="grid grid-cols-[80px_1fr] gap-y-2">
                                <Detail name="Publisher" value={shown().meta.publisher}/>
                                <Detail name="Version" value={shown().meta.version} code/>
                                <Detail name="Works with" value={`Wayfare ${shown().minAppVersion} or later`}/>
                                <Detail name="License" value={shown().meta.license}/>
                                <Detail name="Released" value={shown().meta.released}/>
                                <Detail name="Updated" value={shown().meta.updated}/>
                                <Detail name="Tags" value={(shown().tags ?? []).join(', ')}/>
                                <Detail name="Location" value={props.row.installed?.path} code/>
                                <Show when={shown().meta.homepage}>
                                    <Text as="dt" tone="muted">Homepage</Text>
                                    <dd class="min-w-0"><Button variant="link" class="max-w-full truncate" onClick={openHomepage}>{shown().meta.homepage}</Button></dd>
                                </Show>
                            </dl>
                        </PageSection>
                    </>
                )}
            </Show>
        </div>
    );
}

/** A line of the theme's information, if there is anything to say. */
function Detail(props: {name: string; value?: string; code?: boolean}) {
    return (
        <Show when={props.value}>
            <Text as="dt" tone="muted">{props.name}</Text>
            <Text as="dd" variant={props.code ? 'code' : undefined} select class="min-w-0 break-words">{props.value}</Text>
        </Show>
    );
}
