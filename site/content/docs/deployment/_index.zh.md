---
title: 部署指南
linkTitle: 部署指南
weight: 4
description: >-
  构建、部署、迁移与回滚的完整路径。
---

## 构建矩阵

| 产物 | 命令 | 说明 |
|---|---|---|
| 后端二进制 | `make build` | `bin/techbase` |
| 前端产物 | `make frontend-build` | `frontend/dist` |
| 后端镜像 | `make docker-build` | compose 服务 |
| 生产部署 | `make deploy-prod` | 服务器侧构建 + compose |
| 迁移 | `make migrate-up` | 含 000019 |

## 部署步骤

### 1. 生产 compose

```text
opic-net
  techbase    Gin :9680（otechbase + kb_*）
  frontend    nginx
入口 Traefik  techbase.<domain>
```
### 2. 迁移与回滚

启动时自动执行迁移；`000019` 创建 25 张 `kb_*` 表，均为 `IF NOT EXISTS`，可重复执行。
回滚优先回退镜像 tag；`kb_*` 表可保留，不影响底座业务。
### 3. 集群接入

1. 在底座登记集群 kubeconfig；
2. 验证底座 K8s 域可访问；
3. 打开兼容视图触发首次缓存；
4. 检查 `cache-status` 与同步日志。
### 4. 生产验收

- 底座 204 个既有端点回归；
- Kuboard 兼容路由无 404/5xx；
- `kb-schema/self-check` 通过；
- 写操作仍走底座权限与审计。

## 升级与回滚

- 应用回滚：恢复上一版镜像 tag。
- 迁移回滚：`kb_*` 表可保留；如需清理，先确认无兼容视图使用。
- 缓存异常：停止同步任务，清理对应集群缓存后重建。
- 回滚后重跑底座健康检查与兼容视图冒烟。

## 注意事项

- 不要把 `kb_*` 表放进独立数据库；同库不同前缀便于事务与运维。
- 大集群缓存会占用磁盘，需设置保留与清理策略。
- 兼容视图不能替代底座 K8s 治理页面；写操作仍以底座为准。
