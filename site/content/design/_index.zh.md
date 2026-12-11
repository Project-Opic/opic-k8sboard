---
title: 设计
linkTitle: 设计
weight: 20
description: >-
  架构决策记录（ADR）：关键取舍、边界与被否决方案。
---

架构决策记录（Architecture Decision Record）记录"为什么这样做"，与代码同等重要。

{{< cards >}}
{{< card link="/design/adr-001/" title="ADR-001">}}用只读兼容视图复用底座身份与治理，避免双套系统。{{< /card >}}
{{< card link="/design/adr-002/" title="ADR-002">}}用 kb_* 表承载缓存与同步状态，避免每次页面刷新打 K8s。{{< /card >}}
{{< card link="/design/adr-003/" title="ADR-003">}}Agent 可以生成与审阅计划，但不能绕过审批直接改集群。{{< /card >}}
{{< /cards >}}
