---
title: 架构
linkTitle: 架构
weight: 3
description: 请求链路、kb_* 数据模型、缓存同步与前端集成。
---

## 运行单元

与底座一致：`techbase`（Gin）+ `frontend`（React SPA）+ 可选 `mcpserver`。
本仓库在 K8s 域内新增 Kuboard 兼容路由与 `kb_*` 数据访问。

## 请求链路

```text
浏览器（Kuboard 兼容视图）
   └─ /api/v1/k8s/cluster.kuboard.cn/v4/...
        └─ internal/api/k8s（Kuboard handlers）
             └─ internal/service/k8s（复用 kubeconfig/mTLS 客户端）
                  ├─ 集群/命名空间列表
                  ├─ 资源缓存（kb_* 表）
                  └─ 同步任务与日志

MCP 客户端
   └─ /api/v1/k8s/mcp.kuboard.cn/v4/change-plans
        └─ 只读变更计划；动作端点受权限码约束
```

## 数据模型

- 独立 migration `000019_kuboard_kb_tables.sql`，25 张 `kb_*` 表；
- DDL 逐列移植自 Kuboard V4 参照 schema，MariaDB → PostgreSQL 方言改写；
- 索引名冲突处加表名前缀；
- 表覆盖审计事件、集群、缓存资源、同步任务、变更计划等兼容对象。

| 类别 | 示例表 | 用途 |
|---|---|---|
| 审计 | `kb_audit_event_*` | 兼容审计事件 |
| 集群 | `kb_cluster*` | 集群档案与状态 |
| 缓存 | `kb_cache_*` | 资源缓存与数据计数 |
| 同步 | `kb_sync_*` | 同步任务与日志 |
| 变更计划 | `kb_change_plan*` | MCP 变更计划 |

> 以 `migrations/000019_kuboard_kb_tables.sql` 与实际 schema 为准。

## 缓存同步

```text
触发（页面打开/手动/定时）
   → 选择集群与命名空间
   → 调用 K8s API 拉取资源
   → 写入 kb_* 缓存表
   → 记录同步任务与日志
   → 页面读取缓存（cache-resources）
```

- 缓存按集群/命名空间分区，避免全量拉取；
- `cache-status` 展示最近同步时间、结果与数据量；
- `restart-full-sync` 是受控动作，需要权限码并写审计；
- 缓存不是事实源：关键操作仍实时读 K8s。

## 前端集成

- 兼容视图挂在用户工作台，复用底座的登录态与菜单权限；
- 路由与请求路径保持 Kuboard V4 形状，降低使用成本；
- 组件复用底座的表格、抽屉与终端能力；
- 主题与底座一致，不引入第二套设计系统。

## 代码结构

| 路径 | 内容 |
|---|---|
| `internal/api/k8s/` | Kuboard 兼容 handlers 与路由 |
| `internal/service/k8s/` | 集群访问、缓存与同步 |
| `migrations/000019_kuboard_kb_tables.sql` | 25 张 `kb_*` 表 |
| `porting/kuboard-v4/` | 参照 schema、差异与验收资产 |
| `frontend/` | 兼容视图页面 |
| `docs/` | 底座文档与兼容说明 |
