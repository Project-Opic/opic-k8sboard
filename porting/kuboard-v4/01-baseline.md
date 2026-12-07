# 行为基线账（第一本账）：Kuboard V4

规格源是闭源镜像，因此"上游测试"一项天然为空；用 **Swagger 形状 + 菜单树 + DDL + 浏览器实抓** 四类证据替代。

## 1. 测试移植

| 上游测试 | 本实现测试 | 状态 | 说明 |
|---|---|---|---|
| （无源码、无测试文件） | — | 不适用 | 参照物为 Docker 镜像，上游未随镜像发布测试 |

统计：上游 `0` 个可获取测试文件；已移植 `0`；改写 `0`；以差分语料与线路形状测试替代。

## 2. 差分语料

语料只能由参照实现生成，不能手写。首批语料从 `/v3/api-docs` 的 schema 与真实响应采样生成。

| 语料 | 守护的行为 | 结果 |
|---|---|---|
| `corpus/kuboard-v4/api-envelope.*` | 成功响应固定为 `{"code":200,"data":...,"timestamp":...}` | 待录制 |
| `corpus/kuboard-v4/cluster-page.*` | 集群列表 `data.list/pageNum/pageSize/total` 字段名与默认值 | 待录制 |
| `corpus/kuboard-v4/cache-resources.*` | 25 类被同步资源及 `syncType` 枚举 | 待录制 |
| `corpus/kuboard-v4/login-menu.*` | 12 个一级菜单、73 个可见菜单项的层级与 `isHide` 口径 | 已抓取（`reference/login-menu.json`） |
| `corpus/kuboard-v4/schema.*` | 25 张 `kb_*` 表的列、索引、默认值 | 已抓取（`reference/kuboard-v4-schema.sql`） |

## 3. 线路形状测试

| 协议 / 接口 | 锁定的内容 | 测试位置 |
|---|---|---|
| `POST /api/login.kuboard.cn/v4/login` | 密码必须 base64；`userSource` 默认 `dao`；响应含 `accessToken/tokenId` | `reference/openapi.json` schema `KuboardLoginRequest` |
| `GET /api/cluster.kuboard.cn/v4/cluster` | 分页字段名、默认值、空列表形状 | 实抓样本 + 待写 Go 测试 |
| `GET /api/cluster.kuboard.cn/v4/cluster-cache/cache-resources` | `apiGroup/resource/syncType` 字段与顺序 | 实抓样本 + 待写 Go 测试 |
| `GET /v3/api-docs` | OpenAPI 3.1.0、173 operations、35 tags | `reference/openapi.json` |
| 浏览器 17 页 | 侧栏菜单、表头、按钮、空态文案 | `reference/ui-pages.json`（采集脚本输出） |

## 4. 示例入编译

| 示例 | 是否在构建内 | 覆盖的接缝 |
|---|---|---|
| `reference/openapi.json` | 否（规格资产，进版本库供审计） | API 形状 |
| `reference/login-menu.json` | 否（规格资产） | 菜单与权限元数据 |
| `reference/kuboard-v4-schema.sql` | 否（规格资产） | 持久化模型 |

## 浏览器实抓证据（2026-12-07）

采集脚本：`/tmp/kuboard-porting/capture-ui.js`；输出：`/tmp/kuboard-porting/ui-pages.json` 与 17 张截图。

- 登录页：版本号 v4.3.7.2，输入框 `Username:` / `Please input your password`，按钮 `Reset` / `Login`。
- 登录态：token 存于前端状态，后端单会话（API 与浏览器同时登录会互相挤下线）。
- 集群页表头：`UID, Name, Description, Version, Import Type, Import Status, Status, Create Time, Operation`。
- 节点页表头：`Name, Cluster, Roles, Status, Scheduling, Version, Internal IP, Creation Time, Operation`。
- 命名空间页表头：`Name, Cluster, Status, Labels, Creation Time, Operation`。
- 部署/有状态集/守护进程集表头：`Name, Cluster, Namespace, Ready, Strategy, Creation Time, Operation`。
- 任务表头：`Name, Cluster, Namespace, Status, Completions, Duration, Creation Time, Operation`。
- CronJob 表头：`Name, Cluster, Namespace, Status, Schedule, Active Jobs, Last Schedule, Creation Time, Operation`。
- Pod 表头：`Name, Cluster, Namespace, Ready, Phase, Restarts, Creation Time, Operation`。
- 事件页表头：`Name, Cluster, Namespace, Type, Target Object, Reason, Count, Creation Time, Is Alive, Dead Time, Operation`。
- 操作审计表头：`Client, Request Id, Operator, Operation Target, Action, Request Time, User Id, User Name, Remote IP, Scope Type, Cluster, Namespace, Api Group, Resource, ID/Name, Action, Status, Duration`。
- 资源列表页公共按钮：`Cached / Multi-scope / Single scope / Add filter / Search / Reset / Expand / Export CSV`。
- 页面 JS 错误：0。

## 覆盖缺口

| 未覆盖部分 | 原因 | 风险 | 计划 |
|---|---|---|---|
| 151 个非核心 operations | 本轮只做核心闭环（老板已确认分阶段） | 功能缺口 | 后续批次逐项登记实现 |
| 真实 K8s 资源数据 | 参照实例当前未导入集群，列表为空态 | 空态与有数据态行为差异未覆盖 | 下一批次导入集群后补录语料 |
| MFA / OIDC / Webhook | 依赖外部身份源 | 无法在隔离环境等价验证 | 登记为 E 系列差异 |
| Helm Market / MCP 变更审批 | 依赖外部访问与上游数据 | 暂不可测 | 后续批次 |
