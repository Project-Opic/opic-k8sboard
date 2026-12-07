# 参照物锁定：Kuboard V4 → opic-k8sboard 用户工作台

- 方向：Java 21 Spring Boot 3 + Vue 3（闭源镜像） → Go 1.27 Gin + React 19
- 建立日期：2026-12-07
- 立项决策：老板已确认 **全量分阶段 / 行为等价重写 / 141 独立栈新域名**

## 参照实现

| 项 | 值 |
|---|---|
| 安装来源 | https://kuboard.cn/zh/install/quickstart |
| 部署位置 | HA-INFRA 141 `55.32.170.141:/opt/opic/apps/kuboard-v4`，入口 `http://55.32.170.141:8000` |
| 应用镜像 | `swr.cn-east-2.myhuaweicloud.com/kuboard/kuboard:v4` |
| 应用镜像 digest | `sha256:44b8a942d98b450e9199b5b91ce272316242198cd75a4a1462d8135d9cd26995` |
| 数据库镜像 | `swr.cn-east-2.myhuaweicloud.com/kuboard/mariadb:11.3.2-jammy` |
| 数据库 digest | `sha256:9b45d990668fef503fd6d3347cf2db8a9a6375740059fd15596adbe3badb7457` |
| 版本标识 | 登录页 v4.3.7.2；Swagger `info.version` v4.0.0（并存，以 digest 为准） |
| 默认账号 | `admin` / `Kuboard123`（登录密码需 base64 后提交） |
| 参照快照 commit | `fab6e6d100d73c68bd2c14a663929cf12ad8df0a`（本地不可变 git 快照） |
| 锁定文件 | `reference-lock.json`（tree hash `17e92e4bd58a01a2cfb3f6e04a0a386b2c02c34f`） |

> 参照物是**闭源镜像，无源码**。规格源只有三样：容器内 `/v3/api-docs` 的 OpenAPI 3.1.0 文档、
> 登录后 `/api/login.kuboard.cn/v4/login-menu` 的完整菜单树、MariaDB `mariadb-dump --no-data` 的 DDL。
> 浏览器行为（Playwright 实抓）作为第四类证据，见 `01-baseline.md`。

## 实测规模（2026-12-07 08:51 CST）

| 维度 | 数量 |
|---|---|
| OpenAPI paths / operations | 138 / 173（35 个 tag） |
| `kb_*` 数据库表 | 25 |
| 路由节点 / 可见菜单项 / 不同组件 | 259 / 73 / 236 |
| 一级菜单 | 12 |
| 本轮核心闭环范围 | 集群、节点、命名空间、7 类工作负载、Pod、服务/路由、配置字典/密文、事件 |

## 同步策略

- [x] 长期跟随上游：每个交付批次开始前先跑 `reference_lock.py check`。
- [x] 上游 tag `v4` 是浮动标签；**变更以 digest 为准**，digest 变化即视为参照物漂移。
- [x] 漂移后重新抓 `openapi.json` / `login-menu.json` / 数据库 DDL，逐条回审受影响的语料与实现。

## 纪律

> **每次动工前先跑 `reference_lock.py check`。漂移了先决策，再动手。**

漂移后必须完成三件事：

1. 明确本次跟进到哪个 digest；
2. 列出受影响的语义范围（API 字段 / 菜单 / 表结构）；
3. 逐项回审受影响的实现，统一混用之处。

## 漂移记录

| 日期 | 从 | 到 | 影响范围 | 处置 |
|---|---|---|---|---|
| 2026-12-07 | — | `sha256:44b8a942…` | 全量 | 初始锁定 |
