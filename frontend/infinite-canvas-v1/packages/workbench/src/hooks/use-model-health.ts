import axios from "axios";
import { useEffect, useState } from "react";
import { buildModelApiUrl } from "@infinite-canvas/model-runtime/script";
import { isEmbeddedGateway } from "@workbench/lib/gateway-models";
import { encodeGroupModel, type AiConfig } from "@workbench/stores/use-config-store";
import { network } from "@workbench/services/network/runtime";

export type ModelHealth = { id: string; status: "unknown" | "available" | "recent_failure" | "isolated"; source?: string; checked_at?: string };
export function useModelHealth(config: AiConfig, open: boolean) {
    const [health, setHealth] = useState<Record<string, ModelHealth>>({});
    useEffect(() => {
        if (!open) return;
        const controller = new AbortController();
        setHealth({});
        void Promise.all(config.channels.filter((channel) => isEmbeddedGateway(channel.baseUrl)).flatMap((channel) => channel.groups.map(async (group) => {
            try {
                const response = await axios.get<{ data: ModelHealth[] }>(network.url(buildModelApiUrl(channel.baseUrl, "/models?health=true"), "model"), {
                    headers: { Authorization: `Bearer ${group.apiKey}` }, signal: controller.signal,
                });
                return Object.fromEntries((response.data.data || []).map((item) => [encodeGroupModel(group.id, item.id), item]));
            } catch { return {}; }
        }))).then((items) => { if (!controller.signal.aborted) setHealth(Object.assign({}, ...items)); });
        return () => controller.abort();
    }, [config.channels, open]);
    return health;
}

export function modelHealthLabel(health: ModelHealth | undefined) {
    return health?.status === "available" ? "近期成功" : health?.status === "recent_failure" ? "最近失败" : health?.status === "isolated" ? "已隔离" : "待验证";
}
