# SPEC-0002：修复 K8s 资源组路径与写操作 Content-Type

- 状态：active
- 负责人：OPIC Platform
- 日期：2026-12-11

## 背景

在阿里云 `opic-infra` 环境部署 `opic-k8sboard` 并纳管 `ali3fs` 后，执行全功能浏览器 + API 回归发现 3 处核心资源管理缺陷：

1. **资源组路径丢失 API Group（BUG-K8S-01）**
   - `nsPath` 忽略 `group` 参数，命名空间下统一拼成 `/api/v1/namespaces/<ns>/<plural>`，集群级直接返回 `/<plural>`。
   - 影响：`workloads`（Deployment/StatefulSet/DaemonSet/Job/CronJob/HPA/PDB）、`network`（Ingress）、`configs`（Role/RoleBinding）在指定命名空间或集群级查询时请求 K8s 返回 `404`。
2. **core/v1 资源创建缺少 `/api/v1` 前缀（BUG-K8S-02）**
   - `ResourceCreate` 直接使用 `spec.group` 拼接路径，core/v1 类型（`ConfigMap`、`Secret`、`Pod`、`Service` 等）的 `group` 为空，拼出 `/namespaces/default/configmaps`，K8s 返回 `404 page not found`。
3. **PATCH 请求 Content-Type 不被 K8s 接受（BUG-K8S-03）**
   - `k8sREST.do` 对所有带 body 的方法固定设置 `Content-Type: application/json`，而 K8s `PATCH` 要求 `application/merge-patch+json`（或 strategic/json-patch/apply），导致资源更新（`ResourcePatch`、`ResourceAction` 扩缩容/重启/污点、`KuboardResourcePatch`）返回 `415 Unsupported Media Type`。

## 用户故事

作为平台运维人员，我在 `opic-k8sboard` 工作台选择 `ali3fs` 集群与 `3fs` 命名空间时，能够正常查看工作负载、服务与入口、配置与密钥，并能创建、更新、删除 ConfigMap 等 K8s 资源。

## 目标 / 非目标

- 目标：
  - `nsPath` 按 `group` 正确拼接命名空间级与集群级路径（core/v1 补 `/api/v1`，命名组补 `/apis/<group>`）。
  - `ResourceCreate` 对 core/v1 资源显式补 `/api/v1`。
  - `k8sREST.do` 对 `PATCH` 使用 `application/merge-patch+json`（兼容核心资源、原生组资源与 CRD）。
  - 新增单元测试覆盖上述路径与请求头。
- 非目标：不改动 K8s 集群本身；不扩展新的资源类型；不调整认证会话模型。

## 验收标准

| # | 标准 | 证据 |
|---|---|---|
| 1 | `nsPath` 对 core/v1 与命名组在 namespaced / all-namespaces 下生成合法路径 | `resource_paths_test.go` |
| 2 | `ResourceCreate` 创建 ConfigMap 请求 `/api/v1/namespaces/<ns>/configmaps`，创建 Deployment 请求 `/apis/apps/v1/namespaces/<ns>/deployments` | `resource_paths_test.go` |
| 3 | `k8sREST.do` 的 PATCH 请求头为 `application/merge-patch+json` | `resource_paths_test.go` |
| 4 | `go test ./internal/service/k8s/... ./internal/api/k8s/...` 全部通过 | CI / 本地测试输出 |
| 5 | 重新部署后 `TC-01`~`TC-18` 全功能回归通过 | `docs/test-reports/2026-12-11-aliyun-ali3fs/report.md` |
