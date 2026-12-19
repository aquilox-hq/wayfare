import {For, Show} from "solid-js";
import {RunService} from "../../bindings/wayfare/internal/services/runs";
import type {Run} from "../../bindings/wayfare/internal/store/runs";
import {Bar, Button, EmptyState, ErrorText, IconName, Loading, Modal, openContextMenu, StatusText, Table, TableCell, TableHeading, TableRow, Text} from "../design-system";
import {clock, dayOf, formatTime} from "../lib/format";
import {exportRun, REPORT_FORMATS, reportName, runsCleared} from "./keptRuns";
import {createLoad} from "../load";
import {MenuIcon} from "../shell/menus";
import {openDialog} from "../dialogs/dialogs";

/** Offer the report formats of a kept run, under the button that asked. */
export function openExportMenu(button: HTMLElement, collection: string, number: number) {
    const box = button.getBoundingClientRect();
    openContextMenu(box.left, box.bottom + 4, REPORT_FORMATS.map((format) => ({
        label: `${reportName(format)}…`,
        icon: MenuIcon.export,
        run: () => void exportRun(collection, number, format),
    })));
}

// as many as internal/runs keeps (runs.Max)
const RUNS_KEPT = 50;


/** The runs kept for a collection, newest first, each to export. */
export function RunHistory(props: {open: boolean; collection: string; onClose: () => void}) {
    // asked while open; another collection's runs are not shown while its own load
    const kept = createLoad({
        key: () => (props.open ? props.collection : undefined),
        ask: async (collection: string) => await RunService.Runs(collection) ?? [],
        empty: [] as Run[],
        failure: 'Runs could not be loaded.',
        again: runsCleared,
    });
    const runs = kept.value;
    const error = kept.error;
    const loading = kept.loading;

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
                                                <TableRow>
                                                    <TableCell variant="code-sm" tone="faint">{run.number}</TableCell>
                                                    <TableCell variant="small" tone="muted" class="truncate">{dayOf(run.at)}, {clock(run.at)}</TableCell>
                                                    <TableCell class="truncate">{run.folder || 'Whole collection'}{run.iterations > 1 ? ` × ${run.iterations}` : ''}</TableCell>
                                                    <TableCell variant="small" tone="muted" class="truncate">{run.environment || 'None'}</TableCell>
                                                    <TableCell>
                                                        <StatusText variant={failed ? 'danger' : 'success'} small>
                                                            {failed ? `${failed} of ${total} failed` : run.summary.stopped ? 'Stopped' : `${total} passed`}
                                                        </StatusText>
                                                    </TableCell>
                                                    <TableCell variant="code-sm" tone="muted" class="text-right">{formatTime(run.summary.millis)}</TableCell>
                                                    <TableCell class="text-right">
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
