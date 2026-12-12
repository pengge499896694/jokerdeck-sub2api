import assert from "node:assert/strict";
import { test } from "node:test";
import { builtinCallScripts } from "@infinite-canvas/model-runtime/call-scripts/builtin";
import { compiledScripts } from "@infinite-canvas/model-runtime/compiled";
import { runScript } from "@infinite-canvas/model-runtime/script";
import { toModelError } from "@infinite-canvas/model-runtime/execute";
import { dataUrlBlob } from "@infinite-canvas/model-runtime/media";
import { normalizePluginImages } from "@infinite-canvas/model-runtime/script";
import { createBuiltinRunnerModule } from "../../model-runtime/builtin-script-plugin";

test("内置生图在禁止动态求值时仍发送完整模型 ID、4K 和最高质量", async () => {
    const script = builtinCallScripts.find(item => item.id === "openai-image")!;
    const module = await import("data:text/javascript;base64," + Buffer.from(createBuiltinRunnerModule()).toString("base64"));
    const originalFunction = globalThis.Function;
    let sent: any;
    compiledScripts.set(script.source, (params: any) => module.compiledScripts.get(script.source)({ ...params, utils: { ...params.utils, request: async (config: any) => {
        sent = config.data;
        return { data: [{ b64_json: "AA==" }] };
    } } }));
    globalThis.Function = function () { throw new EvalError("unsafe-eval blocked"); } as any;
    const host = { mapUrl: (url: string) => url, toBlob: async () => new Blob(), toDataUrl: async () => "", toPublicUrl: async () => "" };
    try {
        const result = await runScript({ capability: "image", script: script.source, config: { baseUrl: "https://provider.invalid/v1", apiKey: "test-key", model: "[AS专线] gemini-nano-banana-3" } as any, prompt: "海边人像", options: { size: "3840x2160", quality: "max", count: 1 } }, host);
        assert.deepEqual(result, [{ b64_json: "AA==" }]);
        assert.equal(sent.model, "[AS专线] gemini-nano-banana-3");
        assert.equal(sent.size, "3840x2160");
        assert.equal(sent.quality, "max");
        await assert.rejects(runScript({ capability: "image", script: "async function main() { return []; }", config: {} as any }, host), /页面安全策略/);
    } finally {
        globalThis.Function = originalFunction;
        compiledScripts.delete(script.source);
    }
});

test("图片和视频请求取消脚本超时，轮询超过脚本期限仍能完成且可手动取消", async () => {
    const script = "async function main({utils}) { const response=await utils.request({url:'https://provider.invalid',timeout:1,adapter:async(config)=>({data:{timeout:config.timeout},status:200,headers:{},config})}); let attempt=0; return [response.timeout,await utils.poll(async()=>++attempt, value=>value===2?value:null,{timeoutMs:1,intervalMs:2})]; }";
    const host = { mapUrl: (url: string) => url, toBlob: async () => new Blob(), toDataUrl: async () => "", toPublicUrl: async () => "" };
    for (const capability of ["image", "video"] as const) {
            assert.deepEqual(await runScript({capability,script,config:{baseUrl:"https://provider.invalid"} as any},host),[0,2]);
            const controller = new AbortController();
            controller.abort();
            await assert.rejects(runScript({capability,script,config:{} as any,signal:controller.signal},host),{name:"AbortError"});
    }
});

test("保留模型脚本的服务错误，内部类型异常仍使用固定提示", () => {
    assert.equal(toModelError(new Error("image request failed: provider unavailable")).message, "image request failed: provider unavailable");
    assert.doesNotMatch(toModelError(new TypeError("private implementation detail")).message, /private implementation/);
});

test("Gemini 无候选图片时保留拦截和结束原因", async () => {
    const script = builtinCallScripts.find(item => item.id === "gemini-image")!;
    const module = await import("data:text/javascript;base64," + Buffer.from(createBuiltinRunnerModule()).toString("base64"));
    const main = module.compiledScripts.get(script.source);
    const params = { model: "gemini-image", prompt: "test", images: [], baseUrl: "https://provider.invalid", apiKey: "test-key", options: { count: 1 } };
    for (const [response, expected] of [[{ promptFeedback: { blockReason: "SAFETY" } }, /SAFETY/], [{ candidates: [{ finishReason: "IMAGE_OTHER", finishMessage: "provider declined image" }] }, /provider declined image/], [{ candidates: [] }, /未返回图片/]] as const) {
        await assert.rejects(main({ ...params, utils: { request: async () => response } }), expected);
    }
});

test("生图 base64 结果在严格 CSP 下本地解码，不通过网络读取内联图片", async () => {
    const originalFetch = globalThis.fetch;
    globalThis.fetch = async () => { throw new Error("connect-src blocks data:"); };
    try {
        const png = Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]);
        const [url] = normalizePluginImages([{ b64_json: png.toString("base64") }]);
        const blob = dataUrlBlob(url);
        assert.equal(blob.type, "image/png");
        assert.deepEqual(Buffer.from(await blob.arrayBuffer()), png);
        assert.equal(await dataUrlBlob("data:text/plain,hello%20world").text(), "hello world");
    } finally {
        globalThis.fetch = originalFetch;
    }
});
