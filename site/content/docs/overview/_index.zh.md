---
title: 项目定位
linkTitle: 定位
weight: 1
description: OPIC K8sBoard 是什么、解决什么问题、与 Kuboard 和技术底座的关系。
---

## 一句话

**opic-k8sboard 是 OPIC 技术底座的 Kuboard V4 兼容分支**：在保留
`opic-techbase` 账号、权限、审计与 K8s 域的基础上，提供 Kuboard 风格的集群视图、
命名空间选择、资源缓存与 MCP 变更计划，并用 25 张 `kb_*` 表承载兼容 schema。

## 它解决什么问题

现场已经习惯 Kuboard 的集群面板，但直接再部署一套 Kuboard 会带来：

- 两套账号与权限，人员离转岗要改两处；
- 两套审计，出问题无法统一追溯；
- 两套 K8s 客户端与凭据，升级与排障成本翻倍；
- 数据口径不一致，面板之间互相"打架"。

本仓库的策略是**兼容视图、统一底座**：界面与只读契约尽量对齐 Kuboard V4，
身份、权限、审计和 K8s 访问仍然只有一套。

## 核心能力

| 能力 | 说明 |
|---|---|
| 集群视图 | `/cluster.kuboard.cn/v4/cluster` 集群列表与概览 |
| 集群/命名空间选择 | `select-cluster`、`select-namespace` 会话式选择 |
| 资源缓存 | `cache-resources` 按集群/命名空间返回缓存资源 |
| 缓存状态 | `cache-status`、`cache-data-count` 展示同步进度与数据量 |
| 同步任务日志 | `sync-task-logs` 查看缓存同步任务 |
| 全量重同步 | `restart-full-sync` 触发受控重建 |
| schema 自检 | `kb-schema/self-check` 校验 25 张表与列 |
| MCP 变更计划 | `change-plans` 只读列表与详情，执行仍走底座治理 |

## 与 Kuboard 的关系

| 维度 | Kuboard V4 | 本仓库 |
|---|---|---|
| 前端习惯 | 集群/命名空间面板 | 兼容视图，菜单与路径对齐 |
| 数据模型 | MariaDB DDL | 25 张 `kb_*` 表，PG 方言移植 |
| 身份 | Kuboard 自带账号 | 复用底座 JWT/RBAC |
| 审计 | Kuboard 审计 | 复用底座审计，写操作留痕 |
| 写操作 | Kuboard 直接执行 | 回到底座 K8s 域与审批链路 |

## 与底座的关系

- 本仓库是 `opic-techbase` 的分支，保留 204 个既有业务端点与 A 层回归基线；
- 新增 `kb_*` 兼容 schema 与只读视图，不改写底座统一信封；
- K8s 访问复用底座的 kubeconfig/mTLS 与权限模型；
- 前端在用户工作台增加 Kuboard 兼容入口。

## 边界

- 不做 Kuboard 后端逐行复刻：只覆盖现场高频的只读视图与受控动作。
- 不复制 Kuboard 的身份与审计：统一走底座。
- 不承诺 100% 像素级一致：优先行为与数据口径一致。
- 变更计划是"展示与审批入口"，不是新的执行引擎。
