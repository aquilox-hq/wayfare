// The pictures of Wayfare's own tools. They are built into the app, as it lists its tools without the catalogue:
// the command line tool's is in its folder of the catalogue, and the MCP server, which is not in the catalogue, has its here.
// The tool's manifest does not name it, as the catalogue takes no SVG.
import {MCP_ID, TOOL_ID} from "../lib/extensions";
import commandLineTool from "../../../extensions/tool/wayfare-cli/icon.svg";
import mcpServer from "./icons/mcp-server.svg";

/** The address of each tool's picture, by the tool's ID. */
export const toolIcons: Record<string, string> = {[TOOL_ID]: commandLineTool, [MCP_ID]: mcpServer};
