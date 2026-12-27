<p align="center"><img src="web/public/logo.svg" width="108" height="108" alt="fan-api"></p>
<h1 align="center">fan-api</h1>
<p align="center"><a href="https://zhangfanhang.github.io/fan-api/">在线学习手册</a></p>
<p align="center"><a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ru.md">Русский</a> · <a href="README.ja.md">日本語</a></p>

**给前端开发者的 Go 模型网关学习项目。** 从 React 点击「发送请求」开始，跟着一条消息走过 Gin、模型路由、PostgreSQL 行锁和费用结算，最后在管理台核对账单。无需厂商账号即可用本地模型练习。

![fan-api 登录页](docs/images/login.png)

## 能做什么

- 统一推理入口 `POST /v1/chat/completions`，通过别名接 OpenAI 和兼容服务。
- 每把 Key 单独设置美元累计上限和滚动 60 秒请求上限，支持停用与重新启用。
- 按模型查看调用次数、成功数、输入与输出 Token、累计金额。展开每次请求查看价格快照和耗时。
- 内置接口调试页，直接对照请求和响应 JSON。数据库不保存消息正文。

## Windows 最快体验

安装 PowerShell 7.2+、Go 1.26+、Node.js 24 和 PostgreSQL 18，并将其 bin 目录加入 PATH。在仓库根目录运行下列命令。

```powershell
pwsh -NoProfile -File scripts/Start-Demo.ps1
```

脚本首次会构建前端并初始化隔离数据库。在 [控制台](http://127.0.0.1:8080) 输入终端显示的临时 ADMIN_KEY。按 Ctrl+C 停止，数据保留在 .local。使用已有 PostgreSQL 或接入真实模型时，请改用 [手动运行方式](docs/setup.md)。

## Docker Compose

```bash
git clone https://github.com/zhangfanhang/fan-api.git
cd fan-api
cp .env.example .env
```

编辑 .env，为 POSTGRES_PASSWORD 和 ADMIN_KEY 分别填入不同的随机十六进制字符串，可运行两次 `openssl rand -hex 32` 生成。先留空 OPENAI_API_KEY。

```bash
docker compose up -d --build
curl http://127.0.0.1:8080/healthz
```

浏览器打开 [控制台](http://127.0.0.1:8080)。使用 ADMIN_KEY 登录，点击「新建密钥」，输入名称并保存。完整调用 Key 只显示一次。停止使用 `docker compose down`，保留数据卷。

## 验证第一笔费用

进入「接口调试」，粘贴调用 Key，选择 demo，发送 `Hi`。也可以把调用 Key 设置为本地终端的 FAN_KEY，执行下列 Bash 命令。

```bash
curl http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $FAN_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"demo","messages":[{"role":"user","content":"Hi"}]}'
```

预期回显 `Echo · Hi`。输入 2、输出 9，按示例价格模拟扣除 $0.000020。打开「密钥管理 → 用量明细」核对。下图展示了一条中文消息的账单。

![按模型查看账单](docs/images/usage.png)

## 真实上游和限制

在 [config.yaml](config.yaml) 确认模型 ID 和每百万 Token 的输入、输出单价，设置 OPENAI_API_KEY，重启后选择 openai。可按同一格式新增其他兼容服务。示例价格不代表厂商报价。真实上游可能产生费用。

当前支持非流式多轮文本。没有工具调用、自动重试、充值支付或厂商对账。每次请求先预留，再按 usage 结算。模型未提供可信用量时返回 502，需要手动核账。不要把管理接口直接暴露在公网。

技术栈为 Go、Gin、GORM、PostgreSQL、Viper、Zap、React、TypeScript、Ant Design ProComponents 和 Axios。

## 学习路线

[手册总览](docs/README.md) · [安装与部署](docs/setup.md) · [控制台实操](docs/console.md) · [接口与配置](docs/api.md) · [计费与 SQL](docs/billing.md) · [源码导读和测试](docs/learning.md) · [排障](docs/operations.md)
