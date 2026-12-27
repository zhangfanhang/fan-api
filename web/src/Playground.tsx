import { useState } from 'react'
import { Alert, Button, Input, InputNumber, Select, Space, Tabs } from 'antd'
import { ProCard } from '@ant-design/pro-components'
import { SendOutlined } from '@ant-design/icons'
import axios from 'axios'
import { auth, explain, type Model, money } from './api'

export function Playground({ models, refresh }: { models: Model[]; refresh: () => void }) {
  const [key, setKey] = useState('')
  const [model, setModel] = useState(models[0]?.alias)
  const [limit, setLimit] = useState(512)
  const [prompt, setPrompt] = useState('你好，fan-api！')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState('')
  const [error, setError] = useState('')
  const [info, setInfo] = useState('')
  const [tab, setTab] = useState('request')
  const payload = {
    model,
    messages: [{ role: 'user', content: prompt }],
    max_completion_tokens: limit,
  }
  async function send() {
    setLoading(true)
    setError('')
    setResult('')
    setInfo('')
    const start = performance.now()
    try {
      const r = await axios.post('/v1/chat/completions', payload, auth(key))
      setResult(JSON.stringify(r.data, null, 2))
      setInfo(
        'HTTP 200 · ' +
          Math.round(performance.now() - start) +
          ' ms · ' +
          money(Number(r.headers['x-cost-nano-usd'])),
      )
    } catch (e) {
      setError(explain(e))
      if (axios.isAxiosError(e)) setResult(JSON.stringify(e.response?.data || {}, null, 2))
    } finally {
      setLoading(false)
      setTab('response')
      refresh()
    }
  }
  return (
    <div className="play">
      <ProCard title="发送消息">
        <div className="fields">
          <label>调用密钥</label>
          <Input.Password
            value={key}
            autoComplete="off"
            placeholder="fan-…（非管理员密钥）"
            onChange={(e) => setKey(e.target.value)}
          />
          <label>模型别名</label>
          <Select
            value={model}
            onChange={setModel}
            options={models.map((m) => ({ value: m.alias, label: m.alias + ' · ' + m.model }))}
          />
          <label>最大输出 Token</label>
          <InputNumber
            min={1}
            max={8192}
            precision={0}
            value={limit}
            onChange={(v) => setLimit(v || 512)}
          />
          <label>消息内容</label>
          <Input.TextArea rows={5} value={prompt} onChange={(e) => setPrompt(e.target.value)} />
          <Space>
            <Button
              type="primary"
              icon={<SendOutlined />}
              loading={loading}
              disabled={!key.trim() || !prompt.trim() || !model}
              onClick={send}
            >
              发送请求
            </Button>
            {model === 'demo' && <small>本地模拟，计入测试额度</small>}
          </Space>
        </div>
      </ProCard>
      <ProCard title={<code>POST /v1/chat/completions</code>}>
        {error && <Alert type="error" title={error} />}
        {info && <Alert type="success" title={info} />}
        <Tabs
          activeKey={tab}
          onChange={setTab}
          items={[
            { key: 'request', label: '请求 JSON' },
            { key: 'response', label: '响应 JSON' },
          ]}
        />
        <pre>{tab === 'request' ? JSON.stringify(payload, null, 2) : result || '等待响应…'}</pre>
      </ProCard>
    </div>
  )
}
