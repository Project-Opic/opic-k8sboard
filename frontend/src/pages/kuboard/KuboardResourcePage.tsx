import { useCallback, useEffect, useMemo, useState } from 'react'
import { Button, Card, Input, Modal, Select, Space, Table, Tag, Tooltip, message } from 'antd'
import { SearchOutlined, ReloadOutlined, DownloadOutlined, ExpandOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { kuboardApi, type KuboardResourceRow } from '../../api/kuboard'

export interface KuboardPageConfig {
  resource: string
  title: string
  namespaced: boolean
}

/** 表头逐字取自 kuboard-v4 浏览器实抓；key 对应后端 kuboard.go 的行字段。 */
const COLUMN_FIELDS: Record<string, keyof KuboardResourceRow> = {
  Name: 'name', Cluster: 'cluster', Namespace: 'namespace', Roles: 'summary',
  Status: 'status', Scheduling: 'summary', Version: 'version', 'Internal IP': 'internal_ip',
  Ready: 'ready', Phase: 'status', Restarts: 'summary', Strategy: 'summary',
  Type: 'type', 'Cluster IP': 'summary', Ports: 'summary',
  'Ingress Address': 'ingress_address', 'Paths → Backend': 'ingress_backend',
  'Default Storage Class': 'summary', Provisioner: 'summary', 'Reclaim Policy': 'summary',
  Capacity: 'summary', 'Storage Class': 'summary', 'Bound to PVC': 'bound_to_pvc',
  'Data Entries': 'summary', Immutable: 'summary', Binary: 'summary', Size: 'summary',
  'Target Object': 'summary', Reason: 'reason', Count: 'count', 'Is Alive': 'status',
  'Dead Time': 'creation_timestamp', Reference: 'summary', Replicas: 'ready',
  Completions: 'summary', Duration: 'status', Schedule: 'summary', 'Active Jobs': 'count',
  'Last Schedule': 'last_schedule', Rules: 'rules', Scope: 'summary',
  'API Group': 'api_group', Kind: 'kind', 'Creation Time': 'creation_timestamp',
  'Image Pull Secrets': 'image_pull_secrets', 'Automount Token': 'automount_token',
  'Default Class': 'default_class', Controller: 'controller', Description: 'description',
  'Pod Selector': 'pod_selector', 'Ingress Rules': 'ingress_rules', 'Egress Rules': 'egress_rules',
  'Bound Role': 'bound_role', 'Resource Scope': 'resource_scope',
  'Gateway Class': 'gateway_class', Listeners: 'listeners', Addresses: 'addresses',
  Hostnames: 'hostnames', 'Parent Refs': 'parent_refs', From: 'from', To: 'to',
  'Image Tag': 'image_tag', 'Creation Timestamp': 'creation_timestamp',
}

/** YAML apply 目标路径：与后端 kuboardResources 定义一致（%s 为命名空间占位）。 */
const RESOURCE_API_PATHS: Record<string, { path: string; namespaced: boolean }> = {
  nodes: { path: '/api/v1/nodes', namespaced: false },
  namespaces: { path: '/api/v1/namespaces', namespaced: false },
  deployments: { path: '/apis/apps/v1/namespaces/%s/deployments', namespaced: true },
  statefulsets: { path: '/apis/apps/v1/namespaces/%s/statefulsets', namespaced: true },
  daemonsets: { path: '/apis/apps/v1/namespaces/%s/daemonsets', namespaced: true },
  pods: { path: '/api/v1/namespaces/%s/pods', namespaced: true },
  services: { path: '/api/v1/namespaces/%s/services', namespaced: true },
  configmaps: { path: '/api/v1/namespaces/%s/configmaps', namespaced: true },
  secrets: { path: '/api/v1/namespaces/%s/secrets', namespaced: true },
  ingresses: { path: '/apis/networking.k8s.io/v1/namespaces/%s/ingresses', namespaced: true },
}

const statusColor = (value: string): string => {
  const s = (value || '').toLowerCase()
  if (['ready', 'running', 'active', 'bound', 'complete', 'success', 'healthy'].includes(s)) return 'green'
  if (['notready', 'failed', 'error', 'warning', 'crashloopbackoff', 'terminating'].includes(s)) return 'red'
  if (['pending', 'updating', 'unknown', 'importing'].includes(s)) return 'orange'
  return 'default'
}

const cellText = (value: unknown): string => {
  if (value === undefined || value === null || value === '') return '—'
  if (Array.isArray(value)) return value.join(', ')
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}

export default function KuboardResourcePage({ config }: { config: KuboardPageConfig }) {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [namespaces, setNamespaces] = useState<string[]>([])
  const [scope, setScope] = useState<'multi' | 'single'>('multi')
  const [cached, setCached] = useState(false)
  const [expanded, setExpanded] = useState(false)
  const [namespace, setNamespace] = useState<string | undefined>()
  const [keyword, setKeyword] = useState('')
  const [query, setQuery] = useState({ q: '', namespace: undefined as string | undefined })
  const [page, setPage] = useState(1)
  const [rows, setRows] = useState<KuboardResourceRow[]>([])
  const [columns, setColumns] = useState<string[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [detail, setDetail] = useState<Record<string, unknown> | null>(null)
  const [editor, setEditor] = useState<{ row: KuboardResourceRow; text: string } | null>(null)
  const [yamlEditor, setYamlEditor] = useState<{ text: string } | null>(null)

  useEffect(() => {
    clusterApi.list({ page: 1, size: 200 }).then((res) => {
      const list = res?.list || []
      setClusters(list)
      if (list.length && !cluster) setCluster(list[0].id)
    }).catch(() => message.error('集群列表加载失败'))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    if (!cluster) { setNamespaces([]); return }
    kuboardApi.namespaceOptions(cluster).then((res) => setNamespaces(res?.namespaces || [])).catch(() => setNamespaces([]))
  }, [cluster])

  const load = useCallback(async () => {
    if (!cluster) { setRows([]); setTotal(0); return }
    setLoading(true)
    try {
      const res = await kuboardApi.resources(config.resource, {
        cluster, namespace: query.namespace, q: query.q, page, cached,
      })
      setRows(res?.items || [])
      setColumns(res?.columns || [])
      setTotal(res?.total || 0)
    } catch {
      setRows([]); setTotal(0)
    } finally {
      setLoading(false)
    }
  }, [cluster, config.resource, page, query, cached])

  useEffect(() => { void load() }, [load])

  const openDetail = async (row: KuboardResourceRow) => {
    try {
      const obj = await kuboardApi.item(config.resource, { cluster, namespace: row.namespace || undefined, name: row.name })
      setDetail(obj)
    } catch {
      message.error('详情加载失败')
    }
  }

  const openEditor = async (row: KuboardResourceRow) => {
    try {
      const obj = await kuboardApi.item(config.resource, { cluster, namespace: row.namespace || undefined, name: row.name })
      setEditor({ row, text: JSON.stringify(obj, null, 2) })
    } catch {
      message.error('对象加载失败')
    }
  }

  const saveEditor = async () => {
    if (!editor) return
    try {
      const patch = JSON.parse(editor.text) as Record<string, unknown>
      await kuboardApi.patch(config.resource, {
        cluster, namespace: editor.row.namespace || undefined, name: editor.row.name, patch,
      })
      message.success('资源已更新')
      setEditor(null)
      void load()
    } catch {
      message.error('保存失败：请检查 JSON 或权限')
    }
  }

  const saveYaml = async () => {
    if (!yamlEditor || !cluster) return
    // 从 YAML 首行解析 kind/apiVersion 至少需要目标路径；用当前资源路径作为默认。
    const def = RESOURCE_API_PATHS[config.resource]
    if (!def) { message.error('该资源暂不支持 YAML apply'); return }
    const ns = namespace || 'default'
    const apiPath = def.namespaced ? `${def.path.replace('%s', ns)}` : def.path
    try {
      await kuboardApi.proxyApply(cluster, apiPath, yamlEditor.text)
      message.success('YAML 已应用')
      setYamlEditor(null)
      void load()
    } catch {
      message.error('应用失败：请检查 YAML 或权限')
    }
  }

  const tableColumns = useMemo<ColumnsType<KuboardResourceRow>>(() => {
    const fields = columns.length ? columns : ['Name', 'Cluster', 'Namespace', 'Status', 'Creation Time', 'Operation']
    return fields.map((label) => {
      if (label === 'Operation') {
        return {
          title: 'Operation', key: 'operation', width: 160,
          render: (_: unknown, row: KuboardResourceRow) => (
            <Space size={4}>
              <Button type="link" size="small" onClick={() => void openDetail(row)}>Details</Button>
              <Button type="link" size="small" onClick={() => void openEditor(row)}>Edit</Button>
            </Space>
          ),
        }
      }
      const field = COLUMN_FIELDS[label] || 'name'
      return {
        title: label,
        dataIndex: field,
        key: label,
        ellipsis: true,
        render: (value: unknown, row: KuboardResourceRow) => {
          if (label === 'Status' || label === 'Phase') {
            return <Tag color={statusColor(String(value ?? ''))}>{cellText(value)}</Tag>
          }
          if (label === 'Cluster') {
            return <span>{clusters.find((c) => c.id === row.cluster)?.name || row.cluster}</span>
          }
          return <span>{cellText(value)}</span>
        },
      }
    })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [clusters, columns])

  const exportCsv = () => {
    if (!rows.length) { message.info('当前页没有可导出的数据'); return }
    const headers = columns.filter((c) => c !== 'Operation')
    const lines = [headers.join(','), ...rows.map((row) =>
      headers.map((h) => JSON.stringify(cellText(row[COLUMN_FIELDS[h] || 'name']))).join(',')),
    ]
    const blob = new Blob([lines.join('\n')], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${config.resource}.csv`
    a.click()
    URL.revokeObjectURL(url)
  }

  return (
    <>
      <div className="k8s-ux">
        <Card
          title={<span>{config.title}</span>}
          extra={<Space>
            <Tooltip title={cached ? '当前读取 kb_cluster_sync_data 持久化缓存（后台 watch/polling 同步）' : '直连 K8s API；开启 Cached 读取持久化缓存'}>
              <Button size="small" type={cached ? 'primary' : 'default'} onClick={() => setCached(!cached)}>Cached</Button>
            </Tooltip>
            <Tooltip title="以 YAML 原文透传到 K8s API（application/yaml）">
              <Button size="small" onClick={() => setYamlEditor({ text: '' })}>YAML</Button>
            </Tooltip>
            <Button size="small" type={scope === 'multi' ? 'primary' : 'default'} onClick={() => { setScope('multi'); setQuery((q) => ({ ...q, namespace: undefined })); setPage(1) }}>Multi-scope</Button>
            <Button size="small" type={scope === 'single' ? 'primary' : 'default'} onClick={() => setScope('single')}>Single scope</Button>
          </Space>}
        >
          <Space wrap style={{ marginBottom: 16 }}>
            <Select
              style={{ width: 200 }}
              placeholder="选择集群"
              value={cluster}
              onChange={(v) => { setCluster(v); setPage(1) }}
              options={clusters.map((c) => ({ label: c.name, value: c.id }))}
            />
            {config.namespaced && scope === 'single' && (
              <Select
                allowClear
                style={{ width: 200 }}
                placeholder="选择名称空间"
                value={namespace}
                onChange={(v) => { setNamespace(v); setQuery((q) => ({ ...q, namespace: v })); setPage(1) }}
                options={namespaces.map((ns) => ({ label: ns, value: ns }))}
              />
            )}
            <Input
              allowClear
              style={{ width: 240 }}
              prefix={<SearchOutlined />}
              placeholder="Search"
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              onPressEnter={() => { setQuery((q) => ({ ...q, q: keyword })); setPage(1) }}
            />
            <Button icon={<SearchOutlined />} onClick={() => { setQuery((q) => ({ ...q, q: keyword })); setPage(1) }}>Search</Button>
            <Button icon={<ReloadOutlined />} onClick={() => { setKeyword(''); setQuery({ q: '', namespace: undefined }); setPage(1); void load() }}>Reset</Button>
            <Button icon={<ExpandOutlined />} onClick={() => setExpanded(!expanded)}>Expand</Button>
            <Button icon={<DownloadOutlined />} onClick={exportCsv}>Export CSV</Button>
          </Space>
          <Table
            rowKey={(row) => `${row.cluster}-${row.namespace}-${row.name}`}
            columns={tableColumns}
            dataSource={rows}
            loading={loading}
            size={expanded ? 'large' : 'middle'}
            scroll={expanded ? { x: 'max-content' } : undefined}
            pagination={{
              current: page, pageSize: 10, total,
              onChange: (p) => setPage(p),
              showTotal: (t) => `共 ${t} 项`,
            }}
            locale={{ emptyText: clusters.length === 0 ? '暂无可访问的集群，请先在集群接入中导入' : '暂无数据' }}
          />
        </Card>
      </div>
      <Modal title="对象详情" open={!!detail} onCancel={() => setDetail(null)} footer={null} width={860}>
        <pre style={{ maxHeight: 560, overflow: 'auto', fontSize: 12 }}>{JSON.stringify(detail || {}, null, 2)}</pre>
      </Modal>
      <Modal title={`编辑 ${editor?.row.name || ''}`} open={!!editor} onOk={() => void saveEditor()} onCancel={() => setEditor(null)} width={860}>
        <Input.TextArea rows={22} value={editor?.text || ''} onChange={(e) => setEditor(editor ? { ...editor, text: e.target.value } : null)} />
      </Modal>
      <Modal title={`以 YAML 创建 / 应用（${config.resource}）`} open={!!yamlEditor} onOk={() => void saveYaml()} onCancel={() => setYamlEditor(null)} width={860}>
        <Input.TextArea
          rows={22}
          placeholder={'apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: example\n  namespace: default\ndata:\n  key: value'}
          value={yamlEditor?.text || ''}
          onChange={(e) => setYamlEditor(yamlEditor ? { ...yamlEditor, text: e.target.value } : { text: e.target.value })}
        />
        <p style={{ fontSize: 12, color: '#888', marginTop: 8 }}>
          原文经 /k8s-api/&#123;clusterId&#125;/** 透明代理提交，Content-Type 为 application/yaml；目标路径由当前资源与所选命名空间决定。
        </p>
      </Modal>
    </>
  )
}
