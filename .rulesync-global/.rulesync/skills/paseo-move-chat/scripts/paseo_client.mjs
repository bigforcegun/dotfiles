// connectToDaemon for Paseo >= 0.18.2, where @getpaseo/cli ships as an esbuild bundle and
// dist/utils/client.js no longer exists. Mirrors the CLI's own connectSelectedDaemon
// (packages/cli/src/utils/client.ts) on the public packages it was built from:
// @getpaseo/client/node/lean + @getpaseo/server/daemon-files. Same export name and options
// shape as the old module, so move_chat.py and the eval stand's shims are unchanged.
//
// PASEO_MOVE_NODE_MODULES: the node_modules holding @getpaseo/* (inside app.asar for Desktop).
// Read-only: reads $PASEO_HOME/cli-client-id if present, never creates it.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { randomUUID } from "node:crypto";
import { pathToFileURL } from "node:url";

const NM = process.env.PASEO_MOVE_NODE_MODULES;

async function load(pkg, sub) {
  if (!NM) throw new Error("PASEO_MOVE_NODE_MODULES is not set");
  const root = join(NM, pkg);
  const target = JSON.parse(readFileSync(join(root, "package.json"), "utf8")).exports?.[sub]?.default;
  if (!target) throw new Error(`${pkg} has no export ${sub}`);
  return import(pathToFileURL(join(root, target)).href);
}

function clientId(home) {
  try {
    const v = readFileSync(join(home, "cli-client-id"), "utf8").trim();
    if (v) return v;
  } catch {}
  return `cid_${randomUUID().replace(/-/g, "")}`;
}

export async function connectToDaemon(options) {
  const { createLeanHostClient, parseHostTarget } = await load("@getpaseo/client", "./node/lean");
  const files = await load("@getpaseo/server", "./daemon-files");
  const target = options.target;
  if (!target) throw new Error("connectToDaemon: options.target is required");
  const timeout = options.timeout ?? 15000;
  const home = target.kind === "instance" ? target.home : files.resolvePaseoHome();
  const host = target.kind === "endpoint"
    ? target.host
    : (await files.waitForDaemonReady(home, { timeoutMs: timeout })).listen;
  const password = parseHostTarget(host).password
    || (process.env.PASEO_PASSWORD ? process.env.PASEO_PASSWORD : undefined);
  const token = password ? null : files.readLocalCredentialForTarget(home, host);
  const client = createLeanHostClient(host, {
    clientId: clientId(home),
    clientType: "cli",
    ...(password ? { password } : {}),
    ...(token ? { localCredential: () => files.readLocalCredentialForTarget(home, host) ?? undefined } : {}),
    connectTimeoutMs: timeout,
    reconnect: { enabled: false },
  });
  try {
    await client.connect();
    return client;
  } catch (error) {
    await client.close();
    throw error;
  }
}
