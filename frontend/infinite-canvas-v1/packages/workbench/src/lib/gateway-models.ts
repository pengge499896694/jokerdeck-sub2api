/** The embedded gateway uses OpenAI image requests, including Gemini aliases. */
const gatewayHosts = new Set([
    "jokerdeck.cc.cd", "jokerdeck.de5.net", "jokerdeck.ccwu.cc", "jokerdeck.new.tg",
    "jokerdeck.us.ci", "jokerdeck.bbroot.com", "jokerdeck.kz.ci", "jokere.duckdns.org",
    "sub2api.186-244-245-198.sslip.io", "api.jokere.asia", "jokere.icu",
]);

function isGatewayOrigin(url: URL) {
    const current = new URL(location.origin);
    return url.origin === current.origin || (url.protocol === "https:" && current.protocol === "https:" && gatewayHosts.has(url.hostname) && gatewayHosts.has(current.hostname));
}

export function isEmbeddedGateway(baseUrl: string | undefined) {
    if (!baseUrl || typeof location === "undefined") return false;
    try {
        const url = new URL(baseUrl, location.origin);
        return isGatewayOrigin(url) && /^(?:\/v1)?\/?$/.test(url.pathname);
    } catch { return false; }
}

export function configuredModelsUrl(endpoint: string) {
    const url = new URL(endpoint, location.origin);
    if (isGatewayOrigin(url) && url.pathname === "/v1/models") {
        url.searchParams.set("include_unavailable", "true");
        return url.href;
    }
    return endpoint;
}
