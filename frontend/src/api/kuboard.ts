import { http, rawHttp } from './request'

/** Kuboard V4 兼容视图的资源行；字段名对齐参照站表格列语义。 */
export interface KuboardResourceRow {
  name: string
  namespace: string
  cluster: number
  uid: string
  api_version: string
  kind: string
  creation_timestamp: string
  status: string
  summary: string
  labels: Record<string, string>
  resource: string
  ready?: string
  internal_ip?: string
  version?: string
  ingress_address?: string
  ingress_backend?: string
  bound_to_pvc?: string
  reason?: string
  count?: number
  type?: string
  last_schedule?: string
  rules?: number
  api_group?: string
  [key: string]: unknown
}

export interface KuboardResourceResult {
  items: KuboardResourceRow[]
  total: number
  page: number
  pageSize: number
  resource: string
  apiGroup: string
  columns: string[]
}

/** 本轮移植的核心资源种类；顺序与 Kuboard V4 可见菜单一致。 */
export const KUBOARD_RESOURCES = [
  { key: 'nodes', label: '节点', group: '集群管理' },
  { key: 'namespaces', label: '名称空间', group: '集群管理' },
  { key: 'limitranges', label: '限制范围', group: '集群管理' },
  { key: 'resourcequotas', label: '资源配额', group: '集群管理' },
  { key: 'serviceaccounts', label: '服务账户', group: '集群管理' },
  { key: 'deployments', label: '部署', group: '工作负载' },
  { key: 'statefulsets', label: '有状态副本集', group: '工作负载' },
  { key: 'horizontalpodautoscalers', label: '自动伸缩', group: '工作负载' },
  { key: 'daemonsets', label: '守护进程集', group: '工作负载' },
  { key: 'jobs', label: '任务', group: '工作负载' },
  { key: 'cronjobs', label: '定时任务', group: '工作负载' },
  { key: 'pods', label: '容器组', group: '工作负载' },
  { key: 'services', label: '服务', group: '服务与网络' },
  { key: 'ingresses', label: '路由', group: '服务与网络' },
  { key: 'ingressclasses', label: 'Ingress 类', group: '服务与网络' },
  { key: 'networkpolicies', label: '网络策略', group: '服务与网络' },
  { key: 'gatewayclasses', label: '网关类', group: '服务与网络' },
  { key: 'gateways', label: '网关', group: '服务与网络' },
  { key: 'httproutes', label: 'HTTP 路由', group: '服务与网络' },
  { key: 'tlsroutes', label: 'TLS 路由', group: '服务与网络' },
  { key: 'tcproutes', label: 'TCP 路由', group: '服务与网络' },
  { key: 'udproutes', label: 'UDP 路由', group: '服务与网络' },
  { key: 'grpcroutes', label: 'gRPC 路由', group: '服务与网络' },
  { key: 'referencegrants', label: '跨命名空间引用授权', group: '服务与网络' },
  { key: 'configmaps', label: '配置字典', group: '配置与存储' },
  { key: 'secrets', label: '密文', group: '配置与存储' },
  { key: 'storageclasses', label: '存储类', group: '配置与存储' },
  { key: 'persistentvolumes', label: '存储卷', group: '配置与存储' },
  { key: 'persistentvolumeclaims', label: '存储卷声明', group: '配置与存储' },
  { key: 'roles', label: '角色', group: '集群资源' },
  { key: 'rolebindings', label: '角色绑定', group: '集群资源' },
  { key: 'clusterroles', label: '集群角色', group: '集群资源' },
  { key: 'clusterrolebindings', label: '集群角色绑定', group: '集群资源' },
  { key: 'customresourcedefinitions', label: '定制资源定义', group: '定制资源' },
  { key: 'events', label: '事件', group: '运维与可观测' },
] as const

export const kuboardApi = {
  resources(resource: string, params: { cluster?: number; namespace?: string; q?: string; page?: number; cached?: boolean }) {
    return http.get<KuboardResourceResult>(`/api/v1/kuboard/resources/${resource}`, params)
  },
  namespaceOptions(cluster?: number) {
    return http.get<{ namespaces: string[] }>('/api/v1/k8s/resources/namespace-options', { cluster })
  },
  item(resource: string, params: { cluster?: number; namespace?: string; name: string }) {
    return http.get<Record<string, unknown>>(`/api/v1/kuboard/resources/${resource}/item`, params)
  },
  patch(resource: string, data: { cluster?: number; namespace?: string; name: string; patch: Record<string, unknown> }) {
    return http.put<Record<string, unknown>>(`/api/v1/kuboard/resources/${resource}/item`, data)
  },

  // ---- Kuboard V4 透明代理（差异 C003）：YAML apply / 原始对象读写 ----
  /** 读取任意 K8s API 路径（原样返回 K8s 对象或列表）。 */
  proxyGet(cluster: number | undefined, apiPath: string, params?: Record<string, string | number | boolean | undefined>) {
    return rawHttp.request<unknown>({
      url: `/k8s-api/${cluster ?? 0}${apiPath}`,
      method: 'GET',
      params,
    })
  },
  /** 以 YAML/JSON 原文创建或更新资源（application/yaml 由 K8s API Server 解码）。 */
  proxyApply(cluster: number | undefined, apiPath: string, yaml: string, method: 'POST' | 'PUT' | 'PATCH' = 'POST') {
    return rawHttp.request<unknown>({
      url: `/k8s-api/${cluster ?? 0}${apiPath}`,
      method,
      data: yaml,
      headers: { 'Content-Type': 'application/yaml; charset=utf-8' },
    })
  },

  // ---- 持久化缓存（差异 T002）：兼容口是 code/data/timestamp 包封，用裸实例取 data ----
  cacheStatus(cluster?: number) {
    return rawHttp.request<{ code: number; data: { cachedRows: number; items: Array<Record<string, unknown>> } }>({
      url: '/api/cluster.kuboard.cn/v4/cluster-cache/cache-status',
      method: 'GET', params: { clusterId: cluster },
    })
  },
  restartFullSync(cluster: number) {
    return rawHttp.request<{ code: number; data: { cachedRows: number; failed: number } }>({
      url: `/api/cluster.kuboard.cn/v4/cluster/${cluster}/restart-full-sync`,
      method: 'POST', data: {},
    })
  },
}
