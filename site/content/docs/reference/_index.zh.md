---
title: 参考手册
linkTitle: 参考手册
weight: 6
description: >-
  API、配置、命令与错误码速查。
---

## API 概览

兼容路由挂在 `/api/v1/k8s/` 下，路径保持 Kuboard V4 形状；鉴权复用底座 JWT/RBAC。

| 分组 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| 集群 | `/cluster.kuboard.cn/v4/cluster` | JWT + RBAC | 集群列表与概览 |
| 缓存资源 | `/cluster.kuboard.cn/v4/cluster-cache/cache-resources` | JWT + RBAC | 按集群/命名空间取缓存资源 |
| 选择集群 | `/cluster.kuboard.cn/v4/cluster-cache/select-cluster` | JWT + RBAC | 会话式选择 |
| 选择命名空间 | `/cluster.kuboard.cn/v4/cluster-cache/select-namespace` | JWT + RBAC | 命名空间选择 |
| 缓存状态 | `/cluster.kuboard.cn/v4/cluster-cache/cache-status` | JWT + RBAC | 同步状态 |
| 数据计数 | `/cluster.kuboard.cn/v4/cluster-cache/cache-data-count` | JWT + RBAC | 缓存数据量 |
| 同步日志 | `/cluster.kuboard.cn/v4/cluster/:uid/sync-task-logs` | JWT + RBAC | 任务日志 |
| 全量重同步 | `/cluster.kuboard.cn/v4/cluster/:uid/restart-full-sync` | JWT + 写权限 | 受控动作 |
| schema 自检 | `/config.kuboard.cn/v4/kb-schema/self-check` | JWT + RBAC | 25 张表检查 |
| 变更计划 | `/mcp.kuboard.cn/v4/change-plans` | JWT + RBAC | 只读列表/详情 |
| 计划动作 | `/mcp.kuboard.cn/v4/change-plans/:planId/:action` | JWT + 写权限 | 受控动作 |

## 配置项

| 键 | 默认值 | 说明 |
|---|---|---|
| `SERVER_PORT` | `9680` | 后端端口 |
| `PG_HOST / PG_PORT` | `127.0.0.1 / 5433` | PostgreSQL |
| `DB_NAME / DB_SCHEMA` | `opicdb / otechbase` | 主 schema；`kb_*` 同库 |
| `JWT_SECRET` | `（生成）` | 必须覆盖默认值 |
| `K8S_CACHE_TTL` | `按环境` | 缓存有效期 |
| `K8S_SYNC_CONCURRENCY` | `按环境` | 同步并发 |

## 常用命令

| 命令 | 说明 |
|---|---|
| `make migrate-up` | 执行迁移（含 000019） |
| `make migrate-status` | 查看迁移版本 |
| `make dev` | 本地后端 |
| `make dev-frontend` | 本地前端 |
| `make build` | 编译后端 |
| `make test` | 单元与契约测试 |

## 错误码

| 码 | 含义 | 处置 |
|---|---|---|
| `SUC0000` | 成功 | — |
| `SYS1009` | 规则违反 | 按中文原因修正 |
| `SYS9103` | 权限拒绝 | 核对角色与权限码 |
| `HTTP 404` | 兼容路径未命中 | 核对 Kuboard 路由形状 |
| `HTTP 409` | 同步任务冲突 | 等待当前任务结束 |
| `HTTP 500` | 未预期错误 | 查看日志；检查 K8s 连通性 |

## 目录结构

```text
internal/api/k8s/          Kuboard 兼容 handlers
internal/service/k8s/      集群访问与缓存同步
migrations/                含 000019_kuboard_kb_tables.sql
porting/kuboard-v4/        参照 schema 与差异资产
frontend/                  React 控制台与兼容视图
docs/                      底座文档
site/                      OINK 文档站
```
