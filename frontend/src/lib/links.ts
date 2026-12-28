// The app's website, and its pages on GitHub.
export const WEBSITE = 'https://wayfare.aquilox.com';

const REPOSITORY = 'https://github.com/aquilox-hq/wayfare';

export const SOURCE = REPOSITORY;
export const RELEASES = `${REPOSITORY}/releases`;
/** The page of one version, with its release notes. */
export const releasePage = (version: string) => `${RELEASES}/tag/v${version}`;
const file = (path: string) => `${REPOSITORY}/blob/main/${path}`;
/** What the app keeps, and what it sends to whom. */
export const PRIVACY_POLICY = file('docs/privacy.md');
export const CLI_GUIDE = file('docs/cli.md');
export const SCRIPTS_GUIDE = file('docs/scripts.md');
export const THEME_GUIDE = file('docs/themes.md#making-a-theme');
/** What AI agents can and cannot do. */
export const AGENT_SAFETY = file('docs/agent-safety.md');
/** A new issue on the form for bugs (.github/ISSUE_TEMPLATE/bug.yml). */
export const REPORT_PROBLEM = `${REPOSITORY}/issues/new?template=bug.yml`;
