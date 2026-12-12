import { appDatabase } from "@workbench/utils/indexed-db";
import { network } from "@workbench/services/network/runtime";
import localforage from "localforage";
import { fetchChannelModels } from "@infinite-canvas/model-runtime/channels";
import { configuredModelsUrl } from "@workbench/lib/gateway-models";
import { detectChannelModel } from "@workbench/lib/model-utils";

import type { ChannelAdapter } from "./runtime";
import type { ModelChannel } from "@infinite-canvas/shared/channels";

export function createBrowserChannels(): ChannelAdapter {
    const store = localforage.createInstance({ name: appDatabase, storeName: "channels", driver: localforage.INDEXEDDB });
    return {
        async load() {
            const saved = await store.getItem<ModelChannel[]>("channels");
            if (saved !== null) return saved;
            // Copy credentials once; old projects, settings and custom scripts
            // stay in their original storage and remain accessible in 0.x.
            let legacy;
            try { legacy = JSON.parse(localStorage.getItem("infinite-canvas:ai_config_store") || "null"); }
            catch { return null; }
            const oldChannels = legacy?.state?.config?.channels;
            if (!Array.isArray(oldChannels)) return null;
            const imported: ModelChannel[] = oldChannels.filter((channel) => typeof channel.baseUrl === "string" && channel.baseUrl.trim()).map((channel, index) => ({
                id: channel.id || `legacy-channel-${index}`,
                name: channel.name || "旧版渠道",
                baseUrl: channel.baseUrl,
                groups: [{
                    id: `legacy-group-${channel.id || index}`,
                    name: "旧版渠道配置",
                    apiKey: typeof channel.apiKey === "string" ? channel.apiKey : "",
                    models: (Array.isArray(channel.models) ? channel.models : []).map((model: string | { name: string }) => typeof model === "string" ? model : model.name).filter((name: unknown): name is string => typeof name === "string" && Boolean(name.trim())).map((name: string) => detectChannelModel(name.trim(), channel.baseUrl)),
                }],
            }));
            if (!imported.length) return null;
            await store.setItem("channels", imported);
            return imported;
        },
        async save(channels) {
            await store.setItem("channels", channels);
            return channels;
        },
        listModels: (channel, group, format, signal) => fetchChannelModels(channel.baseUrl, group.apiKey, format, (url) => network.url(configuredModelsUrl(url), "model"), signal),
    };
}
