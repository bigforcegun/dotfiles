// connectToDaemon for Paseo >= 0.18.2, where @getpaseo/cli ships as an esbuild bundle and
// dist/utils/client.js no longer exists. Mirrors the CLI's own connectSelectedDaemon
// (packages/cli/src/utils/client.ts) on the public packages it was built from, including the
// >= 0.22 owner-socket path (ownerEndpoint) and the pre-0.22 local-credential paths:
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

const LEGACY_LOCAL_CREDENTIAL = /^[A-Za-z0-9_-]{43}$/;

function legacyLocalCredential(home) {
  try {
    const v = readFileSync(join(home, "local-credential"), "utf8").trim();
    return LEGACY_LOCAL_CREDENTIAL.test(v) ? v : undefined;
  } catch {
    return undefined;
  }
}

export async function connectToDaemon(options) {
  const { createLeanHostClient, parseHostTarget } = await load("@getpaseo/client", "./node/lean");
  const files = await load("@getpaseo/server", "./daemon-files");
  const target = options.target;
  if (!target) throw new Error("connectToDaemon: options.target is required");
  const timeout = options.timeout ?? 15000;
  const home = target.kind === "instance" ? target.home : files.resolvePaseoHome();
  const ready = target.kind === "endpoint"
    ? { listen: target.host, ownerEndpoint: undefined }
    : await files.waitForDaemonReady(home, { timeoutMs: timeout });
  const host = ready.ownerEndpoint ?? ready.listen;
  const password = ready.ownerEndpoint ? undefined
    : parseHostTarget(host).password || (process.env.PASEO_PASSWORD ? process.env.PASEO_PASSWORD : undefined);
  const auth = {};
  if (password) {
    auth.password = password;
  } else if (!ready.ownerEndpoint && typeof files.readLocalCredentialForTarget === "function") {
    if (files.readLocalCredentialForTarget(home, host)) {
      auth.localCredential = () => files.readLocalCredentialForTarget(home, host) ?? undefined;
    }
  } else if (!ready.ownerEndpoint) {
    const token = legacyLocalCredential(home);
    if (token) auth.legacyLocalCredential = token;
  }
  const client = createLeanHostClient(host, {
    clientId: clientId(home),
    clientType: "cli",
    ...auth,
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
