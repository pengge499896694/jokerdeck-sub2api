import { workbenchViteConfig } from "../../packages/workbench/vite";
import { builtinScriptPlugin } from "../../packages/model-runtime/builtin-script-plugin";

const config = workbenchViteConfig(new URL("./", import.meta.url));
export default {
    ...config,
    plugins: [...config.plugins!, builtinScriptPlugin()],
    base: "/infinite-canvas/v1/",
    build: { outDir: "../../../public/infinite-canvas/v1", emptyOutDir: true },
};
