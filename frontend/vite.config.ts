import { readFileSync } from "node:fs";
import { readFile } from "node:fs/promises";
import { extname } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig, type Plugin } from "vite";
import solid from "@solidjs/vite-plugin";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";

// The app's version is written once, in the file the installers are built from.
const config = readFileSync(new URL("../build/config.yml", import.meta.url), "utf8");
const version = /^ +version: "([^"]+)"/m.exec(config)?.[1];
if (!version) throw new Error("no version in build/config.yml");

// Under `wails3 dev` the app reads the catalogue of extensions from here, not from GitHub
// (internal/core/catalogue/address_dev.go).
const types: Record<string, string> = { ".json": "application/json", ".png": "image/png", ".webp": "image/webp" };
const catalogue: Plugin = {
  name: "wayfare-catalogue",
  apply: "serve",
  configureServer(server) {
    server.middlewares.use("/extensions", async (req, res) => {
      try {
        // URL resolves every "..", so the path stays in the folder
        const { pathname } = new URL(req.url ?? "/", "http://localhost");
        const data = await readFile(fileURLToPath(new URL(`../extensions${pathname}`, import.meta.url)));
        res.setHeader("Content-Type", types[extname(pathname)] ?? "application/octet-stream");
        res.end(data);
      } catch {
        res.statusCode = 404;
        res.end();
      }
    });
  },
};

// This version's release notes, for About. Built in, so that showing them asks nothing of the network.
const releaseNotes = readFileSync(new URL("../.github/release-notes.md", import.meta.url), "utf8");

// https://vitejs.dev/config/
export default defineConfig({
  define: { __APP_VERSION__: JSON.stringify(version), __RELEASE_NOTES__: JSON.stringify(releaseNotes) },
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    // the picture of the command line tool is built in from the catalogue's folder
    fs: { allow: [".", "../extensions"] },
  },
  plugins: [solid(), tailwindcss(), wails("./bindings"), catalogue],
});
