// 自动生成：参照站 kuboard-v4 login-menu 的 73 个可见菜单节点。
export interface KuboardMenuNode { title: string; en: string; path: string; target: string; children?: KuboardMenuNode[] }

export const KUBOARD_MENU_TREE: KuboardMenuNode[] = [
  {
    "title": "首页",
    "en": "Home Page",
    "path": "/home/index",
    "target": "/kuboard/home/index"
  },
  {
    "title": "Agent 变更审批",
    "en": "Agent Change Plans",
    "path": "/agent-change-plans",
    "target": "/kuboard/agent-change-plans"
  },
  {
    "title": "集群管理",
    "en": "Cluster Management",
    "path": "/cluster-management",
    "target": "/kuboard/cluster-management",
    "children": [
      {
        "title": "Kubernetes 集群",
        "en": "Kubernetes Cluster",
        "path": "/cluster/clusters",
        "target": "/kuboard/clusters"
      },
      {
        "title": "节点与运行时",
        "en": "Nodes & Runtime",
        "path": "/k8s/api/nodes",
        "target": "/kuboard/resources/nodes",
        "children": [
          {
            "title": "节点",
            "en": "Nodes",
            "path": "/k8s/api/nodes",
            "target": "/kuboard/resources/nodes"
          }
        ]
      },
      {
        "title": "名称空间",
        "en": "Namespaces",
        "path": "/k8s/api/namespaces",
        "target": "/kuboard/resources/namespaces",
        "children": [
          {
            "title": "名称空间",
            "en": "Namespaces",
            "path": "/k8s/api/namespaces",
            "target": "/kuboard/resources/namespaces"
          },
          {
            "title": "限制范围",
            "en": "Limit Ranges",
            "path": "/k8s/api/limitranges",
            "target": "/kuboard/resources/limitranges"
          },
          {
            "title": "资源配额",
            "en": "Resource Quotas",
            "path": "/k8s/api/resourcequotas",
            "target": "/kuboard/resources/resourcequotas"
          },
          {
            "title": "服务账户",
            "en": "Service Accounts",
            "path": "/k8s/api/serviceaccounts",
            "target": "/kuboard/resources/serviceaccounts"
          }
        ]
      }
    ]
  },
  {
    "title": "工作负载",
    "en": "Workloads",
    "path": "/k8s/workload",
    "target": "/kuboard/k8s/workload",
    "children": [
      {
        "title": "部署",
        "en": "Deployments",
        "path": "/k8s/apps/deployments",
        "target": "/kuboard/resources/deployments"
      },
      {
        "title": "有状态副本集",
        "en": "Stateful Sets",
        "path": "/k8s/apps/statefulsets",
        "target": "/kuboard/resources/statefulsets"
      },
      {
        "title": "自动伸缩",
        "en": "Pod Auto Scalers",
        "path": "/k8s/autoscaling/horizontalpodautoscalers",
        "target": "/kuboard/resources/horizontalpodautoscalers"
      },
      {
        "title": "守护进程集",
        "en": "Daemon Sets",
        "path": "/k8s/apps/daemonsets",
        "target": "/kuboard/resources/daemonsets"
      },
      {
        "title": "任务",
        "en": "Jobs",
        "path": "/k8s/batch/jobs",
        "target": "/kuboard/resources/jobs"
      },
      {
        "title": "定时任务",
        "en": "Cron Jobs",
        "path": "/k8s/batch/cronjobs",
        "target": "/kuboard/resources/cronjobs"
      },
      {
        "title": "容器组",
        "en": "Pods",
        "path": "/k8s/api/pods",
        "target": "/kuboard/resources/pods"
      }
    ]
  },
  {
    "title": "服务与网络",
    "en": "Services & Networking",
    "path": "/k8s/services-networking",
    "target": "/kuboard/k8s/services-networking",
    "children": [
      {
        "title": "服务与路由",
        "en": "Services & Routing",
        "path": "/k8s/services-routing",
        "target": "/kuboard/k8s/services-routing",
        "children": [
          {
            "title": "服务",
            "en": "Services",
            "path": "/k8s/api/services",
            "target": "/kuboard/resources/services"
          },
          {
            "title": "路由",
            "en": "Ingresses",
            "path": "/k8s/networking.k8s.io/ingresses",
            "target": "/kuboard/resources/ingresses"
          },
          {
            "title": "Ingress 类",
            "en": "IngressClasses",
            "path": "/k8s/networking.k8s.io/ingressclasses",
            "target": "/kuboard/resources/ingressclasses"
          }
        ]
      },
      {
        "title": "网关",
        "en": "Gateway API",
        "path": "/k8s/gateway-api",
        "target": "/kuboard/k8s/gateway-api",
        "children": [
          {
            "title": "网关类",
            "en": "GatewayClasses",
            "path": "/k8s/gateway.networking.k8s.io/gatewayclasses",
            "target": "/kuboard/resources/gatewayclasses"
          },
          {
            "title": "网关",
            "en": "Gateways",
            "path": "/k8s/gateway.networking.k8s.io/gateways",
            "target": "/kuboard/resources/gateways"
          },
          {
            "title": "HTTP 路由",
            "en": "HTTP Routes",
            "path": "/k8s/gateway.networking.k8s.io/httproutes",
            "target": "/kuboard/resources/httproutes"
          },
          {
            "title": "TLS 路由",
            "en": "TLS Routes",
            "path": "/k8s/gateway.networking.k8s.io/tlsroutes",
            "target": "/kuboard/resources/tlsroutes"
          },
          {
            "title": "TCP 路由",
            "en": "TCP Routes",
            "path": "/k8s/gateway.networking.k8s.io/tcproutes",
            "target": "/kuboard/resources/tcproutes"
          },
          {
            "title": "UDP 路由",
            "en": "UDP Routes",
            "path": "/k8s/gateway.networking.k8s.io/udproutes",
            "target": "/kuboard/resources/udproutes"
          },
          {
            "title": "gRPC 路由",
            "en": "GRPC Routes",
            "path": "/k8s/gateway.networking.k8s.io/grpcroutes",
            "target": "/kuboard/resources/grpcroutes"
          },
          {
            "title": "跨命名空间引用授权",
            "en": "Reference Grants",
            "path": "/k8s/gateway.networking.k8s.io/referencegrants",
            "target": "/kuboard/resources/referencegrants"
          }
        ]
      },
      {
        "title": "网络策略",
        "en": "Network Policies",
        "path": "/k8s/networking.k8s.io/networkpolicies",
        "target": "/kuboard/resources/networkpolicies"
      }
    ]
  },
  {
    "title": "配置与存储",
    "en": "Config & Storage",
    "path": "/k8s/config-storage",
    "target": "/kuboard/k8s/config-storage",
    "children": [
      {
        "title": "配置中心",
        "en": "Config Center",
        "path": "/k8s/api/config",
        "target": "/kuboard/k8s/api/config",
        "children": [
          {
            "title": "配置字典",
            "en": "Config Maps",
            "path": "/k8s/api/configmaps",
            "target": "/kuboard/resources/configmaps"
          },
          {
            "title": "密文",
            "en": "Secrets",
            "path": "/k8s/api/secrets",
            "target": "/kuboard/resources/secrets"
          }
        ]
      },
      {
        "title": "存 储",
        "en": "Storage",
        "path": "/k8s/storage",
        "target": "/kuboard/k8s/storage",
        "children": [
          {
            "title": "存储类",
            "en": "Storage Classes",
            "path": "/k8s/storage.k8s.io/storageclasses",
            "target": "/kuboard/resources/storageclasses"
          },
          {
            "title": "存储卷",
            "en": "Persistent Volumes",
            "path": "/k8s/api/persistentvolumes",
            "target": "/kuboard/resources/persistentvolumes"
          },
          {
            "title": "存储卷声明",
            "en": "Persistent Volume Claims",
            "path": "/k8s/api/persistentvolumeclaims",
            "target": "/kuboard/resources/persistentvolumeclaims"
          }
        ]
      }
    ]
  },
  {
    "title": "集群资源",
    "en": "Cluster Resources",
    "path": "/k8s/cluster-resources",
    "target": "/kuboard/k8s/cluster-resources",
    "children": [
      {
        "title": "集群 RBAC",
        "en": "Kubernetes RBAC",
        "path": "/k8s/rbac.authorization.k8s.io",
        "target": "/kuboard/k8s/rbac.authorization.k8s.io",
        "children": [
          {
            "title": "角色",
            "en": "Roles",
            "path": "/k8s/rbac.authorization.k8s.io/roles",
            "target": "/kuboard/resources/roles"
          },
          {
            "title": "角色绑定",
            "en": "Role Bindings",
            "path": "/k8s/rbac.authorization.k8s.io/rolebindings",
            "target": "/kuboard/resources/rolebindings"
          },
          {
            "title": "集群角色",
            "en": "Cluster Roles",
            "path": "/k8s/rbac.authorization.k8s.io/clusterroles",
            "target": "/kuboard/resources/clusterroles"
          },
          {
            "title": "集群角色绑定",
            "en": "Cluster Role Bindings",
            "path": "/k8s/rbac.authorization.k8s.io/clusterrolebindings",
            "target": "/kuboard/resources/clusterrolebindings"
          }
        ]
      }
    ]
  },
  {
    "title": "定制资源",
    "en": "Custom Resource",
    "path": "/k8s/apiextensions.k8s.io",
    "target": "/kuboard/k8s/apiextensions.k8s.io",
    "children": [
      {
        "title": "定制资源定义",
        "en": "Custom Resource Definition",
        "path": "/k8s/apiextensions.k8s.io/customresourcedefinitions",
        "target": "/kuboard/resources/customresourcedefinitions"
      }
    ]
  },
  {
    "title": "应用管理",
    "en": "Application Management",
    "path": "/app-management",
    "target": "/kuboard/app-management",
    "children": [
      {
        "title": "Helm Release",
        "en": "Helm Releases",
        "path": "/helm/releases",
        "target": "/kuboard/helm/releases",
        "children": [
          {
            "title": "Release 列表",
            "en": "Release List",
            "path": "/helm/releases/list",
            "target": "/kuboard/helm/releases/list"
          },
          {
            "title": "市场浏览",
            "en": "Browse Charts",
            "path": "/helm/marketplace/list",
            "target": "/kuboard/helm/marketplace/list"
          }
        ]
      },
      {
        "title": "常用操作",
        "en": "Frequent Operations",
        "path": "/cluster",
        "target": "/kuboard/cluster",
        "children": [
          {
            "title": "调整镜像版本",
            "en": "Modify Image Tag",
            "path": "/cluster/modify-version",
            "target": "/kuboard/cluster/modify-version"
          },
          {
            "title": "导入 K8S 对象",
            "en": "Import K8s Objects",
            "path": "/cluster/import",
            "target": "/kuboard/cluster/import"
          },
          {
            "title": "导出 K8S 对象",
            "en": "Export K8s Objects",
            "path": "/cluster/export",
            "target": "/kuboard/cluster/export"
          }
        ]
      }
    ]
  },
  {
    "title": "运维与可观测",
    "en": "Ops & Observability",
    "path": "/ops-observability",
    "target": "/kuboard/ops-observability",
    "children": [
      {
        "title": "资源全景图",
        "en": "Resource Map",
        "path": "/k8s/resource-map",
        "target": "/kuboard/k8s/resource-map"
      },
      {
        "title": "事件",
        "en": "Events",
        "path": "/k8s/api/events",
        "target": "/kuboard/resources/events"
      },
      {
        "title": "操作审计",
        "en": "Audit Log",
        "path": "/audit/event",
        "target": "/kuboard/audit/event"
      },
      {
        "title": "审计策略",
        "en": "Audit Policy",
        "path": "/audit/policy",
        "target": "/kuboard/audit/policy"
      }
    ]
  },
  {
    "title": "系统管理",
    "en": "System Administration",
    "path": "/system-management",
    "target": "/kuboard/system-management",
    "children": [
      {
        "title": "用户与权限",
        "en": "Users and Roles",
        "path": "/auth",
        "target": "/kuboard/auth",
        "children": [
          {
            "title": "用户",
            "en": "Users",
            "path": "/auth/users",
            "target": "/kuboard/auth/users"
          },
          {
            "title": "用户组",
            "en": "Groups",
            "path": "/auth/groups",
            "target": "/kuboard/auth/groups"
          },
          {
            "title": "角色",
            "en": "Roles",
            "path": "/auth/roles",
            "target": "/kuboard/auth/roles"
          }
        ]
      },
      {
        "title": "设置",
        "en": "Settings",
        "path": "/config",
        "target": "/kuboard/config",
        "children": [
          {
            "title": "系统设置",
            "en": "System Settings",
            "path": "/config/systemconfigs",
            "target": "/kuboard/config/systemconfigs"
          },
          {
            "title": "授权文件",
            "en": "License",
            "path": "/config/license",
            "target": "/kuboard/config/license"
          },
          {
            "title": "平台健康诊断",
            "en": "Platform Health",
            "path": "/config/health",
            "target": "/kuboard/config/health"
          },
          {
            "title": "配置备份",
            "en": "Configuration Backup",
            "path": "/config/backup",
            "target": "/kuboard/config/backup"
          }
        ]
      }
    ]
  }
]

export const KUBOARD_ROUTE_LABELS: Record<string, string> = {
  "/kuboard/home/index": "首页",
  "/kuboard/agent-change-plans": "Agent 变更审批",
  "/kuboard/clusters": "Kubernetes 集群",
  "/kuboard/resources/nodes": "节点",
  "/kuboard/resources/namespaces": "名称空间",
  "/kuboard/resources/limitranges": "限制范围",
  "/kuboard/resources/resourcequotas": "资源配额",
  "/kuboard/resources/serviceaccounts": "服务账户",
  "/kuboard/resources/deployments": "部署",
  "/kuboard/resources/statefulsets": "有状态副本集",
  "/kuboard/resources/horizontalpodautoscalers": "自动伸缩",
  "/kuboard/resources/daemonsets": "守护进程集",
  "/kuboard/resources/jobs": "任务",
  "/kuboard/resources/cronjobs": "定时任务",
  "/kuboard/resources/pods": "容器组",
  "/kuboard/resources/services": "服务",
  "/kuboard/resources/ingresses": "路由",
  "/kuboard/resources/ingressclasses": "Ingress 类",
  "/kuboard/resources/gatewayclasses": "网关类",
  "/kuboard/resources/gateways": "网关",
  "/kuboard/resources/httproutes": "HTTP 路由",
  "/kuboard/resources/tlsroutes": "TLS 路由",
  "/kuboard/resources/tcproutes": "TCP 路由",
  "/kuboard/resources/udproutes": "UDP 路由",
  "/kuboard/resources/grpcroutes": "gRPC 路由",
  "/kuboard/resources/referencegrants": "跨命名空间引用授权",
  "/kuboard/resources/networkpolicies": "网络策略",
  "/kuboard/resources/configmaps": "配置字典",
  "/kuboard/resources/secrets": "密文",
  "/kuboard/resources/storageclasses": "存储类",
  "/kuboard/resources/persistentvolumes": "存储卷",
  "/kuboard/resources/persistentvolumeclaims": "存储卷声明",
  "/kuboard/resources/roles": "角色",
  "/kuboard/resources/rolebindings": "角色绑定",
  "/kuboard/resources/clusterroles": "集群角色",
  "/kuboard/resources/clusterrolebindings": "集群角色绑定",
  "/kuboard/resources/customresourcedefinitions": "定制资源定义",
  "/kuboard/helm/releases/list": "Release 列表",
  "/kuboard/helm/marketplace/list": "市场浏览",
  "/kuboard/cluster/modify-version": "调整镜像版本",
  "/kuboard/cluster/import": "导入 K8S 对象",
  "/kuboard/cluster/export": "导出 K8S 对象",
  "/kuboard/k8s/resource-map": "资源全景图",
  "/kuboard/resources/events": "事件",
  "/kuboard/audit/event": "操作审计",
  "/kuboard/audit/policy": "审计策略",
  "/kuboard/auth/users": "用户",
  "/kuboard/auth/groups": "用户组",
  "/kuboard/auth/roles": "角色",
  "/kuboard/config/systemconfigs": "系统设置",
  "/kuboard/config/license": "授权文件",
  "/kuboard/config/health": "平台健康诊断",
  "/kuboard/config/backup": "配置备份"
}
