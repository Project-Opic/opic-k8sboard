---
title: Kuboard 兼容面
linkTitle: 兼容面
weight: 8
description: 集群视图、缓存资源、命名空间选择、同步任务与 MCP 变更计划。
---

## 兼容范围

| 模块 | 路径 | 说明 |
|---|---|---|
| 集群 | `/cluster.kuboard.cn/v4/cluster` | 列表与概览 |
| 缓存资源 | `/cluster-cache/cache-resources` | 按集群/命名空间 |
| 选择器 | `/select-cluster`、`/select-namespace` | 会话式选择 |
| 状态 | `/cache-status`、`/cache-data-count` | 同步状态与数据量 |
| 同步日志 | `/cluster/:uid/sync-task-logs` | 任务日志 |
| 全量同步 | `/cluster/:uid/restart-full-sync` | 受控动作 |
| schema | `/config.kuboard.cn/v4/kb-schema/self-check` | 25 张表检查 |
| 变更计划 | `/mcp.kuboard.cn/v4/change-plans` | 只读列表/详情 |

## 缓存生命周期

```text
未同步 → 同步中 → 已同步
            ├─ 失败（可重试）
            └─ 部分成功（按命名空间）
```

- 首次打开页面触发按需同步；
- 定时任务刷新热点集群；
- 手动全量同步用于修复漂移；
- 缓存过期后回退实时读取或提示刷新。

## 命名空间选择

- 选择结果保存在会话/本地状态；
- 后续资源请求带集群 UID 与命名空间；
- 权限过滤在服务层完成，不能只靠前端隐藏；
- 选择器不缓存敏感列表。

## MCP 变更计划

变更计划是"可审阅的变更"：

1. 生成计划（资源、动作、影响面）；
2. 只读展示与讨论；
3. 走底座审批/权限；
4. 执行仍由底座 K8s 域完成；
5. 结果写审计。

这样既保留 MCP 的自动化能力，又不会让 Agent 绕过治理直接改集群。

## 与底座 K8s 域的分工

| 能力 | 兼容视图 | 底座 K8s 域 |
|---|---|---|
| 集群浏览 | ✅ 只读 | ✅ |
| 资源缓存 | ✅ | — |
| YAML/日志 | 只读展示 | ✅ 读写 |
| 终端 | — | ✅ Pod/SSH |
| Helm/部署任务 | — | ✅ |
| 写操作 | 计划/入口 | ✅ 执行与审计 |

## 验收要点

- 25 张 `kb_*` 表与参照 schema 对齐；
- 兼容路由无 404/5xx；
- 缓存同步可观测、可重试；
- 写操作不绕过底座权限与审计。
