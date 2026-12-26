import type {System} from "@wailsio/runtime";

const UNKNOWN = 'Unknown'; // what Wails gives for a detail it could not read

/** The user's system, as Wails tells it; its details are null when they could not be read. */
export type SystemInfo = Pick<System.EnvironmentInfo, 'OS' | 'Arch'> & {OSInfo: System.EnvironmentInfo['OSInfo'] | null};

/** The system's name and version, then its processor: "macOS 15.2 (arm64)". */
export function systemText({OS, Arch, OSInfo}: SystemInfo): string {
    const known = (detail?: string) => (detail && detail !== UNKNOWN ? detail : '');
    const joined = (...parts: string[]) => parts.filter(Boolean).join(' ');
    const version = known(OSInfo?.Version);

    let name: string = OS;
    if (OS === 'darwin') {
        name = joined('macOS', version);
    } else if (OS === 'windows') {
        // Version holds the build, but starts with a release that Windows has left at 2009
        // since then; the current one, such as 24H2, is in ID
        const build = /Build: (\d+)/.exec(version)?.[1];
        name = joined(known(OSInfo?.Branding) || 'Windows', known(OSInfo?.ID)) + (build ? `, build ${build}` : '');
    } else if (OS === 'linux') {
        const distribution = joined(known(OSInfo?.Name), version);
        name = distribution ? `Linux, ${distribution}` : 'Linux';
    }
    return `${name} (${Arch})`;
}
