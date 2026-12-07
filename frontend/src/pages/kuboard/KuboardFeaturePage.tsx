import { useCallback, useEffect, useMemo, useState } from 'react'
import { Button, Card, Input, Modal, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { kuboardApi, type KuboardResourceRow } from '../../api/kuboard'
import { governanceApi, type HelmRelease, type AuditRow, type NamespacePolicy } from '../../api/k8s/governance'
import { deploymentApi, type Deployment } from '../../api/k8s/deployment'
import { resourceApi } from '../../api/k8s/resource'
import { userApi, roleApi, type SysUser, type SysRole } from '../../api/system'
import { adminConsoleApi } from '../../api/adminconsole'

export type KuboardFeatureKind =
  | 'home' | 'agent-plans' | 'helm-list' | 'helm-market'
  | 'modify-version' | 'import' | 'export' | 'resource-map'
  | 'audit-event' | 'audit-policy'
  | 'users' | 'groups' | 'roles'
  | 'settings' | 'license' | 'health' | 'backup'

type Row = Record<string, unknown>
const text = (v: unknown): string => (v === undefined || v === null || v === '' ? '—' : String(v))

function useClusters() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  useEffect(() => {
    clusterApi.list({ page: 1, size: 200 }).then((res) => {
      const list = res?.list || []
      setClusters(list)
      if (list.length) setCluster((c) => c || list[0].id)
    }).catch(() => setClusters([]))
  }, [])
  return { clusters, cluster, setCluster }
}

export default function KuboardFeaturePage({ kind, title }: { kind: KuboardFeatureKind; title: string }) {
  const { clusters, cluster, setCluster } = useClusters()
  const [rows, setRows] = useState<Row[]>([])
  const [raw, setRaw] = useState<unknown>(null)
  const [keyword, setKeyword] = useState('')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(false)
  const [manifest, setManifest] = useState('{\n  "apiVersion": "v1",\n  "kind": "ConfigMap",\n  "metadata": { "name": "example", "namespace": "default" },\n  "data": {}\n}')
  const [detail, setDetail] = useState<Row | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      switch (kind) {
        case 'home': {
          const [d, s] = await Promise.all([governanceApi.dashboard(cluster), governanceApi.statistics(cluster)])
          setRaw({ d, s })
          setRows(Object.entries(d).filter(([, v]) => typeof v !== 'object').map(([k, v]) => ({ key: k, value: v })))
          break
        }
        case 'agent-plans': {
          const res = await deploymentApi.list({ page: 1, size: 200, q: query })
          setRows((res?.list || []).map((d: Deployment) => ({ ...d } as unknown as Row)))
          break
        }
        case 'helm-list':
        case 'helm-market': {
          const res = await governanceApi.helm({ cluster, q: query })
          setRows((res?.list || []).map((h: HelmRelease) => ({ ...h } as unknown as Row)))
          break
        }
        case 'modify-version': {
          if (!cluster) { setRows([]); break }
          const res = await kuboardApi.resources('deployments', { cluster, q: query, page: 1 })
          setRows((res?.items || []).map((r: KuboardResourceRow) => ({ ...r } as unknown as Row)))
          break
        }
        case 'resource-map': {
          const s = await governanceApi.statistics(cluster)
          setRaw(s)
          setRows(Object.entries(s.summary || {}).map(([k, v]) => ({ key: k, value: v })))
          break
        }
        case 'audit-event': {
          const res = await governanceApi.audits('operations', { cluster, q: query, page: 1, size: 200 })
          setRows((res?.list || []).map((a: AuditRow) => ({ ...a } as unknown as Row)))
          break
        }
        case 'audit-policy': {
          const res = await governanceApi.policies({ cluster, q: query, page: 1, size: 200 })
          setRows((res?.list || []).map((p: NamespacePolicy) => ({ ...p } as unknown as Row)))
          break
        }
        case 'users': {
          const res = await userApi.list({ page: 1, size: 200, keyword: query })
          setRows((res?.list || []).map((u: SysUser) => ({ ...u } as unknown as Row)))
          break
        }
        case 'groups': {
          const res = await roleApi.list({ page: 1, size: 200, keyword: query })
          setRows((res?.list || []).map((r: SysRole) => ({ ...r } as unknown as Row)))
          break
        }
        case 'roles': {
          const res = await roleApi.list({ page: 1, size: 200, keyword: query })
          setRows((res?.list || []).map((r: SysRole) => ({ ...r } as unknown as Row)))
          break
        }
        case 'settings':
        case 'health': {
          const stats = await adminConsoleApi.systemStats()
          setRaw(stats)
          setRows(Object.entries(stats || {}).map(([k, v]) => ({ key: k, value: typeof v === 'object' ? JSON.stringify(v) : v })))
          break
        }
        case 'license':
        case 'backup':
        case 'import':
        case 'export':
        default:
          setRows([])
      }
    } catch {
      setRows([])
      message.error('数据加载失败')
    } finally {
      setLoading(false)
    }
  }, [cluster, kind, query])

  useEffect(() => { void load() }, [load])

  const cols = useMemo<ColumnsType<Row>>(() => {
    const commonOperation: ColumnsType<Row>[number] = {
      title: 'Operation', key: 'operation', width: 150,
      render: (_, row) => <Button type="link" size="small" onClick={() => setDetail(row)}>View Details</Button>,
    }
    switch (kind) {
      case 'home':
      case 'resource-map':
      case 'settings':
      case 'health':
        return [
          { title: 'Key', dataIndex: 'key', key: 'key', width: 260 },
          { title: 'Value', dataIndex: 'value', key: 'value', ellipsis: true, render: (v) => text(v) },
        ]
      case 'agent-plans':
        return [
          { title: 'Type', dataIndex: 'task_type_display', key: 'type' },
          { title: 'Name', dataIndex: 'name', key: 'name' },
          { title: 'Creation Timestamp', dataIndex: 'created_at', key: 'created' },
          { title: 'Status', dataIndex: 'status_display', key: 'status', render: (v) => <Tag>{text(v)}</Tag> },
          { title: 'Operation', key: 'operation', width: 150, render: (_, row) => <Button type="link" onClick={() => setDetail(row)}>View Details</Button> },
        ]
      case 'helm-list':
      case 'helm-market':
        return [
          { title: 'Name', dataIndex: 'name', key: 'name' },
          { title: 'Namespace', dataIndex: 'namespace', key: 'namespace' },
          { title: 'Revision', dataIndex: 'revision', key: 'revision' },
          { title: 'Status', dataIndex: 'status', key: 'status', render: (v) => <Tag color={v === 'deployed' ? 'green' : 'orange'}>{text(v)}</Tag> },
          { title: 'Chart', dataIndex: 'chart_display', key: 'chart', render: (_, row) => String(row.chart_display || '').replace(/-[0-9][^-]*$/, '') },
          { title: 'Chart Version', key: 'chartVersion', render: (_, row) => (String(row.chart_display || '').match(/-[0-9][^-]*$/) || ['—'])[0].slice(1) },
          { title: 'App Version', dataIndex: 'app_version', key: 'appVersion', render: (v) => text(v) },
          { title: 'Updated', dataIndex: 'updated_at', key: 'updated' },
          { title: 'Actions', key: 'actions', width: 150, render: (_, row) => <Button type="link" size="small" onClick={() => setDetail(row)}>Details</Button> },
        ]
      case 'modify-version':
        return [
          { title: 'Type', dataIndex: 'kind', key: 'type' },
          { title: 'Name', dataIndex: 'name', key: 'name' },
          { title: 'Creation Timestamp', dataIndex: 'creation_timestamp', key: 'created' },
          { title: 'Replicas', dataIndex: 'ready', key: 'replicas', render: (v) => text(v) },
          { title: 'Image Tag', dataIndex: 'image_tag', key: 'imageTag', render: (v) => text(v) },
        ]
      case 'audit-event':
        return [
          { title: 'Client', dataIndex: 'operator', key: 'client' },
          { title: 'Request Id', dataIndex: 'id', key: 'requestId' },
          { title: 'Operator', dataIndex: 'operator', key: 'operator' },
          { title: 'Operation Target', dataIndex: 'resource', key: 'target' },
          { title: 'Action', dataIndex: 'action', key: 'action' },
          { title: 'Request Time', dataIndex: 'created_at', key: 'requestTime' },
          { title: 'Cluster', dataIndex: 'cluster_id', key: 'cluster' },
          { title: 'Namespace', dataIndex: 'namespace', key: 'namespace', render: (v) => text(v) },
          { title: 'Status', dataIndex: 'status', key: 'status' },
          commonOperation,
        ]
      case 'audit-policy':
        return [
          { title: 'Name', dataIndex: 'name', key: 'name' },
          { title: 'Cluster', dataIndex: 'cluster_id', key: 'cluster' },
          { title: 'Namespace', dataIndex: 'namespace', key: 'namespace' },
          { title: 'Scope', dataIndex: 'scope', key: 'scope' },
          { title: 'Resource Types', dataIndex: 'resource_types', key: 'types', render: (v) => Array.isArray(v) ? v.join(', ') : text(v) },
          { title: 'Status', dataIndex: 'status', key: 'status' },
          { title: 'Operation', key: 'operation', width: 120, render: (_, row) => <Button type="link" onClick={() => setDetail(row)}>Details</Button> },
        ]
      case 'users':
        return [
          { title: 'Source', key: 'source', render: () => 'local' },
          { title: 'UID', dataIndex: 'id', key: 'uid' },
          { title: 'Username', dataIndex: 'username', key: 'username' },
          { title: 'Full Name', dataIndex: 'real_name', key: 'fullName', render: (v) => text(v) },
          { title: 'Email', dataIndex: 'email', key: 'email', render: (v) => text(v) },
          { title: 'User Status', dataIndex: 'status', key: 'status', render: (v) => <Tag color={v === 1 ? 'green' : 'red'}>{v === 1 ? 'enabled' : 'disabled'}</Tag> },
          { title: 'MFA', key: 'mfa', render: () => '—' },
          { title: 'Create Time', dataIndex: 'created_at', key: 'created' },
          commonOperation,
        ]
      case 'groups':
        return [
          { title: 'UID', dataIndex: 'id', key: 'uid' },
          { title: 'Name', dataIndex: 'name', key: 'name' },
          { title: 'Description', dataIndex: 'description', key: 'description', render: (v) => text(v) },
          { title: 'Status', dataIndex: 'status', key: 'status', render: (v) => <Tag color={v === 1 ? 'green' : 'red'}>{v === 1 ? 'enabled' : 'disabled'}</Tag> },
          commonOperation,
        ]
      case 'roles':
        return [
          { title: 'UID', dataIndex: 'id', key: 'uid' },
          { title: 'Name', dataIndex: 'name', key: 'name' },
          { title: 'Description', dataIndex: 'description', key: 'description', render: (v) => text(v) },
          { title: 'Scope Type', dataIndex: 'code', key: 'scope' },
          { title: 'Rules', dataIndex: 'permissions', key: 'rules', render: (v) => Array.isArray(v) ? v.length : text(v) },
          commonOperation,
        ]
      case 'license':
        return [
          { title: 'UID', key: 'uid' }, { title: 'License File Name', key: 'file' },
          { title: 'Kuboard Access Endpoint', key: 'endpoint' }, { title: 'Issue Date', key: 'issue' },
          { title: 'Valid Until', key: 'until' }, { title: 'Status', key: 'status' },
          { title: 'Import Time', key: 'imported' }, commonOperation,
        ]
      default:
        return [{ title: 'Value', dataIndex: 'value', key: 'value', render: (v) => text(v) }]
    }
  }, [kind])

  const importManifest = async () => {
    try {
      const parsed = JSON.parse(manifest) as Record<string, unknown>
      if (!parsed.kind) throw new Error('缺少 kind')
      await resourceApi.create('configs', parsed, cluster)
      message.success('K8s 对象已导入')
      void load()
    } catch (e) {
      message.error(`导入失败：${e instanceof Error ? e.message : String(e)}`)
    }
  }

  const exportManifest = () => {
    const blob = new Blob([JSON.stringify(raw || rows, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${kind}.json`
    a.click()
    URL.revokeObjectURL(url)
  }

  const showSearch = ['agent-plans', 'helm-list', 'helm-market', 'modify-version', 'audit-event', 'audit-policy', 'users', 'groups', 'roles'].includes(kind)
  const showCluster = ['home', 'helm-list', 'helm-market', 'modify-version', 'resource-map', 'audit-event', 'audit-policy', 'import', 'export'].includes(kind)

  return (
    <div className="k8s-ux">
      <Card
        title={title}
        extra={<Space>
          {kind === 'import' && <Button type="primary" onClick={() => void importManifest()}>Import</Button>}
          {kind === 'export' && <Button type="primary" onClick={exportManifest}>Export</Button>}
          {kind === 'license' && <Button type="primary" onClick={() => message.info('参照站授权文件接口未开放，本兼容视图不提供导入')}>Import License</Button>}
        </Space>}
      >
        <Space wrap style={{ marginBottom: 16 }}>
          {showCluster && (
            <select value={cluster || ''} onChange={(e) => setCluster(Number(e.target.value) || undefined)} style={{ height: 32, padding: '0 8px' }}>
              <option value="">选择集群</option>
              {clusters.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          )}
          {showSearch && <>
            <Input allowClear placeholder="Search" value={keyword} onChange={(e) => setKeyword(e.target.value)} onPressEnter={() => setQuery(keyword)} style={{ width: 260 }} />
            <Button onClick={() => setQuery(keyword)}>Search</Button>
            <Button onClick={() => { setKeyword(''); setQuery('') }}>Reset</Button>
          </>}
        </Space>
        {kind === 'import' ? (
          <Input.TextArea rows={18} value={manifest} onChange={(e) => setManifest(e.target.value)} />
        ) : kind === 'export' ? (
          <Input.TextArea rows={18} value={JSON.stringify(raw || rows, null, 2)} readOnly />
        ) : (
          <Table rowKey={(r) => String(r.id || r.uid || r.name || Math.random())} columns={cols} dataSource={rows} loading={loading} pagination={{ pageSize: 10 }} />
        )}
      </Card>
      <Modal title="详情" open={!!detail} onCancel={() => setDetail(null)} footer={null} width={860}>
        <pre style={{ maxHeight: 560, overflow: 'auto', fontSize: 12 }}>{JSON.stringify(detail || {}, null, 2)}</pre>
      </Modal>
    </div>
  )
}
