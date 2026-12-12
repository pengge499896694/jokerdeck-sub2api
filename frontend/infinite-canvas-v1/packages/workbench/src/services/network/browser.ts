import { normalizeLocalProxyUrl, useConfigStore } from "@workbench/stores/use-config-store";
import type { NetworkAdapter } from "./runtime";

let serverCanvasRelay = { enabled: false, endpoint: "", allowedHosts: [] as string[] };

function isOptimizedCanvasEntry() {
    return window.name === "jokerdeck-canvas-optimized" || new URLSearchParams(window.location.search).get("network") === "optimized";
}

/** 沿用国内优化入口的服务器素材中转与认证；失败时不放宽允许域名。 */
export async function initializeServerCanvasRelay() {
    if (!isOptimizedCanvasEntry()) return;
    const controller = new AbortController();
    const timeout = window.setTimeout(() => controller.abort(), 1500);
    try {
        const token = localStorage.getItem("auth_token");
        if (!token) return;
        const response = await fetch("/api/v1/canvas/network-config", {
            headers: { Authorization: `Bearer ${token}` },
            credentials: "same-origin",
            cache: "no-store",
            signal: controller.signal,
        });
        const data = response.ok ? await response.json() : null;
        const endpoint = data?.endpoint === "/api/v1/canvas/network/fetch" ? data.endpoint : "";
        serverCanvasRelay = {
            enabled: data?.enabled === true && Boolean(endpoint),
            endpoint,
            allowedHosts: Array.isArray(data?.allowed_hosts) ? data.allowed_hosts : [],
        };
    } catch {
        serverCanvasRelay = { enabled: false, endpoint: "", allowedHosts: [] };
    } finally {
        window.clearTimeout(timeout);
    }
}

export function createBrowserNetwork(): NetworkAdapter {
    return {
        kind: "browser",
        url(url, mode) {
            if (mode !== "model" && mode !== "sync" && isOptimizedCanvasEntry() && serverCanvasRelay.enabled && /^https?:\/\//i.test(url)) {
                try {
                    const target = new URL(url);
                    const host = target.hostname.toLowerCase().replace(/\.$/, "");
                    if (target.origin !== window.location.origin && !target.username && !target.password && serverCanvasRelay.allowedHosts.some(suffix => host === suffix || host.endsWith(`.${suffix}`))) {
                        return `${serverCanvasRelay.endpoint}?url=${encodeURIComponent(url)}`;
                    }
                } catch { return url; }
            }
            const { proxyEnabled, proxyUrl } = useConfigStore.getState().config;
            if (!proxyEnabled || !/^https?:\/\//i.test(url)) return url;
            const base = normalizeLocalProxyUrl(proxyUrl);
            if (!base || url.startsWith(`${base}/`)) return url;
            return mode === "sync" ? `${base}/_sync/${encodeURIComponent(url)}` : `${base}/${url}`;
        },
    };
}
