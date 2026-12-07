# Kuboard V4 参照物快照（闭源镜像）

- 安装来源：https://kuboard.cn/zh/install/quickstart
- 部署位置：HA-INFRA 141 (55.32.170.141)，`/opt/opic/apps/kuboard-v4`，浏览器入口 `http://55.32.170.141:8000`
- 应用镜像：`swr.cn-east-2.myhuaweicloud.com/kuboard/kuboard:v4`
  - digest：`sha256:44b8a942d98b450e9199b5b91ce272316242198cd75a4a1462d8135d9cd26995`
  - image id：`958d7c9e9560`
- 数据库镜像：`swr.cn-east-2.myhuaweicloud.com/kuboard/mariadb:11.3.2-jammy`
  - digest：`sha256:9b45d990668fef503fd6d3347cf2db8a9a6375740059fd15596adbe3badb7457`
- 快照时间：2026-12-07 08:51 CST
- 规格来源：容器内 `/v3/api-docs`（OpenAPI 3.1.0, Kuboard V4 v4.0.0）、`/api/login.kuboard.cn/v4/login-menu`、MariaDB `mariadb-dump --no-data`
- 规模：138 paths / 173 operations / 35 tags；25 张 `kb_*` 表；259 路由节点 / 73 可见菜单项 / 236 组件

本目录是参照物的不可变快照，作为 `reference_lock.py` 的锁定对象。上游镜像 tag 变化时重新取快照并比对。
