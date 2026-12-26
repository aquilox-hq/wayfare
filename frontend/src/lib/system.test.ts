import {describe, expect, it} from 'vitest';
import {systemText} from './system';

describe('systemText', () => {
    it('gives the version of macOS', () => {
        expect(systemText({OS: 'darwin', Arch: 'arm64', OSInfo: {ID: '24C101', Name: 'MacOS', Version: '15.2', Branding: 'Sequoia'}}))
            .toBe('macOS 15.2 (arm64)');
    });

    it('gives the edition, release and build of Windows, not the release it left at 2009', () => {
        expect(systemText({OS: 'windows', Arch: 'amd64', OSInfo: {ID: '24H2', Name: 'Windows 10 Pro', Version: '2009 (Build: 26100)', Branding: 'Windows 11 Pro'}}))
            .toBe('Windows 11 Pro 24H2, build 26100 (amd64)');
    });

    it('names the distribution of Linux', () => {
        expect(systemText({OS: 'linux', Arch: 'amd64', OSInfo: {ID: 'ubuntu', Name: 'Ubuntu', Version: '24.04', Branding: '24.04 LTS'}}))
            .toBe('Linux, Ubuntu 24.04 (amd64)');
    });

    it('leaves out what could not be read', () => {
        const unknown = {ID: 'Unknown', Name: 'Unknown', Version: 'Unknown', Branding: ''};
        expect(systemText({OS: 'linux', Arch: 'amd64', OSInfo: unknown})).toBe('Linux (amd64)');
        expect(systemText({OS: 'windows', Arch: 'amd64', OSInfo: unknown})).toBe('Windows (amd64)');
        expect(systemText({OS: 'darwin', Arch: 'arm64', OSInfo: null})).toBe('macOS (arm64)');
    });
});
