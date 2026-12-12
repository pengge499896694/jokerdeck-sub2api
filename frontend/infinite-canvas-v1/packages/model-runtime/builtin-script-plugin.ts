import { builtinCallScripts } from "./src/call-scripts/builtin";

/** 将同一份内置源码编译为普通模块函数，严格 CSP 下无需动态求值。 */
export function createBuiltinRunnerModule() {
    return `export const compiledScripts = new Map([${builtinCallScripts.map(({ source }) =>
        `[${JSON.stringify(source)}, (() => { ${source}\nreturn main; })()]`
    ).join(",\n")}]);`;
}

export function builtinScriptPlugin() {
    return {
        name: "builtin-call-scripts",
        enforce: "pre" as const,
        transform(_code: string, id: string) {
            if (id.replaceAll("\\", "/").endsWith("/model-runtime/src/compiled.ts")) {
                return { code: createBuiltinRunnerModule(), map: null };
            }
        },
    };
}
