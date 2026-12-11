---
title: 快速开始
linkTitle: 快速开始
weight: 2
description: >-
  环境准备、迁移、启动与兼容视图验证。
---

## 前置条件

| 工具 / 资源 | 版本 | 用途 |
|---|---|---|
| Go | ≥ 1.27 | 后端（以 `go.mod` 为准） |
| Node.js | ≥ 20 | 前端 |
| PostgreSQL | 16+ | schema `otechbase` + `kb_*` 表 |
| K8s 集群 | 1.28+ | kubeconfig 可访问 |
| Docker + Compose | 最近版 | 本地依赖栈 |

## 首次启动

### 1. 克隆与依赖

```bash
git clone https://github.com/Project-Opic/opic-k8sboard.git
cd opic-k8sboard
go mod download
(cd frontend && npm install)
cp configs/config.yml configs/config.local.yml
```
### 2. 执行迁移

```bash
make migrate-up
make migrate-status   # 应包含 000019_kuboard_kb_tables
```
### 3. 本地启动

```bash
make dev                         # 后端 :9680
cd frontend && npm run dev       # :5173
```
### 4. 配置集群

在底座"K8s 集群"页登记 kubeconfig 与集群信息；或直接使用已有集群档案。
兼容视图会按集群 UID 读取缓存与实时资源。
### 5. 验证兼容视图

打开用户工作台 → Kuboard 兼容入口：

1. 集群列表可见；
2. 选择集群与命名空间；
3. 资源缓存有数据；
4. 同步任务日志可查看。

## 验证

- `curl -fsS http://localhost:9680/health/live`
- `curl -fsS http://localhost:9680/api/v1/k8s/cluster.kuboard.cn/v4/cluster -H 'Authorization: Bearer <token>'`
- `curl -fsS http://localhost:9680/api/v1/k8s/config.kuboard.cn/v4/kb-schema/self-check -H 'Authorization: Bearer <token>'`
- `make test # 兼容路由与契约测试通过`

## 注意

- `kb_*` 表使用独立迁移；不要手工改 schema 版本表。
- 兼容视图需要有效 kubeconfig；没有集群时只能看到空缓存。
- 首次同步大集群可能耗时，建议先按命名空间灰度。
