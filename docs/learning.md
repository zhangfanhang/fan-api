# 给前端开发者的 Go 阅读路线

目标是能预测一次请求会发生什么，并找到证据确认预测。先在 [调试页](../web/src/Playground.tsx) 发出消息，再用浏览器 Network、Go 源码和 psql 对照同一条记录。

## 先认出这些写法

| TypeScript 中熟悉的概念 | Go 写法 | 在项目里找什么 |
| --- | --- | --- |
| interface 规定对象结构 | type Request struct | json 标签决定前后端字段名 |
| Record<string, Model> | map[string]config.Model | m, ok := models[alias] 同时拿值和存在标记 |
| class 的实例方法 | func (s Server) chat(...) | s 是方法接收者，持有 DB 和 Models |
| 可选字段 | *float64、*bool | nil 可区分没传和显式传 0、false |
| Promise 抛异常 | result, err := ... | 判断 err 后要显式 return |
| try / finally | defer res.Body.Close() | 即使提前 return 也会释放已打开的响应体 |
| AbortSignal | context.Context | 客户端取消时通知上游，已产生的费用仍需结算 |
| ORM 事务回调 | db.Transaction(func(tx *gorm.DB) error {...}) | 返回 nil 提交，返回 error 回滚 |

## 用同一条请求串起六个文件

1. [Playground.tsx](../web/src/Playground.tsx) 的 send 把 model、messages、max_completion_tokens 交给 Axios。问自己：如果这里误用管理员凭证，哪一步会拒绝？
2. [main.go](../main.go) 从环境获取管理凭证和数据库地址，初始化连接池、创建表、组装 Server。在进程启动时完成一次。
3. [router.go](../internal/gateway/router.go) 的 Router 把方法和路径绑定到 chat。decode 只接受一个 JSON 对象，Validate 负责内容，模型别名在 map 里查。到这里还没调用模型。
4. [ledger.go](../internal/billing/ledger.go) 的 Admit 用 Key 摘要查询数据库，锁定行并检查额度。返回的 Call 包含价格快照和 ID。对照 Network 里的 X-Request-ID 找对应行。
5. [chat.go](../internal/provider/chat.go) 的 Chat 对 demo 直接走 echo，其他模型才新建 HTTP 请求。比较出站 Authorization 和浏览器 Authorization。模型 ID 会在这里被替换。
6. 回到 chat，Settle 用独立超时上下文完成记账。最后 [UsageDrawer.tsx](../web/src/UsageDrawer.tsx) 从另一个管理接口读取聚合和明细。账单来源是数据库，刷新页面也不会清空。

## 审查 AI 生成代码时可以做的实验

| 先提出问题 | 操作 | 预期和原因 |
| --- | --- | --- |
| 能绕过限流吗 | 将一把 Key 的 RPM 改为 1，快速请求两次 | 200 后接 429，过去 60 秒的获准次数由 PostgreSQL 统计 |
| 0 和缺失有区别吗 | PUT 传 enabled=false，再省略 enabled | 前者停用，后者 400。指针区分两种状态 |
| 失败会白扣钱吗 | 看 TestGateway 里的模拟上游 500 | 对外 502，有一条失败记录，费用为 0 |
| 两个请求能同时花掉最后一笔余额吗 | 跑 TestConcurrentLimit | 12 个请求只准入 1 个，失败结算后又可申请 |
| 重复记账会怎样 | 查看 TestGateway 第二次 Settle 后的断言 | 更新 pending 影响零行，事务回滚 |
| 模型涨价会改历史账吗 | 手动模式改 demo 单价，重启，重发 Hi | 两条记录展开后单价不同，历史费用不变 |

## 运行测试

```powershell
go test -v ./...
go vet ./...
npm.cmd --prefix web run build
```

完整测试需要可创建 schema 的**测试数据库**。在手动模式另建一个独立测试库，设置 TEST_DATABASE_URL。不要使用生产库。测试在独立 schema 中建表，退出时清理本次创建的 schema。集成测试的上游由 httptest 模拟，无需真实 API Key。

```powershell
$env:TEST_DATABASE_URL = Read-Host 'PostgreSQL test URL' -MaskInput
go test -count=1 -v ./internal/gateway
go test -run TestConcurrentLimit -count=5 ./internal/gateway
```

若未设置，TestGateway 和 TestConcurrentLimit 显示 SKIP。GitHub Actions 配置了 PostgreSQL 服务并运行竞态检测。Go 的 -race 检查进程内共享内存，数据库并发行为仍需具体断言验证。

## 为什么先用单体

每次请求有且只有两个短事务。把钱和账单交给同一数据库，可以直接验证总账等于明细之和。当前没有独立消息队列。未来若加月报或额度告警，可以在结算事务同时写 outbox 事件，消费者以调用 ID 去重，先保证重复投递不重复通知。当前计费不依赖异步任务。

[手册首页](README.md)
