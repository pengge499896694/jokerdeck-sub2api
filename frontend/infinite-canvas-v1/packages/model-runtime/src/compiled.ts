// Web 构建由 builtin-script-plugin 注入静态函数；Node 保留现有脚本执行方式。
export const compiledScripts = new Map<string, (params: unknown) => unknown>();
