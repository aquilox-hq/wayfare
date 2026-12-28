// The app's website, and its pages on GitHub.
export const WEBSITE = 'https://wayfare.aquilox.com';

const REPOSITORY = 'https://github.com/aquilox-hq/wayfare';

export const SOURCE = REPOSITORY;
export const RELEASES = `${REPOSITORY}/releases`;
const file = (path: string) => `${REPOSITORY}/blob/main/${path}`;
export const LICENSE = file('LICENSE');
/** What the app keeps, and what it sends to whom. */
export const PRIVACY_POLICY = file('docs/privacy.md');
export const CLI_GUIDE = file('docs/cli.md');
export const MCP_GUIDE = file('docs/mcp.md');
export const SCRIPTS_GUIDE = file('docs/scripts.md');
export const THEME_GUIDE = file('docs/themes.md#making-a-theme');
/** What AI agents can and cannot do. */
export const AGENT_SAFETY = file('docs/agent-safety.md');
/** A new issue on the form for bugs (.github/ISSUE_TEMPLATE/bug.yml). */
export const REPORT_PROBLEM = `${REPOSITORY}/issues/new?template=bug.yml`;
