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
| `C003` | K8s API 代理路径未实现 | Kuboard 用 /k8s-api/{clusterId}/** 代理并直读 K8s 对象；本实现用 /api/v1/kuboard/resources/:resource 收敛成行 | 目标侧已有通用 REST 客户端与资源收敛层，重做透明代理会绕开既有权限与错误分类 | 已解决：/k8s-api/{clusterId}/** 五方法透明代理落地（method/path/query/body/Content-Type 逐字透传，YAML apply 走 application/yaml），/k8s-upload\|download 容器文件读写走 Pod exec + tar；路径白名单/注入防护已加 | internal/service/k8s/kuboard_proxy.go;internal/service/k8s/kuboard_proxy_test.go;internal/api/k8s/kuboard.go KuboardK8sAPIProxy;internal/api/routes.go | 已解决 |
| `C004` | kb_* 数据库表未移植 | 参照实现有 25 张 kb_* 表（含 cluster_sync_data / mcp_change_plan / audit_event 月表）；本实现复用 otechbase 既有 18 张 biz_k8s_* 表，未新建 kb_* schema | 本轮核心闭环聚焦资源可见性；缓存同步、MCP 变更计划、审计月表尚未纳入范围 | 已解决：migrations/000019_kuboard_kb_tables.sql 按参照 DDL 逐列移植 25 张 kb_* 表（PG 方言），kb_schema_to_pg.py 可重生成；配套 kb_* 自检与 MCP 变更计划最小 DAO；原 18 张 biz_k8s_* 表不动，不造第二份真相 | migrations/000019_kuboard_kb_tables.sql;internal/service/k8s/kuboard_kb.go;internal/service/k8s/kuboard_kb_test.go | 已解决 |
| `E001` | 闭源参照物无源码 | 镜像内只有编译产物，无法获取 Java/Vue 源码与上游测试 | Kuboard V4 未开源 | 已接受：以 Swagger + 菜单树 + DDL + 浏览器实抓作为行为规格，符合行为等价重写路线 | porting/kuboard-v4/reference-lock.json | 已接受 |
| `E002` | task_log id 长度溢出 | 首轮全量同步时 18 类资源报 SQLSTATE 22001：task_log.id 为 varchar(36)，但 taskID+时间戳拼接在长资源名（如 statefulsets/CRD）下超过 36 字符 | 参照站该列存 UUID（36 字符），移植侧误用可变长拼接 ID | 已解决：cacheLogID() 生成标准 UUID 形态 8-4-4-4-12（恰好 36 字符），单测校验长度 | internal/service/k8s/kuboard_cache.go cacheLogID;141 restart-full-sync 33/33 资源成功 | 已解决 |
| `T001` | 路由前缀不同 | Kuboard 页面路径为 /k8s/api/pods 等，本实现挂在 /kuboard/resources/pods | 目标应用已有 /k8s/* 路由族（k8smanager 移植资产），直接覆盖会破坏既有书签与菜单 | 已接受：新增独立 Kuboard 兼容视图，保留原有 K8s 运维菜单 | frontend/src/router/index.tsx | 已接受 |
| `T002` | 缓存同步未实现 | Kuboard 资源页默认读本地 watch/polling 缓存（Cached 开关），本实现每次直连 K8s API | 参照实现有 kb_cluster_sync_* 三张缓存表与后台同步任务；缓存持久化层仍未移植 | 已解决：33 类资源后台轮询写入 kb_cluster_sync_data（消失 UID 搬入 _deleted），kb_cluster_sync_task 记录 full_sync 状态，task_log 记录每次请求；KuboardResourceList Cached=true 从缓存读，cache-status/data-count/sync-task-logs/restart-full-sync API 落地 | internal/service/k8s/kuboard_cache.go;internal/service/k8s/kuboard_cache_test.go;frontend/src/pages/kuboard/KuboardResourcePage.tsx | 已解决 |
| `T003` | 非资源功能以底座既有能力承接 | 参照站 73 个可见菜单中的 Helm/审计/用户/角色/系统设置等 17 项，本实现用 opic-k8sboard 现有治理、系统、管理 API 提供等价功能页，不提供 Kuboard 自有数据库语义 | 目标应用已有统一身份、审计与系统设置底座，重复造 Kuboard 私有实体会产生第二份真相 | 已接受：菜单/路由/UI/数据可见性已补齐；License/Backup 等无对应底座接口的功能以空表与提示承接，保持真实缺口可审计 | frontend/src/pages/kuboard/KuboardFeaturePage.tsx；final-verification.json 53/53 路由 | 已接受 |
| `T004` | pods 缓存 apiGroup 展示常量 | 参照站 cache-resources 中 pods 的 apiGroup 为 ':'（核心组展示常量），落库时按 K8s 语义写空串 | 参照站 UI 用 ':' 表示 core/v1 pods，kb_* 表的 k8s_api_group 列存 K8s 原生 apiGroup（空串） | 已接受：API 展示 kuboardCacheResources 逐字保留 ':'；缓存行按 K8s 语义写空串，Cached 读取用 apiVersionFromPath 匹配 v1，行为等价 | internal/api/k8s/kuboard.go kuboardCacheResources[0];internal/service/k8s/kuboard_cache.go kuboardCacheDefs[0] | 已接受 |
<!-- RENDER:END -->
