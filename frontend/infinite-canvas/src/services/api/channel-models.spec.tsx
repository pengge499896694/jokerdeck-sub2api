import axios from "axios";
import { afterEach, describe, expect, it, vi } from "vitest";
import { fetchImageModels } from "./image";
import { createModelChannel, defaultConfig, selectableModelsByCapability, modelOptionsFromChannels, normalizeChannelModels, resolveModelRequestConfig } from "@/stores/use-config-store";

vi.hoisted(() => {
  const values = new Map<string, string>();
  const storage = { getItem: (key: string) => values.get(key) ?? null, setItem: (key: string, value: string) => values.set(key, value), removeItem: (key: string) => values.delete(key) };
  Object.defineProperty(globalThis, "localStorage", { value: storage, configurable: true });
  Object.defineProperty(window, "localStorage", { value: storage, configurable: true });
});

const models = [
  "[AS专线] gemini-3-pro-image-preview", "[AS专线] gemini-3.1-flash-image",
  "[AS专线] gemini-nano-banana-3", "[AS专线] nano-banana-2.1",
  "[专线] gemini-3-pro-image-preview", "[专线] gemini-3.1-flash-image",
  "[超分] gpt-image-2", "[超分] gpt-image-2.5-flare", "[超分] gpt-image-2.5-sunburst",
  "gemini-3-pro-image-preview", "gemini-3.1-flash-image-preview",
  "gpt-image-2", "gpt-image-2.5-flare", "gpt-image-2.5-sunburst",
  "gpt-image-2.6-flare", "gpt-image-2.6-sunburst", "nano-banana-2", "nano-banana-2.1",
];

afterEach(() => vi.restoreAllMocks());
describe("channel model catalog", () => {
  it("keeps all 18 IDs through fetching, saving, image selection and requests", async () => {
    const get = vi.spyOn(axios, "get").mockResolvedValue({ data: { data: models.map((id) => ({ id })) } });
    const entries = await fetchImageModels({ baseUrl: window.location.origin, apiKey: "test", apiFormat: "openai" });
    expect(get.mock.calls[0][0]).toBe(`${window.location.origin}/v1/models?include_unavailable=true`);
    expect(entries.map((entry) => entry.id).sort()).toEqual([...models].sort());
    const channel = createModelChannel({ id: "image", baseUrl: window.location.origin, apiKey: "test", models: normalizeChannelModels(entries.map((entry) => entry.id)) });
    const config = { ...defaultConfig, channels: [channel], models: modelOptionsFromChannels([channel]) };
    const imageOptions = selectableModelsByCapability(config, "image");
    expect(new Set(imageOptions).size).toBe(18);
    expect(imageOptions.map((option) => resolveModelRequestConfig(config, option).model).sort()).toEqual([...models].sort());
  });
  it("does not add gateway parameters to an external provider", async () => {
    const get = vi.spyOn(axios, "get").mockResolvedValue({ data: { data: [] } });
    await fetchImageModels({ baseUrl: "https://provider.example/v1", apiKey: "test", apiFormat: "openai" });
    expect(get.mock.calls[0][0]).toBe("https://provider.example/v1/models");
  });
});
