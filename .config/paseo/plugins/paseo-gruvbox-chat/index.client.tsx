import type { PluginClientContext } from "@getpaseo/plugin/client";
import type { PluginCleanup } from "@getpaseo/plugin";
import { buildGruvboxChatCss, buildSideWorkShadowCss } from "./client/styles";
import { installGruvboxChatStyles } from "./client/web";

export default function contribute(_client: PluginClientContext): PluginCleanup {
  return installGruvboxChatStyles(buildGruvboxChatCss, buildSideWorkShadowCss);
}
