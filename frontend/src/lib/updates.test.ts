import {describe, expect, it} from 'vitest';
import {Obstacle} from '../../bindings/wayfare/internal/core/updates';
import {State, type Status} from '../../bindings/wayfare/internal/services/updates';
import {looksForUpdates, restartLoses, UpdateAction, updateView} from './updates';

const status = (change: Partial<Status>): Status => ({state: State.Idle, obstacle: Obstacle.$zero, version: '', percent: 0, problem: '', ...change});

describe('updateView', () => {
    it('offers a check until there is a new version, then the version', () => {
        expect(updateView(status({}))).toEqual({button: {label: 'Check for updates', action: UpdateAction.Check}});
        expect(updateView(status({state: State.Latest})).text).toBe('Wayfare is up to date.');
        expect(updateView(status({state: State.Available, version: '1.2.0'}))).toEqual({
            text: '1.2.0 is available.', button: {label: 'Update', action: UpdateAction.Download},
        });
    });

    it('has a label but nothing to do while it checks', () => {
        expect(updateView(status({state: State.Checking})).button).toEqual({label: 'Checking…'});
    });

    it('gives the way to stop a download, and to restart after it', () => {
        expect(updateView(status({state: State.Downloading, percent: 42}))).toEqual({text: '42%', button: {label: 'Cancel', action: UpdateAction.Cancel}});
        expect(updateView(status({state: State.Ready})).button?.action).toBe(UpdateAction.Restart);
    });

    it('says why something failed, and tries the same again', () => {
        const check = updateView(status({state: State.CheckFailed, problem: 'could not reach GitHub: no such host'}));
        expect(check).toEqual({problem: 'Update check failed. Could not reach GitHub: no such host.', button: {label: 'Try again', action: UpdateAction.Check}});
        expect(updateView(status({state: State.DownloadFailed, problem: 'the disk is full'})).button?.action).toBe(UpdateAction.Download);
    });

    it('gives the command of a system package', () => {
        const available = {state: State.Available, version: '1.2.0'};
        const deb = updateView(status({...available, obstacle: Obstacle.Deb}));
        expect(deb.command).toBe('sudo apt install ./wayfare-v1.2.0-linux-amd64.deb');
        expect(deb.button?.action).toBe(UpdateAction.Releases);
        expect(updateView(status({...available, obstacle: Obstacle.RPM})).command).toBe('sudo dnf install ./wayfare-v1.2.0-linux-x86_64.rpm');
    });

    it('only asks to move a Mac app that is not in its place', () => {
        const view = updateView(status({state: State.Available, version: '1.2.0', obstacle: Obstacle.Translocated}));
        expect(view.note).toContain('Applications folder');
        expect(view.button).toBeUndefined();
    });

    it('offers nothing where the app never updates itself', () => {
        for (const obstacle of [Obstacle.NotRelease, Obstacle.Flatpak]) {
            expect(updateView(status({obstacle})).button).toBeUndefined();
            expect(looksForUpdates(status({obstacle}))).toBe(false);
        }
        expect(looksForUpdates(status({obstacle: Obstacle.Deb}))).toBe(true);
    });
});

describe('restartLoses', () => {
    it('names the unsaved tabs and a run', () => {
        expect(restartLoses(0, false)).toBe('');
        expect(restartLoses(1, false)).toBe('1 tab has unsaved changes. Restarting discards them.');
        expect(restartLoses(3, true)).toBe('3 tabs have unsaved changes. Restarting discards them. A test run is in progress. Restarting stops it.');
    });
});
