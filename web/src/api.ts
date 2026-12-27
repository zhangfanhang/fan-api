import axios from 'axios'

export interface Key {
  id: number
  name: string
  prefix: string
  budget_nano: number
  spent_nano: number
  rpm: number
  enabled: boolean
}
export interface Model {
  alias: string
  model: string
  input_usd: number
  output_usd: number
}
export interface Catalog {
  keys: Key[]
  models: Model[]
}
export interface Group {
  alias: string
  model: string
  attempts: number
  success: number
  input: number
  output: number
  cost_nano: number
}
export interface Call extends Omit<Group, 'attempts' | 'success'> {
  id: number
  input_rate: number
  output_rate: number
  status: string
  duration_ms: number
  created_at: string
}
export interface Usage {
  key: Key
  models: Group[]
  calls: Call[]
  page: number
}

// Keep the admin token in memory. Chat requests use a separate client key.
export const auth = (token: string) => ({ headers: { Authorization: 'Bearer ' + token.trim() } })
export const adminAPI = (token: string) =>
  axios.create({ baseURL: '/admin/', ...auth(token), timeout: 10000 })
export const money = (nano: number) =>
  '$' +
  (nano / 1e9).toLocaleString('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 9,
  })
export const explain = (e: unknown) => {
  const code = axios.isAxiosError(e) ? e.response?.data?.error?.code : ''
  const messages: Record<string, string> = {
    invalid_admin_key: '管理员密钥不正确',
    invalid_api_key: '调用密钥无效或已停用',
    insufficient_quota: '余额不足以预留本次费用，请提高额度或减小输出上限。',
    rate_limit_exceeded: '触发了每分钟限流，请稍后再试。',
    invalid_settings: '请检查名称、额度与限流设置',
    unknown_model: '未启用此模型',
    upstream_error: '上游调用失败，请检查密钥和模型配置。',
    invalid_usage: '上游用量异常，本次未扣费',
    timeout: '上游响应超时',
  }
  return messages[code] || code || '无法连接网关，请检查服务是否运行。'
}
