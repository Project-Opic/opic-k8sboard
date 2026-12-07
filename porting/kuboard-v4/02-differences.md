# 差异登记账（第二本账）

机器可读源：`differences.jsonl`。本文件由 `diff_register.py render` 生成，不要手改。

## 编号体系

| 前缀 | 范围 |
|---|---|
| `C` | 核心语义 / 通用行为 |
| `T` | 终端 / UI / 渲染 |
| `E` | 环境、进程、远程执行 |

新前缀必须先在上一张表登记，不允许事后追加含义。

## 每条差异的五要素

编号、现象、原因、决策（已解决 / 已接受 / 真实缺口）、对应测试。

## 登记表

<!-- RENDER:START -->
| 编号 | 标题 | 现象 | 原因 | 决策 | 测试 | 状态 |
|---|---|---|---|---|---|---|
| `C001` | 认证体系不同 | Kuboard 登录 POST /api/login.kuboard.cn/v4/login 要求密码 base64，返回 RSA JWT；本实现沿用底座 JWT + 图形验证码 + SUC0000 包封 | 参照实现是独立闭源应用，身份体系属于自身底座；目标是 opic-techbase 的既有统一认证 | 已接受：认证与权限不属于本轮可见功能等价范围，接口行为以浏览器可观察页面为准 | porting/kuboard-v4/00-reference.md（参照登录参数） | 已接受 |
| `C002` | 分页参数命名 | Kuboard 集群接口用 pageNum/pageSize，本实现工作台接口用 page/size；Kuboard 兼容口同时接受 pageNum/pageSize | 两套底座的分页契约不同 | 已解决：兼容口逐字接受参照参数，内部统一转 page/size；前端沿用底座契约 | internal/api/k8s/kuboard.go KuboardClusterList | 已解决 |
| `C003` | K8s API 代理路径未实现 | Kuboard 用 /k8s-api/{clusterId}/** 代理并直读 K8s 对象；本实现用 /api/v1/kuboard/resources/:resource 收敛成行 | 目标侧已有通用 REST 客户端与资源收敛层，重做透明代理会绕开既有权限与错误分类 | 真实缺口：原始 YAML 读写、文件上传下载、proxy-discover 等代理能力留待后续批次 | internal/service/k8s/kuboard.go | 真实缺口 |
| `C004` | kb_* 数据库表未移植 | 参照实现有 25 张 kb_* 表（含 cluster_sync_data / mcp_change_plan / audit_event 月表）；本实现复用 otechbase 既有 18 张 biz_k8s_* 表，未新建 kb_* schema | 本轮核心闭环聚焦资源可见性；缓存同步、MCP 变更计划、审计月表尚未纳入范围 | 真实缺口：后续批次按 kuboard-v4-schema.sql 逐表设计迁移，避免提前造空表制造第二份真相 | porting/kuboard-v4/reference/kuboard-v4-schema.sql | 真实缺口 |
| `E001` | 闭源参照物无源码 | 镜像内只有编译产物，无法获取 Java/Vue 源码与上游测试 | Kuboard V4 未开源 | 已接受：以 Swagger + 菜单树 + DDL + 浏览器实抓作为行为规格，符合行为等价重写路线 | porting/kuboard-v4/reference-lock.json | 已接受 |
| `T001` | 路由前缀不同 | Kuboard 页面路径为 /k8s/api/pods 等，本实现挂在 /kuboard/resources/pods | 目标应用已有 /k8s/* 路由族（k8smanager 移植资产），直接覆盖会破坏既有书签与菜单 | 已接受：新增独立 Kuboard 兼容视图，保留原有 K8s 运维菜单 | frontend/src/router/index.tsx | 已接受 |
| `T002` | 缓存同步未实现 | Kuboard 资源页默认读本地 watch/polling 缓存（Cached 开关），本实现每次直连 K8s API | 参照实现有 kb_cluster_sync_* 三张缓存表与后台同步任务；本轮未移植持久化缓存层 | 真实缺口：本轮核心闭环只保证数据可见性与列语义，缓存一致性/离线浏览能力在后续批次实现 | frontend/src/pages/kuboard/KuboardResourcePage.tsx 的 Cached 标签 | 真实缺口 |
<!-- RENDER:END -->
