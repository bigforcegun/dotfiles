import type { PluginServerContext } from "@getpaseo/plugin/server";

const DATED = /^\d{4}-\d{2}-\d{2} /;

/** Local calendar date of the daemon machine, e.g. "2026-11-19". */
function today(): string {
  const now = new Date();
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export default function contribute(server: PluginServerContext) {
  return server.addHook("workspace.create.after", async ({ workspace }, { paseo }) => {
    const handle = paseo.workspaces.ref(workspace.id);
    // The payload name can be null when Paseo derives it; the snapshot has the derived one.
    const name = workspace.name ?? (await handle.refresh())?.name ?? null;
    if (!name || DATED.test(name)) return;
    await handle.setTitle(`${today()} ${name}`);
  });
}
