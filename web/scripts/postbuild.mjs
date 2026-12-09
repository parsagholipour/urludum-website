// Runs after `react-router build`:
// - /404 (prerendered from the catch-all route) becomes /404.html, which Caddy
//   serves with status 404 for unknown paths;
// - the SPA fallback goes: every real page is prerendered;
// - build/csp.caddy gets the Content-Security-Policy, allowing exactly the
//   inline scripts React Router writes into the pages (by hash), so no
//   'unsafe-inline'.
import { createHash } from "node:crypto";
import { readdir, readFile, rename, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";

const client = "build/client";
await rename(join(client, "404/index.html"), join(client, "404.html"));
await rm(join(client, "404"), { recursive: true });
await rm(join(client, "__spa-fallback.html"), { force: true });

async function* htmlFiles(dir) {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) yield* htmlFiles(path);
    else if (entry.name.endsWith(".html")) yield path;
  }
}

const hashes = new Set();
for await (const file of htmlFiles(client)) {
  const html = await readFile(file, "utf8");
  for (const [, attrs, body] of html.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi)) {
    if (/\bsrc\s*=/i.test(attrs)) continue;
    const type = /\btype\s*=\s*"([^"]*)"/i.exec(attrs)?.[1]?.toLowerCase();
    if (type && type !== "module" && type !== "text/javascript") continue; // data blocks (JSON-LD)
    hashes.add(`'sha256-${createHash("sha256").update(body, "utf8").digest("base64")}'`);
  }
}

const csp = [
  "default-src 'none'",
  `script-src 'self' ${[...hashes].sort().join(" ")}`,
  "style-src 'self'",
  "img-src 'self'",
  "connect-src 'self'",
  "base-uri 'none'",
  "form-action 'self'",
  "frame-ancestors 'none'",
].join("; ");
await writeFile("build/csp.caddy", `# Written by web/scripts/postbuild.mjs.\nheader Content-Security-Policy "${csp}"\n`);
console.log(`postbuild: 404.html, CSP with ${hashes.size} inline script hashes`);
