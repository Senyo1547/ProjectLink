import { build } from "esbuild";
import { copyFile } from "node:fs/promises";
await build({
  entryPoints: ["app.jsx"],
  bundle: true,
  minify: true,
  outdir: "dist",
  target: "chrome100",
  define: { "process.env.NODE_ENV": '"production"' },
  legalComments: "eof",
});
await copyFile("index.html", "dist/index.html");
