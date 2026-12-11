# AGENTS.md — OPIC K8sBoard 工作记忆索引（Agent 开工先读本文件）

> 本文件是工作记忆的**索引层**（第二层）。原始记录见 `docs/sessions/`（编年体，只增不改）。
> 维护规则见站点 [工作记忆规范](https://project-opic.github.io/opic-k8sboard/contribute/session-log/)。

## 项目一句话

opic-k8sboard 是 OPIC 技术底座的 Kuboard V4 兼容分支：不换底座，补齐 Kuboard 风格的集群视图、缓存同步与只读契约，让原有使用习惯平滑迁移。

## 必读顺序（新会话开工前）

1. 本文件（索引）
2. 相关 ADR：`site/content/design/adr-00*/`
3. 相关 SPEC/DESIGN：`docs/specs/`
4. 手册：`site/content/docs/`（架构、快速开始、部署、运维、参考）

## 当前状态（2026-12-11 更新）

- ✅ 阿里云 opic-infra 已部署并纳管 `ali3fs`：18/18 用例通过，`docs/test-reports/2026-12-11-aliyun-ali3fs/report.md`
- ✅ 文档站上线（OINK 主题，GitHub Pages）：https://project-opic.github.io/opic-k8sboard/
- ✅ 浏览器回归 17/17 通过（含卡片点击与全站链接巡检）：`docs/test-reports/2026-12-11-site/report.md`
- ✅ SDD 流程生效：SPEC 模板、active 队列、Session Log、AGENTS.md 索引
- ✅ 25 张 kb_* 表、Kuboard V4 只读视图、缓存同步日志与 MCP 变更计划可用

## 关键取舍速查

| 主题 | 结论 | 出处 |
|---|---|---|
| 兼容策略 | 行为等价视图 + 独立 kb_* schema，不复制 Kuboard 后端 | ADR-001 |
| 缓存模型 | 资源缓存落库，按集群/命名空间选择与同步任务刷新 | ADR-002 |
| 变更入口 | MCP 变更计划只读展示，执行仍走底座治理链路 | ADR-003 |

## 已否决方案（勿重复提议）

- 直接部署 Kuboard 后端并双写两套权限（权限与审计口径分裂）
- 把 kb_* 表并入库底座业务 schema（迁移与回滚互相牵连）
- 为兼容视图复制一套 K8s 客户端（与底座 K8s 域重复维护）
- 让 MCP 变更计划直接执行写操作（绕过审批与审计）
- 用定时全量同步替代增量与按需刷新（大集群成本不可控）

## 下一步方向（按优先级）

1. Kuboard V4 更多页面模块的只读兼容覆盖
2. 资源缓存增量同步与失效策略调优
3. MCP 变更计划与底座审批流的联动

## 会话索引

| 日期 | 主题 | 记录 |
|---|---|---|
| 2026-12-11 | 文档站上线 + SDD 流程建立 | `docs/sessions/2026-12-11-docs-bootstrap.md` |
| 2026-12-11 | 栏目卡片链接 404 排查与修复（OINK v1.7.0 尾斜杠根路径） | `docs/sessions/2026-12-11-card-links-fix.md` |
| 2026-12-11 | 阿里云 opic-infra 部署 + ali3fs 纳管 + 18 用例全功能 E2E 全绿（SPEC-0002 修复 3 处资源缺陷） | `docs/sessions/2026-12-11-aliyun-deploy-ali3fs-e2e.md` |
