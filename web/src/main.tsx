import { useState } from 'react'
import { createRoot } from 'react-dom/client'
import {
  Alert,
  Button,
  ConfigProvider,
  Empty,
  Form,
  Input,
  InputNumber,
  Modal,
  Progress,
  Space,
  Switch,
  Tag,
  Typography,
  message,
} from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { ProTable } from '@ant-design/pro-components'
import {
  ArrowRightOutlined,
  ApiOutlined,
  KeyOutlined,
  LogoutOutlined,
  PlusOutlined,
  ReloadOutlined,
  SendOutlined,
  LockOutlined,
  WalletOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons'
import { adminAPI, explain, type Catalog, type Key, type Model, money } from './api'
import { UsageDrawer } from './UsageDrawer'
import { Playground } from './Playground'
import './style.css'

const brand = (
  <div className="brand">
    <img src="/logo.svg" alt="" />
    fan-api
  </div>
)
const sections = [
  { title: '密钥管理', icon: <KeyOutlined />, desc: '管理调用密钥、消费额度和每分钟请求上限。' },
  {
    title: '模型与价格',
    icon: <ApiOutlined />,
    desc: '当前已启用的模型。调整 config.yaml 并重启服务后生效。',
  },
  { title: '接口调试', icon: <SendOutlined />, desc: '使用调用密钥发送一次真实的网关请求。' },
]
interface Fields {
  name: string
  budget: number
  rpm: number
  enabled: boolean
}

function App() {
  const [toast, holder] = message.useMessage()
  const [token, setToken] = useState('')
  const [catalog, setCatalog] = useState<Catalog>()
  const [busy, setBusy] = useState(false)
  const [tab, setTab] = useState(0)
  const [editing, setEditing] = useState<Key | 'new'>()
  const [issued, setIssued] = useState('')
  const [view, setView] = useState<number>()
  const [search, setSearch] = useState('')
  const [form] = Form.useForm<Fields>()
  const api = adminAPI(token)
  async function load() {
    setBusy(true)
    try {
      setCatalog((await api.get<Catalog>('keys')).data)
    } catch (e) {
      toast.error(explain(e))
    } finally {
      setBusy(false)
    }
  }
  function open(key?: Key) {
    setEditing(key || 'new')
    form.setFieldsValue(
      key
        ? { name: key.name, budget: key.budget_nano / 1e9, rpm: key.rpm, enabled: key.enabled }
        : { name: '', budget: 10, rpm: 60, enabled: true },
    )
  }
  async function save(f: Fields) {
    if (!editing) return
    const data = {
      name: f.name.trim(),
      budget_cents: Math.round(f.budget * 100),
      rpm: f.rpm,
      enabled: f.enabled,
    }
    setBusy(true)
    try {
      if (editing === 'new') setIssued((await api.post('keys', data)).data.token)
      else await api.put('keys/' + editing.id, data)
      setEditing(undefined)
      await load()
    } catch (e) {
      toast.error(explain(e))
    } finally {
      setBusy(false)
    }
  }

  if (!catalog)
    return (
      <main className="welcome">
        {holder}
        <section className="login">
          <div className="scene">
            {brand}
            <div className="coordinates">31° 14′ N　/　121° 28′ E</div>
          </div>
          <div className="signin">
            <div className="eyebrow">GATEWAY CONSOLE</div>
            <h1>登录控制台</h1>
            <p>使用管理员密钥管理模型调用与消费额度。</p>
            <form
              onSubmit={(e) => {
                e.preventDefault()
                load()
              }}
            >
              <label htmlFor="admin">管理员密钥</label>
              <Input.Password
                id="admin"
                size="large"
                prefix={<LockOutlined />}
                placeholder="输入 ADMIN_KEY"
                value={token}
                onChange={(e) => setToken(e.target.value)}
                autoComplete="off"
              />
              <Button
                block
                loading={busy}
                size="large"
                type="primary"
                htmlType="submit"
                disabled={!token.trim()}
              >
                进入控制台 <ArrowRightOutlined />
              </Button>
            </form>
            <small>密钥只保存在当前页面内存中，刷新后需重新登录。</small>
          </div>
        </section>
      </main>
    )

  const { keys, models } = catalog
  const spent = keys.reduce((n, k) => n + k.spent_nano, 0)
  const budget = keys.reduce((n, k) => n + k.budget_nano, 0)
  return (
    <div className="shell">
      {holder}
      <aside>
        {brand}
        <nav>
          {sections.map((s, i) => (
            <button className={i === tab ? 'active' : ''} key={i} onClick={() => setTab(i)}>
              {s.icon}
              {s.title}
            </button>
          ))}
        </nav>
        <button onClick={() => location.reload()}>
          <LogoutOutlined />
          退出登录
        </button>
      </aside>
      <main className="content">
        <header>
          <div>
            <h1>{sections[tab].title}</h1>
            <p>{sections[tab].desc}</p>
          </div>
          <Space>
            <Button aria-label="刷新" icon={<ReloadOutlined />} loading={busy} onClick={load} />
            {tab === 0 && (
              <Button type="primary" icon={<PlusOutlined />} onClick={() => open()}>
                新建密钥
              </Button>
            )}
          </Space>
        </header>
        {tab === 0 && (
          <>
            <div className="summary">
              <span>
                <KeyOutlined />
                启用密钥
                <b>
                  {keys.filter((k) => k.enabled).length} <small>/ {keys.length}</small>
                </b>
              </span>
              <span>
                <WalletOutlined />
                累计消费 · USD<b>{money(spent)}</b>
              </span>
              <span>
                <ThunderboltOutlined />
                分配总额 · USD<b>{money(budget)}</b>
              </span>
            </div>
            <ProTable<Key>
              headerTitle="调用密钥"
              rowKey="id"
              search={false}
              options={false}
              scroll={{ x: 820 }}
              toolBarRender={() => [
                <Input.Search
                  key="q"
                  allowClear
                  placeholder="搜索名称或前缀"
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                />,
              ]}
              dataSource={keys.filter((k) =>
                (k.name + ' ' + k.prefix).toLowerCase().includes(search.trim().toLowerCase()),
              )}
              pagination={{ pageSize: 10, showSizeChanger: false, hideOnSinglePage: true }}
              locale={{
                emptyText: (
                  <Empty
                    description={
                      keys.length ? '没有匹配的密钥' : '创建第一把调用密钥，即可调试 demo 模型。'
                    }
                  />
                ),
              }}
              columns={[
                {
                  title: '名称 / 前缀',
                  render: (_, k) => (
                    <>
                      <strong>{k.name}</strong>
                      <br />
                      <code>{k.prefix}…</code>
                    </>
                  ),
                },
                {
                  title: '状态',
                  render: (_, k) => (
                    <Tag color={k.enabled ? 'green' : 'default'}>{k.enabled ? '启用' : '停用'}</Tag>
                  ),
                },
                {
                  title: '已消费 / 额度',
                  width: 225,
                  render: (_, k) => (
                    <div>
                      {money(k.spent_nano)} / {money(k.budget_nano)}
                      <Progress
                        size="small"
                        percent={Math.min(100, (k.spent_nano / k.budget_nano) * 100)}
                        showInfo={false}
                      />
                    </div>
                  ),
                },
                { title: '剩余', render: (_, k) => money(k.budget_nano - k.spent_nano) },
                { title: '请求 / 分钟', dataIndex: 'rpm' },
                {
                  title: '操作',
                  render: (_, k) => (
                    <Space>
                      <Button type="link" onClick={() => setView(k.id)}>
                        用量明细
                      </Button>
                      <Button type="link" onClick={() => open(k)}>
                        编辑
                      </Button>
                    </Space>
                  ),
                },
              ]}
            />
          </>
        )}
        {tab === 1 && (
          <>
            <Alert
              showIcon
              type="info"
              title="单价为每百万 Token 的美元金额。示例配置仅用于教学，请根据实际合同校准。"
            />
            <ProTable<Model>
              headerTitle="模型路由"
              rowKey="alias"
              search={false}
              options={false}
              scroll={{ x: 620 }}
              dataSource={models}
              pagination={false}
              columns={[
                { title: '模型别名', dataIndex: 'alias' },
                { title: '上游模型', dataIndex: 'model' },
                { title: '输入单价', render: (_, m) => '$' + m.input_usd },
                { title: '输出单价', render: (_, m) => '$' + m.output_usd },
              ]}
            />
          </>
        )}
        {tab === 2 && <Playground models={models} refresh={load} />}
      </main>
      <Modal
        forceRender
        open={!!editing}
        title={editing === 'new' ? '新建密钥' : '编辑密钥'}
        okText="保存"
        confirmLoading={busy}
        onOk={() => form.submit()}
        onCancel={() => setEditing(undefined)}
      >
        <Form form={form} layout="vertical" onFinish={save}>
          <Form.Item label="名称" name="name" rules={[{ required: true, whitespace: true }]}>
            <Input placeholder="例如：前端测试" maxLength={30} />
          </Form.Item>
          <Form.Item
            label="累计消费上限（美元）"
            name="budget"
            extra="调整总额不会清空历史消费。低于已用金额时将拒绝新请求。"
            rules={[{ required: true }]}
          >
            <InputNumber min={0.01} max={1000000} precision={2} />
          </Form.Item>
          <Form.Item label="每 60 秒最多请求数" name="rpm" rules={[{ required: true }]}>
            <InputNumber min={1} max={100000} precision={0} />
          </Form.Item>
          <Form.Item name="enabled" label="启用" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
      <Modal
        open={!!issued}
        title="密钥已创建"
        footer={
          <Button type="primary" onClick={() => setIssued('')}>
            已保存
          </Button>
        }
        onCancel={() => setIssued('')}
        destroyOnHidden
      >
        <p>完整密钥仅显示一次。请复制保存，用于调试或调用网关。</p>
        <Typography.Paragraph copyable={{ text: issued }} code>
          {issued}
        </Typography.Paragraph>
      </Modal>
      {view && (
        <UsageDrawer
          id={view}
          token={token}
          close={() => {
            setView(undefined)
            load()
          }}
        />
      )}
    </div>
  )
}

createRoot(document.getElementById('root')!).render(
  <ConfigProvider
    locale={zhCN}
    theme={{
      token: {
        colorPrimary: '#205dec',
        borderRadius: 9,
        colorText: '#13274a',
        fontSize: 14,
        controlHeight: 36,
      },
    }}
  >
    <App />
  </ConfigProvider>,
)
