import { useEffect, useState } from 'react'
import { Alert, Drawer, Pagination, Spin, Table, Tag } from 'antd'
import { adminAPI, explain, money, type Call, type Group, type Usage } from './api'

export function UsageDrawer({
  token,
  id,
  close,
}: {
  token: string
  id: number
  close: () => void
}) {
  const [page, setPage] = useState(1)
  const [data, setData] = useState<Usage>()
  const [error, setError] = useState('')
  useEffect(() => {
    const controller = new AbortController()
    adminAPI(token)
      .get<Usage>('keys/' + id + '/usage', { params: { page }, signal: controller.signal })
      .then((r) => setData(r.data))
      .catch((e) => {
        if (!controller.signal.aborted) setError(explain(e))
      })
    return () => controller.abort()
  }, [token, id, page])
  const total = data?.models.reduce((n, m) => n + m.attempts, 0) || 0
  return (
    <Drawer open title="用量明细" size={850} onClose={close}>
      {error ? (
        <Alert type="error" title={error} />
      ) : !data ? (
        <Spin />
      ) : (
        <>
          <h2>{data.key.name}</h2>
          <div className="summary">
            <span>
              累计消费<b>{money(data.key.spent_nano)}</b>
            </span>
            <span>
              总额度<b>{money(data.key.budget_nano)}</b>
            </span>
            <span>
              调用次数<b>{total}</b>
            </span>
          </div>
          <h3>按模型汇总</h3>
          <Table<Group>
            size="small"
            dataSource={data.models}
            rowKey={(m) => JSON.stringify([m.alias, m.model])}
            pagination={false}
            scroll={{ x: 560 }}
            columns={[
              {
                title: '模型 / 别名',
                render: (_, r) => (
                  <>
                    {r.model} <Tag>{r.alias}</Tag>
                  </>
                ),
              },
              { title: '成功 / 总数', render: (_, r) => r.success + ' / ' + r.attempts },
              { title: '输入', dataIndex: 'input' },
              { title: '输出', dataIndex: 'output' },
              { title: '消费', render: (_, r) => money(r.cost_nano) },
            ]}
          />
          <h3>调用记录</h3>
          <p>展开记录可核对当时的单价。输入和输出均以 Token 为单位。</p>
          <Table<Call>
            size="small"
            dataSource={data.calls}
            rowKey="id"
            pagination={false}
            scroll={{ x: 710 }}
            expandable={{
              expandedRowRender: (r) => (
                <div>
                  #{r.id} · {r.model} · {r.input} × ${r.input_rate / 1000} + {r.output} × $
                  {r.output_rate / 1000}（单价按百万 Token 计） · {r.duration_ms} ms
                </div>
              ),
            }}
            columns={[
              { title: '时间', render: (_, r) => new Date(r.created_at).toLocaleString('zh-CN') },
              { title: '模型', dataIndex: 'alias' },
              {
                title: '状态',
                render: (_, r) => (
                  <Tag color={r.status === 'ok' ? 'green' : 'orange'}>{r.status}</Tag>
                ),
              },
              { title: '输入 / 输出', render: (_, r) => r.input + ' / ' + r.output },
              { title: '消费', render: (_, r) => money(r.cost_nano) },
            ]}
          />
          <Pagination
            style={{ marginTop: 16 }}
            current={page}
            onChange={setPage}
            total={total}
            pageSize={20}
            showSizeChanger={false}
          />
        </>
      )}
    </Drawer>
  )
}
