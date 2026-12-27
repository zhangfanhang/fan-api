# HTTP API 与模型配置

示例地址为 `http://127.0.0.1:8080`。请求正文统一使用 JSON。除健康检查和静态资源外都使用 `Authorization: Bearer <凭证>`。管理凭证、调用凭证和上游凭证互相独立。

## 环境变量

| 变量 | 用途 | 默认值 |
| --- | --- | --- |
| DATABASE_URL | PostgreSQL 连接串，要求能在独立库中建表 | 必填 |
| ADMIN_KEY | 管理台和 /admin 的共享凭证，至少 16 字节，推荐随机 32 字节的十六进制字符串 | 必填 |
| LISTEN_ADDR | 手动启动的监听地址 | 127.0.0.1:8080 |
| CONFIG_FILE | 模型配置路径 | config.yaml |
| OPENAI_API_KEY | 示例 openai 路由的上游凭证 | 空时此路由不启用 |
| TEST_DATABASE_URL | 仅测试代码读取，要求 URL 形式且能创建 schema | 空时跳过 PostgreSQL 集成测试 |

## 管理接口

| 路径 | 方法 | 结果 |
| --- | --- | --- |
| /healthz | GET | PostgreSQL 探活通过返回 200 |
| /admin/keys | GET | keys 数组与可用 models 数组，无完整凭证 |
| /admin/keys | POST | 201，返回 key 对象和仅显示一次的 token |
| /admin/keys/{id} | PUT | 完整覆盖四个管理字段，成功返回 204 |
| /admin/keys/{id}/usage?page=1 | GET | key、按模型聚合的 models、每页 20 条 calls、页码 page |

以下命令可在 PowerShell 7 中连起来运行。敏感值由终端输入，不会写入脚本。

```powershell
$base = 'http://127.0.0.1:8080'
$adm = Read-Host 'ADMIN_KEY' -MaskInput
$headers = @{Authorization="Bearer $adm"}
$settings = @{name='frontend'; budget_cents=500; rpm=30; enabled=$true}
$created = Invoke-RestMethod "$base/admin/keys" -Method Post -Headers $headers -ContentType 'application/json' -Body ($settings | ConvertTo-Json)
$id = $created.key.id
$fanKey = $created.token
$chat = @{model='demo'; messages=@(@{role='user';content='Hi'})}
$answer = Invoke-RestMethod "$base/v1/chat/completions" -Method Post -Headers @{Authorization="Bearer $fanKey"} -ContentType 'application/json' -Body ($chat | ConvertTo-Json -Depth 5)
$answer.choices[0].message.content
$bill = Invoke-RestMethod "$base/admin/keys/$id/usage?page=1" -Headers $headers
$bill.models | Format-Table
$bill.calls | Format-Table
$settings.rpm = 10
Invoke-RestMethod "$base/admin/keys/$id" -Method Put -Headers $headers -ContentType 'application/json' -Body ($settings | ConvertTo-Json)
```

name 去除首尾空白后为 1–120 字节。budget_cents 是累计额度的**整数美分**，范围 1–100000000。rpm 为 1–100000 的整数。enabled 必须显式传 true 或 false。返回的 budget_nano、spent_nano、cost_nano 和 reserve_nano 单位为十亿分之一美元。

## 对话接口

只开放一个推理入口 `POST /v1/chat/completions`。支持 OpenAI [Chat Completions](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create) 的以下字段。未实现 Responses、图片、音频、流式响应或工具调用。额外字段会被拒绝。

| 字段 | 约束 |
| --- | --- |
| model | 必填，大小写匹配已启用的别名 |
| messages | 1–128 条。role 取 system、user、assistant。content 为非空文本 |
| stream | 可省略或 false |
| max_completion_tokens | 默认 512，最大 8192。可改用 max_tokens 适配旧上游，两者不要混用 |
| temperature | 可选，0–2，部分上游模型不接受 |

请求体上限 1 MiB，上游响应上限 4 MiB。网关不保存上下文，多轮对话由客户端每次传回历史消息。不要在公开网页源码、VITE_ 变量或浏览器持久化存储中放置长期密钥。以下代码用于可信本地调试或你的服务端。

```ts
import axios from 'axios'

async function ask(key: string) {
  const res = await axios.post('http://127.0.0.1:8080/v1/chat/completions', {
    model: 'demo',
    messages: [{ role: 'user', content: 'Hi' }],
    max_completion_tokens: 64,
    stream: false,
  }, { headers: { Authorization: 'Bearer ' + key } })
  return {
    reply: res.data.choices[0].message.content,
    usage: res.data.usage,
    requestID: res.headers['x-request-id'],
    usd: Number(res.headers['x-cost-nano-usd']) / 1e9,
  }
}
```

响应示例中 id 和 created 每次不同。响应 model 是调用时的别名，用量页同时显示配置的上游模型 ID。价格按路由配置计算。

```json
{
  "id":"chatcmpl-1","object":"chat.completion","created":1790000000,"model":"demo",
  "choices":[{"index":0,"message":{"role":"assistant","content":"Echo · Hi"},"finish_reason":"stop"}],
  "usage":{"prompt_tokens":2,"completion_tokens":9,"total_tokens":11}
}
```

## 接入 OpenAI 或兼容服务

1. 使用手动启动或 Compose 方式。Windows 的 Start-Demo 脚本会固定加载本地回显。
2. 查看 [config.yaml](../config.yaml)。官方示例路由读取 OPENAI_API_KEY。先核实账户可用的模型 ID 和真实单价，示例价格仅用于演示。手动启动时可用 `$env:OPENAI_API_KEY = Read-Host 'upstream key' -MaskInput`。
3. 新增兼容服务时，将下面条目缩进到 models 列表内。使用你信任的服务 URL，末尾不含 /chat/completions，网关会自动追加。仅允许 HTTPS，拒绝重定向。
4. 在服务端设置对应环境变量。Compose 还需在 gateway.environment 里加上 `CUSTOM_API_KEY: ${CUSTOM_API_KEY:-}`，并在本地 .env 填写。不要把真实值写进 YAML。
5. 重启服务，检查「模型与价格」。用调用 Key 选择新别名，设置较小的输出上限，验证账单。此时会产生真实上游调用。

```yaml
  - alias: coding
    model: your-provider-model-id
    base_url: https://example.org/v1
    key_env: CUSTOM_API_KEY
    input_usd: 0.9
    output_usd: 3.6
```

模型必须支持 Chat Completions、Bearer 认证、单条文本 choice 和完整 usage。每个模型单独配置单价，别名必须唯一，demo 专用于本地回显。input_usd、output_usd 范围 0.001–10000，最多三位小数。多个别名可共用同一个 key_env。

[错误码](operations.md) · [计费细节](billing.md) · [手册首页](README.md)
