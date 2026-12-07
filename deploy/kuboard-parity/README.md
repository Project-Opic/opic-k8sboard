# Kuboard V4 兼容视图部署（HA-INFRA 141）

- 目标域名：`https://k8sboard.opic-dev.ccoe.tech`
- 宿主目录：`/opt/opic/apps/opic-k8sboard`
- 数据库：Pigsty `127.0.0.1:5433/opicdb`，schema `ok8sboard`（迁移版本 18）
- 后端宿主端口 `18091`，前端 `18090`；三节点 Traefik file-provider 统一转发到 141

## 发布步骤

1. 本地：`IMAGE_TAG=<commit>-kbN BUILD_HOST=root@55.32.170.133 IMAGE_NAME=opic-k8sboard make image-push`
2. 前端：`IMAGE_TAG=<commit>-kbN BUILD_HOST=root@55.32.170.133 IMAGE_NAME=opic-k8sboard make frontend-image-push`
3. 141：`cd /opt/opic/apps/opic-k8sboard && sed -i "s/^IMAGE_TAG=.*/IMAGE_TAG=<commit>-kbN/" .env && docker compose up -d`
4. 三节点：把 `traefik/k8sboard.yml` 放到 `/opt/opic/opic-deploy/configs/traefik/dynamic/`（Traefik 自动热加载）

凭据 `.env` 从 133 现网栈复制后改 `DB_SCHEMA/CENTER_CODE/IMAGE_PREFIX/IMAGE_TAG/EVENTBUS_DRIVER/WORKFLOW_DRIVER`；口令不入库。
