import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Input, Space, Table, Tag } from 'antd'
import { SearchOutlined, ReloadOutlined, PlusOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { useNavigate } from 'react-router-dom'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'

export default function KuboardClustersPage() {
  const navigate = useNavigate()
  const [rows, setRows] = useState<K8sCluster[]>([])
  const [keyword, setKeyword] = useState('')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await clusterApi.list({ page: 1, size: 200, q: query })
      setRows(res?.list || [])
    } catch {
      setRows([])
    } finally {
      setLoading(false)
    }
  }, [query])

  useEffect(() => { void load() }, [load])

  const columns: ColumnsType<K8sCluster> = [
    { title: 'UID', dataIndex: 'id', key: 'uid', width: 90 },
    { title: 'Name', dataIndex: 'name', key: 'name', width: 180 },
    { title: 'Description', dataIndex: 'remark', key: 'description', ellipsis: true, render: (v) => v || '—' },
    { title: 'Version', dataIndex: 'kube_version', key: 'version', render: (v) => v || '—' },
    { title: 'Import Type', dataIndex: 'origin_display', key: 'importType', render: () => 'kubeconfig' },
    { title: 'Import Status', key: 'importStatus', render: (_, row) => <Tag color={row.has_kubeconfig ? 'green' : 'orange'}>{row.has_kubeconfig ? 'success' : 'importing'}</Tag> },
    { title: 'Status', dataIndex: 'status', key: 'status', render: (v: string) => <Tag color={v === 'available' ? 'green' : 'default'}>{v}</Tag> },
    { title: 'Create Time', dataIndex: 'created_at', key: 'createTime' },
    { title: 'Operation', key: 'operation', render: (_, row) => <Button type="link" size="small" onClick={() => navigate('/k8s/clusters')}>{row.name} · Edit</Button> },
  ]

  return (
    <Card
      title="Kubernetes 集群"
      extra={<Button icon={<PlusOutlined />} onClick={() => navigate('/k8s/clusters')}>Import Cluster</Button>}
    >
      <Space wrap style={{ marginBottom: 16 }}>
        <Input
          allowClear
          style={{ width: 260 }}
          prefix={<SearchOutlined />}
          placeholder="Search"
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          onPressEnter={() => setQuery(keyword)}
        />
        <Button icon={<SearchOutlined />} onClick={() => setQuery(keyword)}>Search</Button>
        <Button icon={<ReloadOutlined />} onClick={() => { setKeyword(''); setQuery('') }}>Reset</Button>
      </Space>
      <Table
        rowKey="id"
        columns={columns}
        dataSource={rows}
        loading={loading}
        pagination={{ pageSize: 10, showTotal: (t) => `共 ${t} 项` }}
        locale={{ emptyText: '暂无集群，请先导入' }}
      />
    </Card>
  )
}
