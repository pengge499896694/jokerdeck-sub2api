import { test } from "node:test";
import assert from "node:assert/strict";
import { configuredModelsUrl } from "../src/lib/gateway-models";
import { detectChannelModel } from "../src/lib/model-utils";

test("gateway models keep routing prefixes, image capability and OpenAI calls", () => {
    Object.defineProperty(globalThis, "location", { value: { origin: "https://jokerdeck.de5.net" }, configurable: true });
    const names = [
        "[AS专线] gemini-3-pro-image-preview", "[AS专线] gemini-3.1-flash-image",
        "[AS专线] gemini-nano-banana-3", "[AS专线] nano-banana-2.1",
        "[专线] gemini-3-pro-image-preview", "[专线] gemini-3.1-flash-image",
        "[超分] gpt-image-2", "[超分] gpt-image-2.5-flare", "[超分] gpt-image-2.5-sunburst",
        "gemini-3-pro-image-preview", "gemini-3.1-flash-image-preview",
        "gpt-image-2", "gpt-image-2.5-flare", "gpt-image-2.5-sunburst",
        "gpt-image-2.6-flare", "gpt-image-2.6-sunburst", "nano-banana-2", "nano-banana-2.1",
    ];
    const models = names.map((name) => detectChannelModel(name, location.origin));
    assert.equal(new Set(models.map((model) => model.name)).size, 18);
    assert.ok(models.every((model) => model.capability === "image" && model.scriptId === "openai-image"));
    assert.equal(configuredModelsUrl(`${location.origin}/v1/models`), `${location.origin}/v1/models?include_unavailable=true`);
    assert.equal(configuredModelsUrl("https://api.jokere.asia/v1/models"), "https://api.jokere.asia/v1/models?include_unavailable=true");
    assert.equal(detectChannelModel("gemini-nano-banana-3", "https://api.jokere.asia/v1").scriptId, "openai-image");
    assert.equal(configuredModelsUrl("https://external.example/v1/models"), "https://external.example/v1/models");
    assert.equal(detectChannelModel("nano-banana-2", "https://external.example").scriptId, "gemini-image");
    Reflect.deleteProperty(globalThis, "location");
});
