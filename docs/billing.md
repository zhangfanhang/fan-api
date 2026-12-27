# 计费、限流与 PostgreSQL 对账

## 金额单位

全程使用美元。模型的输入、输出分别有一个每百万 Token 单价。读取配置时将单价乘以 1000 并转换为每 Token 的整数纳美元。结算使用 Go int64 和 PostgreSQL bigint，避免重复累加小数产生漂移。

```text
1 USD = 100 cents = 1,000,000,000 nano USD
cost_nano = prompt_tokens × input_rate + completion_tokens × output_rate
cost_usd  = cost_nano / 1,000,000,000
```

例如输入 800 Token，单价 $1.25，输出 200 Token，单价 $3.25。费用为 800 × 1250 + 200 × 3250 = 1650000 纳美元，即 $0.00165。价格快照写在每次 calls 记录里。变更价格只影响新请求。缓存、推理分项折扣、阶梯定价、税费及汇率不在示例范围内。

## 一次请求的生命周期

```mermaid
sequenceDiagram
    participant C as 客户端
    participant G as Go 网关
    participant P as PostgreSQL
    participant U as 上游
    C->>G: Bearer 调用密钥 + model
    G->>P: 事务一，锁定本 Key，检查 RPM 和可用余额
    alt 已限流或余额不足
        P-->>G: 回滚
        G-->>C: 429 或 402
    else 准入
        P-->>G: 写 pending，提交并释放锁
        G->>U: 使用上游密钥请求
        U-->>G: 响应和 usage 或错误
        G->>P: 事务二，按快照更新累计消费和记录
        P-->>G: 提交
        G-->>C: 结果和费用，或错误
    end
```

**准入。** 在 PostgreSQL 默认的 READ COMMITTED 下，事务先用 SELECT FOR UPDATE 锁定同一把 Key。统计过去 60 秒内已获准的请求，包括仍在进行的请求和上游失败。达到 RPM 时返回 429。被拒绝的请求不写入 calls。不同 Key 使用不同的行锁。

**预留。** 各厂商分词不同，本项目采用保守估算。输入为 16 加上每条消息的 UTF-8 字节数和 16 的开销，输出为请求上限。可用金额等于累计上限减已消费再减 pending 的预留之和。预留超过可用额时返回 402。控制台的剩余列仅显示上限减已消费，未扣除进行中预留。余额很低时可先减小输出上限。若管理员调低额度，在途请求仍按原规则结算，剩余值可能为负。

**结算。** HTTP 请求在两个事务之间发生。成功时按实际 usage 扣费，失败时以零费用结束，均释放预留。只有 pending 记录可结束。即使同一个调用被重复结算，第二次无法更新记录，整个事务连同累计消费增量一起回滚。重复发送两次 HTTP 请求是两次独立调用，尚无客户端幂等键。

**异常。** 缺少用量、总数不符、超出预留或输出上限时，返回 502 并标为 invalid_usage。若进程崩溃或结算失败，超过五分钟的 pending 会在该 Key 下次成功准入时转为 expired。没有后台清扫任务。上述情况上游可能已经收取费用，必须手动核账。服务端不会盲目重试或补扣。

## 用 psql 验证

进入自己的测试库。Compose 用户可执行 `docker compose exec db psql -U fan -d fan_api`。Windows 演示运行期间，在第二个终端用以下命令连接，退出用 `\q`。

```powershell
$env:PGPASSWORD = (Get-Content .local/db-password -Raw).Trim()
try { psql -h 127.0.0.1 -p 55432 -U fan_demo -d postgres }
finally { Remove-Item Env:PGPASSWORD }
```

```sql
-- 列出密钥前缀和剩余额度。不要导出 digest。
SELECT id, name, prefix, enabled, rpm,
       spent / 1e9 AS spent_usd, (budget - spent) / 1e9 AS remaining_usd
FROM keys ORDER BY id;

-- 先把 1 换成选中的 Key ID。汇总维度与管理台一致。
SELECT alias, model, count(*) AS attempts,
       count(*) FILTER (WHERE status = 'ok') AS success,
       sum(input) AS input_tokens, sum(output) AS output_tokens,
       sum(cost) / 1e9 AS usd
FROM calls WHERE key_id = 1
GROUP BY alias, model ORDER BY usd DESC;

-- 两个检查都应返回零行。
SELECT id FROM calls
WHERE status = 'ok' AND cost <> input * input_rate + output * output_rate;

SELECT k.id, k.spent, coalesce(sum(c.cost),0) AS ledger
FROM keys k LEFT JOIN calls c ON c.key_id = k.id
GROUP BY k.id HAVING k.spent <> coalesce(sum(c.cost),0);

-- 需关注的异常请求
SELECT id, key_id, model, status, created_at FROM calls
WHERE status IN ('invalid_usage','expired','timeout')
   OR (status='pending' AND created_at < now() - interval '5 minutes');
```

[实现源码](../internal/billing/ledger.go) · [验证练习](learning.md) · [手册首页](README.md)
