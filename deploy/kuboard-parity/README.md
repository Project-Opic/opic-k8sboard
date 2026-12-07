# Kuboard V4 兼容视图部署（HA-INFRA 141）

- 目标域名：`https://k8sboard.opic-dev.ccoe.tech`
- 宿主目录：`/opt/opic/apps/opic-k8sboard`
- 数据库：Pigsty `127.0.0.1:5433/opicdb`，schema `ok8sboard`（迁移版本 19：新增 25 张 `kb_*` 表）
- 后端宿主端口 `18091`，前端 `18090`；三节点 Traefik file-provider 统一转发到 141

## 发布步骤

1. 本地：`IMAGE_TAG=<commit>-kbN BUILD_HOST=root@55.32.170.133 IMAGE_NAME=opic-k8sboard make image-push`
2. 前端：`IMAGE_TAG=<commit>-kbN BUILD_HOST=root@55.32.170.133 IMAGE_NAME=opic-k8sboard make frontend-image-push`
3. 141：`cd /opt/opic/apps/opic-k8sboard && sed -i "s/^IMAGE_TAG=.*/IMAGE_TAG=<commit>-kbN/" .env && docker compose up -d`
4. 三节点：把 `traefik/k8sboard.yml` 放到 `/opt/opic/opic-deploy/configs/traefik/dynamic/`（Traefik 自动热加载）

凭据 `.env` 从 133 现网栈复制后改 `DB_SCHEMA/CENTER_CODE/IMAGE_PREFIX/IMAGE_TAG/EVENTBUS_DRIVER/WORKFLOW_DRIVER`；口令不入库。

## 第三轮：三缺口关闭后的部署要点

- 迁移 `000019_kuboard_kb_tables.sql` 随后端启动由 goose 自动执行（25 张 `kb_*` 表）。
- 可选开启缓存后台同步：后端容器环境变量 `KUBOARD_CACHE_SYNC=true`（默认关闭，5 分钟一轮写入 `kb_cluster_sync_data`）。
- 新增根级路由需 Traefik 放行：`/k8s-api/**`、`/k8s-upload/**`、`/k8s-download/**` 已由同一 `Host(k8sboard.opic-dev.ccoe.tech)` 规则转发到 18091，无额外端口。
- 透明代理与文件传输的写方法沿用 `system:k8s:manage` 权限码；`Cached` 开关走 `/api/v1/kuboard/resources/:resource?cached=true`。
