import {For, Show} from "solid-js";
import {RunService} from "../../bindings/wayfare/internal/services/runs";
import type {Run} from "../../bindings/wayfare/internal/store/runs";
import {Bar, Button, EmptyState, ErrorText, Icon, IconName, Loading, Modal, StatusText, Table, TableCell, TableHeading, TableRow, Text, TextButton, toggleContextMenu} from "../design-system";
import {clock, dayOf, formatTime} from "../lib/format";
import {exportRun, REPORT_FORMATS, reportName, keptRunChanges} from "./keptRuns";
import {openKeptRun} from "./runner";
import {createLoad} from "../load";
import {MenuIcon} from "../shell/menus";
import {openDialog} from "../dialogs/dialogs";

/** Offer the report formats of a kept run, under the button that asked. */
export function openExportMenu(button: HTMLElement, collection: string, number: number) {
    toggleContextMenu(button, REPORT_FORMATS.map((format) => ({
        label: `${reportName(format)}…`,
        icon: MenuIcon.export,
        run: () => void exportRun(collection, number, format),
    })));
}

// as many as internal/runs keeps (runs.Max)
const RUNS_KEPT = 50;


/** The runs kept for a collection, newest first, each to open in a tab or export. */
export function RunHistory(props: {open: boolean; collection: string; onClose: () => void}) {
    // asked while open; another collection's runs are not shown while its own load
    const kept = createLoad({
        key: () => (props.open ? props.collection : undefined),
        ask: async (collection: string) => await RunService.Runs(collection) ?? [],
        empty: [] as Run[],
        failure: 'Runs could not be loaded.',
        again: keptRunChanges,
    });
    const runs = kept.value;
    const error = kept.error;
    const loading = kept.loading;

    const show = (run: Run) => {
        props.onClose();
        openKeptRun(props.collection, run);
    };

    return (
        <Modal open={props.open} title={`Test history · ${props.collection}`} icon={IconName.History} size="xl" onClose={props.onClose}>
            <div class="h-[min(600px,calc(100vh-190px))] overflow-auto p-4">
                <Show when={!loading()} fallback={<Loading>Loading runs…</Loading>}>
                    <Show when={!error()} fallback={<ErrorText>{error()}</ErrorText>}>
                        <Show when={runs().length} fallback={<EmptyState class="py-6 text-center">No runs yet. A run is kept here when it ends.</EmptyState>}>
                            <Table variant="lined">
                                <thead>
                                    <tr>
                                        <TableHeading class="w-14">#</TableHeading>
                                        <TableHeading class="w-[22%]">Started</TableHeading>
                                        <TableHeading>Ran</TableHeading>
                                        <TableHeading class="w-[18%]">Environment</TableHeading>
                                        <TableHeading class="w-[16%]">Result</TableHeading>
                                        <TableHeading class="w-20 text-right">Time</TableHeading>
                                        <TableHeading class="w-24"><span class="sr-only">Export</span></TableHeading>
                                    </tr>
                                </thead>
                                <tbody>
                                    <For each={runs()}>
                                        {(run) => {
                                            const total = run.steps?.length ?? 0;
                                            const failed = run.summary.failed;
                                            return (
                                                // the whole row opens the run; its button, which a click on the row also reaches, is there for the keys
                                                <TableRow pickable onClick={() => show(run)}>
                                                    <TableCell variant="code-sm" tone="faint">{run.number}</TableCell>
                                                    <TableCell variant="small" tone="muted" class="truncate">{dayOf(run.at)}, {clock(run.at)}</TableCell>
                                                    <TableCell>
                                                        <TextButton class="block w-full truncate" title="Open the results">{run.folder || 'Whole collection'}{run.iterations > 1 ? ` × ${run.iterations}` : ''}</TextButton>
                                                    </TableCell>
                                                    <TableCell variant="small" tone="muted" class="truncate">{run.environment || 'None'}</TableCell>
                                                    <TableCell>
                                                        {/* a stopped run neither passed nor failed: the stop button's square, as its results have */}
                                                        <Show
                                                            when={run.summary.stopped && !failed}
                                                            fallback={<StatusText variant={failed ? 'danger' : 'success'} small>{failed ? `${failed} of ${total} failed` : `${total} passed`}</StatusText>}
                                                        >
                                                            <Text variant="small" tone="muted" class="inline-flex items-center gap-1"><Icon name={IconName.Stop} size="sm"/>Stopped</Text>
                                                        </Show>
                                                    </TableCell>
                                                    <TableCell variant="code-sm" tone="muted" class="text-right">{formatTime(run.summary.millis)}</TableCell>
                                                    {/* a click here exports, and does not open the run */}
                                                    <TableCell class="text-right" onClick={(e) => e.stopPropagation()}>
                                                        <Button variant="ghost" size="sm" aria-haspopup="menu" onClick={(e) => openExportMenu(e.currentTarget, props.collection, run.number)}>Export</Button>
                                                    </TableCell>
                                                </TableRow>
                                            );
                                        }}
                                    </For>
                                </tbody>
                            </Table>
                        </Show>
                    </Show>
                </Show>
            </div>
            <Bar edge="top" class="flex min-h-8 items-center gap-3 px-4 py-0.5">
                <Text as="p" variant="small" tone="faint" class="min-w-0 flex-1">The newest {RUNS_KEPT} runs of this collection are kept, as summaries: no URLs, headers or bodies.</Text>
                <Show when={!loading() && runs().length}>
                    <Button variant="ghost" size="sm" onClick={() => openDialog({kind: 'clearRuns', collection: props.collection})}>Clear history</Button>
                </Show>
            </Bar>
        </Modal>
    );
}
