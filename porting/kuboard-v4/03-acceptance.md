# 验收账（第三本账）：Kuboard V4 全量菜单 / UI / 功能对标补全

验收时间：2026-12-07 12:40 CST。参照：`kuboard:v4@sha256:44b8a942…`（HA-INFRA 141:8000）。
目标：`https://k8sboard.opic-dev.ccoe.tech`（HA-INFRA 141 独立栈，后端 `opic-k8sboard:9ab7639-kb4` / 前端 `opic-k8sboard-frontend:7837168-kb3`）。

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

## 差异与真实缺口

差异共 8 条，见 `02-differences.md`：

- 已接受 4：认证体系、路由前缀（独立 Kuboard 视图）、闭源参照物、非资源功能由底座既有能力承接。
- 已解决 1：分页参数 `pageNum/pageSize`。
- 真实缺口 3：K8s 透明代理（部分缓解：详情/编辑已实现，原始 YAML/文件上传未实现）、`kb_*` 25 表未移植、watch/polling 缓存未持久化（Cached/Expand 按钮已补，离线缓存仍未实现）。

未闭合风险：173 个 Swagger operations 中仍有大量后端管理接口未逐字实现；License/Backup 等无底座接口的功能仅提供空表与提示；参照实例未导入同一集群，数据态差分语料不足。

## 协议锁定

- [x] 73 菜单节点与 53 路由由 `frontend/src/api/kuboard-menu.ts` 与浏览器脚本锁定
- [x] 36 张资源表主表头由 Go 单测 + Playwright 逐字段锁定
- [x] 33 项 `cache-resources` 与 `code/data/timestamp` 包封继续锁定
- [x] Details / Edit 的 JSON 读写由浏览器交互测试锁定
- [ ] 原始 YAML 代理与跨语言数字范围（真实缺口）

## 端到端

- [x] 141 两容器 healthy，`/health/live=200`、前端 `200`
- [x] 三节点 Traefik `Host(k8sboard.opic-dev.ccoe.tech)` → 141:18091/18090
- [x] 真实数据：`cic3fs` 集群、kubeconfig、节点/命名空间/Pod/部署可见
- [x] 浏览器逐页访问 53/53，0 路由错误、0 JS 错误
- [ ] 跨平台 Windows 未执行

## 验收结论

本轮按老板要求完成"逐个功能、UI、菜单测试并补全"：菜单 73/73、路由 53/53、资源表头 36/36、交互 4/4、0 JS 错误。
Kuboard V4 的可见功能面已在工作台完整可达；闭源底座能力（缓存同步、`kb_*` 数据表、原始 K8s 透明代理）仍按差异账保留为真实缺口，不伪装完成。
