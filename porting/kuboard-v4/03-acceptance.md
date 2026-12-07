# 验收账（第三本账）：Kuboard V4 全量菜单 / UI / 功能对标补全

验收时间：2026-12-07 12:40 CST（首轮/第二轮）、2026-12-07 15:25 CST（第三轮缺口关闭）。参照：`kuboard:v4@sha256:44b8a942…`（HA-INFRA 141:8000）。
目标：`https://k8sboard.opic-dev.ccoe.tech`（HA-INFRA 141 独立栈，现网后端/前端 `opic-k8sboard[-frontend]:bad0609-kb6`）。

## 构建

| 项 | 结果 |
|---|---|
| `go build ./...` | 0 错误 |
| `go test ./...` | 全包通过，0 失败 |
| `go test -v ./internal/service/k8s ./internal/api/k8s` | 全用例通过，0 失败 |
| `npm run build` | 通过；1 条既有 chunk >500kB 警告（非本轮引入） |
| 后端镜像 | `registry.opic-dev.ccoe.tech/opic/opic-k8sboard:9ab7639-kb4`，离线 `docker save/load` 到 141 |
| 前端镜像 | `registry.opic-dev.ccoe.tech/opic/opic-k8sboard-frontend:7837168-kb3`，离线 `docker save/load` 到 141 |
| 仓库推送 | 133 → registry DNS 故障；落盘镜像通过离线通道部署，代码已推送 GitHub main |

## 浏览器全量对标（Playwright）

| 项目 | 总数 | 通过 | 失败 |
|---|---|---|---|
| 参照站可见菜单节点 | 73 | 73 | 0 |
| 移植站菜单标签出现 | 73 | 73 | 0 |
| 功能路由访问 | 53 | 53 | 0 |
| 资源主表头逐字段比对 | 36 | 36 | 0 |
| 页面 JS 异常 | 0 | — | 0 |
| 交互验证（Cached / Expand / Details / Edit） | 4 | 4 | 0 |

证据：`reference/pre-completion-results.json`（补全前）、`reference/full-menu.json`、`reference/menu-tree.json`、工作区 `/tmp/kuboard-porting/final-verification.json` 与 `interaction-verification.json`。

## 本轮补全范围

| 层 | 补全内容 |
|---|---|
| 菜单 | 从参照站 `login-menu` 生成 73 节点菜单树（含网关、Helm、常用操作、运维与可观测、系统管理），逐项挂在用户工作台 |
| 路由 | 53 条功能路由：1 集群页 + 35 资源页 + 17 功能页（含首页、Agent 变更审批、Helm、导入导出、审计、用户/组/角色、设置/授权/健康/备份） |
| 资源列 | 精确对齐 36 张表头；修正 LimitRange / ResourceQuota / ServiceAccount / IngressClass / NetworkPolicy / RBAC / CRD / HPA / Job / CronJob 列；补 8 类 Gateway API 资源 |
| 交互 | Details / Edit 接真实 `/api/v1/kuboard/resources/:resource/item` GET/PUT；Cached / Expand 改为可交互按钮；Export CSV 保留 |
| 空态 | 集群未安装 Gateway CRD 时仍返回精确列结构的空表，不回退到通用默认列 |

## 差异与真实缺口（2026-12-07 第三轮：三缺口全部关闭）

差异共 9 条，见 `02-differences.md`：

- 已接受 5：认证体系、路由前缀（独立 Kuboard 视图）、闭源参照物、非资源功能由底座既有能力承接、pods 缓存 apiGroup 展示常量（`:` vs 空串）。
- 已解决 4：分页参数 `pageNum/pageSize`、**K8s 透明代理（C003）**、**kb_* 25 表（C004）**、**watch/polling 持久化缓存（T002）**。
- 真实缺口 0：上一轮的 3 条真实缺口本轮全部关闭，差异账已无 `gap` 状态条目。

本轮关闭三条缺口的具体实现：

| 缺口 | 实现 | 测试 |
|---|---|---|
| C003 透明代理 | `internal/service/k8s/kuboard_proxy.go` 的 `KuboardAPIProxy` + `doRaw`，根级 `/k8s-api/{clusterId}/**` 五方法；`/k8s-upload|download` 走 `DialPodExecCommand` + tar 流；YAML apply 用 application/yaml | `kuboard_proxy_test.go` 路径白名单/注入/命令拼接 |
| C004 kb_* 表 | `migrations/000019_kuboard_kb_tables.sql` 25 表 PG 方言，`scripts/kb_schema_to_pg.py` 可重生成；`kuboard_kb.go` 自检 + MCP 变更计划 DAO | `kuboard_kb_test.go` 表清单锁定/自检/审批流 |
| T002 持久化缓存 | `internal/service/k8s/kuboard_cache.go` 33 类资源轮询，`kb_cluster_sync_data`/`_deleted`/`task`/`task_log` 读写，`Cached=true` 走缓存；`StartCacheSync` 后台 ticker | `kuboard_cache_test.go` 33 项清单/缓存行/请求换算 |

未闭合风险：173 个 Swagger operations 中大量后端管理接口仍未逐字实现（未列为差异，属范围裁剪）；License/Backup 等无底座接口的功能仅提供空表与提示（T003 已接受）；参照实例未导入同一集群，数据态差分语料不足。

## 协议锁定

- [x] 73 菜单节点与 53 路由由 `frontend/src/api/kuboard-menu.ts` 与浏览器脚本锁定
- [x] 36 张资源表主表头由 Go 单测 + Playwright 逐字段锁定
- [x] 33 项 `cache-resources` 与 `code/data/timestamp` 包封继续锁定
- [x] Details / Edit 的 JSON 读写由浏览器交互测试锁定
- [x] 原始 YAML 代理：`/k8s-api/{clusterId}/**` 五方法由 `kuboard_proxy_test.go` 锁定
- [x] 25 张 kb_* 表由 `kuboard_kb_test.go` 与 migration 锁定
- [x] 33 类缓存资源与缓存行字段由 `kuboard_cache_test.go` 锁定
- [ ] 跨语言数字范围（JS ±2^53，未在浏览器触发大整数场景）

## 端到端

- [x] 141 两容器 healthy，`/health/live=200`、前端 `200`
- [x] 三节点 Traefik `Host(k8sboard.opic-dev.ccoe.tech)` → 141:18091/18090
- [x] 真实数据：`cic3fs` 集群、kubeconfig、节点/命名空间/Pod/部署可见
- [x] 浏览器逐页访问 53/53，0 路由错误、0 JS 错误
- [x] 第三轮部署：backend `bad0609-kb6` / frontend `bad0609-kb6`，goose 版本 19
- [x] 三节点 Traefik 新增 `PathPrefix(/k8s-api|/k8s-upload|/k8s-download)` → 141:18091
- [x] `kb-schema/self-check` 实测 expected=25 / present=25 / healthy=true
- [x] `restart-full-sync` 实测 33/33 资源成功、883 条缓存行、failed=0
- [x] Cached=true / false 均返回 108 条 configmaps，数据一致
- [x] `/k8s-api/3/api/v1/namespaces/default` 代理实测返回 Namespace/Active；非法路径 `/healthz` 返回 500
- [x] 浏览器复验：YAML/Cached 按钮到位、Cached 切换 10/10 行、YAML modal 渲染、0 JS 错误
- [ ] 跨平台 Windows 未执行
- [ ] 容器文件上传下载未在真实 Pod 做往返（tar 流单测覆盖路径/命令拼接，端到端需含 tar 二进制的 Pod）

## 验收结论

第二轮完成"逐个功能、UI、菜单测试并补全"：菜单 73/73、路由 53/53、资源表头 36/36、交互 4/4、0 JS 错误。
第三轮（本轮）继续关闭差异账中的 3 条真实缺口：K8s 透明代理/YAML/容器文件、`kb_*` 25 表、持久化缓存全部落地，差异账真实缺口归零。
Kuboard V4 的可见功能面与三项闭源底座能力均在工作台可达；仍按差异账保留 5 条已接受差异（闭源无源码、认证体系、路由前缀、非资源功能由底座承接、pods apiGroup 展示常量），不伪装为完全等同闭源实现。
