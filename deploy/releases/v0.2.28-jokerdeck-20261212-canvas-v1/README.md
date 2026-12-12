# 无限画布升级与模型目录修复

基于线上 `v0.2.28-jokerdeck-20261212-passive-user-probes` 的完整源码差异构建，保留该版本已有功能。无限画布升级至 v1.0.0 最新 main 提交 `63f6c597911a18954ea7ae26aa0b56dea27fbfce`，旧版入口与浏览器项目数据保留。

修复完整模型 ID、nano-banana 生图识别、同源渠道的 OpenAI 图片协议及后端线路别名图片校验；增加画布专用 `include_unavailable=true` 模型目录查询，分组白名单和生成时的健康隔离继续生效。无需数据库迁移。

发布前验证 18 个独立模型 ID、3 个超分别名、鉴权与白名单、旧版/新版资源。复用当前容器环境与资源，平滑 reload Nginx，保留旧资源并观察 600 秒。失败自动回滚，禁止用旧备份覆盖上线后的业务数据。

服务器回滚：`python3 /opt/sub2api/staging/v0.2.28-jokerdeck-20261212-canvas-v1/rollback.py`。
