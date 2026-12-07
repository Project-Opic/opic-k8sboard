# 验收账（第三本账）：Kuboard V4 核心闭环

验收时间：2026-12-07 09:19 CST。参照：`kuboard:v4@sha256:44b8a942…`（HA-INFRA 141:8000）。
目标：`https://k8sboard.opic-dev.ccoe.tech`（HA-INFRA 141 独立栈，后端 `opic-k8sboard:a24da4c-kb2` / 前端 `opic-k8sboard-frontend:ca3e957-kb1`）。

## 构建

| 项 | 结果 |
|---|---|
| `go build ./...` | 0 错误 |
| `go test ./...` | 7 个包通过，0 失败 |
| `go test -v ./internal/service/k8s ./internal/api/k8s` | 204 个用例/子用例通过，0 失败 |
| `npm ci && npm run build` | 通过；1 条既有 chunk >500kB 警告（非本轮引入） |
| 后端镜像 | `registry.opic-dev.ccoe.tech/opic/opic-k8sboard:a24da4c-kb2`，digest `sha256:049f0e32…` |
| 前端镜像 | `registry.opic-dev.ccoe.tech/opic/opic-k8sboard-frontend:ca3e957-kb1`，digest `sha256:68edbf0a…` |

## 测试

| 项目 | 总数 | 通过 | 失败 | 跳过 |
|---|---|---|---|---|
| Go 测试（k8s 两包，含子用例） | 204 | 204 | 0 | 0 |
| 浏览器对标页面（主表头逐字段比对） | 13 | 13 | 0 | 0 |
| 菜单叶子可达性 | 27 | 27 | 0 | 0 |
| Kuboard 兼容 HTTP 接口包封比对 | 4 | 4 | 0 | 0 |
| 资源种类列形状单测 | 6 | 6 | 0 | 0 |

跳过项说明：无。浏览器控制台错误 `[]`，页面 JS 异常 `[]`。

## 公开 API 审计

| 项 | 参照实现 | 本实现 |
|---|---|---|
| OpenAPI operations | 173（138 paths / 35 tags） | 7 个 Kuboard 兼容口 + 1 个资源查询口（本轮） |
| 资源种类 | 33 类缓存资源 | 27 类可查询页面、33 项缓存资源清单逐字对齐 |
| 响应包封 | `code/data/timestamp` 三字段 | 三字段逐字对齐（已删多余的 message/exception/warnings） |
| 分页 | `list/pageNum/pageSize/total` | 同上 |
| 数据库表 | 25 张 `kb_*` | 复用既有 18 张 `biz_k8s_*`，未新建（C004 缺口） |

差异共 7 条：已接受 3 / 已解决 1 / 真实缺口 3，见 `02-differences.md`。

## 协议锁定

- [x] `POST /api/login.kuboard.cn/v4/login` 密码 base64、`userSource=dao` 已锁进参照快照（认证实现差异 C001）
- [x] `cluster` / `cache-resources` / `select-cluster` / `select-namespace` 包封与字段由 Go 测试锁定
- [x] 33 项缓存资源顺序与 `syncType` 由 `TestKuboardCacheResourcesShape` 锁定
- [x] 13 页主表头逐字段由 Playwright 实抓比对（13/13）
- [ ] 跨语言数字范围与原始 YAML 代理形状尚未锁定（C003 缺口）

## 端到端

- [x] 容器内：HA-INFRA 141 两容器 healthy，`/health/live` 与 `/health/ready` 均 200
- [x] 三节点 Traefik 文件路由：`Host(k8sboard.opic-dev.ccoe.tech)` → 141:18091/18090；本地 HTTPS 探测 200
- [x] 真实数据：从 133 `otechbase` 复制 cic3fs 集群与 kubeconfig 到 141 `ok8sboard`；节点 3 / 命名空间 10 / Pod 10 / 部署 10 / ConfigMap 10 行可见
- [x] 浏览器对照：参照站与移植站同会话逐页截图，0 JS 错误
- [ ] 跨平台（Windows）：未执行
- [ ] 原始 K8s YAML 读写、文件上传下载、proxy-discover：未实现（C003）

## 未闭合风险

| 风险 | 影响 | 处置 |
|---|---|---|
| 146 个 Swagger operations 未实现 | 后续功能缺口 | 按老板确认的分阶段计划继续，逐项入账 |
| 本地缓存与 watch/polling 同步未移植 | 离线浏览与缓存一致性不可用（T002） | 下一批次按 `kb_cluster_sync_*` 三表设计 |
| `kb_*` 25 张表未移植 | MCP 变更审批、审计月表无落点（C004） | 下一批次逐表设计迁移，避免提前造空表 |
| 参照实例未导入集群 | 有数据态的参照行为只比对了空态与列结构 | 下一批次在 kuboard 侧导入同一集群后补录差分语料 |
| 写操作（Details/Edit）按钮为占位 | 交互行为未等价 | 下一批次按 Swagger 请求形状实现并登记差异 |

## 验收结论

本轮"核心闭环"达标：27 个资源页可见、13 页表头逐字段对齐、4 个 Kuboard 兼容口包封逐字段对齐、0 JS 错误。
**不构成"kuboard-v4 全部功能完整移植"**——剩余功能按台账缺口逐批次推进。
