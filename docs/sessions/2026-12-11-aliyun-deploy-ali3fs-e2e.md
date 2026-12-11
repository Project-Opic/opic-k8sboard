# 2026-12-11 阿里云 opic-infra 部署、ali3fs 纳管与全功能 E2E

## 背景

将 `opic-k8sboard` 部署到阿里云 `opic-infra` 环境，纳管 K8s 集群 `ali3fs`，并完整测试全部功能、产出含输入/输出/期望/步骤/结果/截图的测试报告。

## 过程

1. 在 `ali157` 使用 Go 1.27.0 + Node 24 构建前后端，静态编译（`CGO_ENABLED=0`）打包镜像并推送 Harbor（`registry.opic-dev.ccoe.vip:18700/opic/opic-k8sboard`）。
2. 部署至 `ali157:/data/opic/k8sboard-app`（schema `ok8sboard`、`CENTER_CODE=k8sboard`、NATS `OPIC_K8SBOARD`、Temporal `opic/k8sboard`、端口 `18091`/`18090`/`19681`）。
3. 配置 Traefik `k8sboard.opic-dev.ccoe.vip`，健康检查与 SPA 均 200。
4. 通过 API（真实 SVG 验证码解码登录）纳管 `ali3fs`（`context-opic-uat-k8s`，`v1.36.3`，5 节点），触发 Kuboard 全量缓存同步（33 类资源、530 行、0 失败）。
5. 执行 18 个 E2E 用例（83 个断言步骤），发现 BUG-K8S-01/02/03 三处资源管理缺陷。
6. 按 SDD 先写 `SPEC-0002` 与 `resource_paths_test.go`，修复 `nsPath`、`resourceCreatePath` 与 `PATCH` Content-Type，全仓 `go test ./...` 通过，提交 `891715e` 并重新部署。
7. 完整复测：**18/18 用例、83/83 步骤全部通过**，32 个前端核心路由无 404/白屏、0 JS 异常。

## 证据

- 线上地址：https://k8sboard.opic-dev.ccoe.vip/
- 测试报告：`docs/test-reports/2026-12-11-aliyun-ali3fs/report.md`（含 46 张 UI 与证据卡截图）
- 可复跑脚本：`tests/k8sboard_e2e_test.py`、`tests/kb_client.py`
- 环境观察：HAProxy `pg-ro/ali158` 抖动与认证层 fail-closed 误码建议已记录在报告第三节。
