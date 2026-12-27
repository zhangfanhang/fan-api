<p align="center"><img src="web/public/logo.svg" width="108" height="108" alt="fan-api"></p>
<h1 align="center">fan-api</h1>
<p align="center"><a href="https://zhangfanhang.github.io/fan-api/">Documentation (中文)</a></p>
<p align="center"><a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ru.md">Русский</a> · <a href="README.ja.md">日本語</a></p>

**A small Go gateway for learning how a model request becomes a bill.** Follow a request from a React form to a PostgreSQL transaction, then check the result in the dashboard. No vendor account is needed for the local simulator.

![fan-api console](docs/images/login.png)

## What you can try

- Route text conversations by alias through one OpenAI-compatible `POST /v1/chat/completions` endpoint.
- Issue and disable API keys. Set a cumulative USD budget and a rolling 60-second request limit for each key.
- Inspect each model's input and output tokens, price at the time of the call, latency and cost. The database stores usage metadata without message bodies.
- Compare calls in the built-in playground. The console is in Simplified Chinese. The guide below includes the button labels.

## Quick start with Docker Compose

```bash
git clone https://github.com/zhangfanhang/fan-api.git
cd fan-api
cp .env.example .env
```

Set **two different random hex strings** in .env for POSTGRES_PASSWORD and ADMIN_KEY. Run `openssl rand -hex 32` twice, for example. Leave OPENAI_API_KEY empty to use only the simulator.

```bash
docker compose up -d --build
curl http://127.0.0.1:8080/healthz
```

Open [the console](http://127.0.0.1:8080), sign in with ADMIN_KEY and select **新建密钥** (create key). Give it a name, save and copy the one-time token. Use **接口调试** (playground) with model demo, or set FAN_KEY in your shell to that token and run the following command.

```bash
curl http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $FAN_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"demo","messages":[{"role":"user","content":"Hi"}]}'
```

Expect `Echo · Hi`, two input tokens, nine output tokens and $0.000020 of **simulated** spend. Open **密钥管理 → 用量明细** (keys → usage) to verify it. Stop with `docker compose down`. The database volume persists.

![Usage by model](docs/images/usage.png)

## Local development

Windows users with PowerShell 7.2+, Go 1.26+, Node 24 and the PostgreSQL 18 binaries on PATH can run the following script from the repository root. It starts an isolated local database and prints a temporary admin key. Press Ctrl+C to stop.

```powershell
pwsh -NoProfile -File scripts/Start-Demo.ps1
```

For a manual setup, create a dedicated PostgreSQL database. Export DATABASE_URL and ADMIN_KEY (at least 16 bytes) in your shell, run `npm --prefix web ci`, `npm --prefix web run build`, then `go run .`. Use `npm --prefix web run dev` for Vite hot reload. Set TEST_DATABASE_URL to a disposable PostgreSQL database before `go test ./...` to include integration tests.

## Connect a real model

Review [config.yaml](config.yaml) and verify your actual upstream model ID and prices. Set OPENAI_API_KEY and restart the service. Send model `openai` instead of `demo`. For another compatible server, add an alias with its HTTPS base URL, credential environment variable and prices per million tokens. Pass that variable to the container as well. The gateway appends /chat/completions.

Example prices are illustrative. Usage is billed at separate input and output rates, with a reservation before each call. Missing or inconsistent usage returns 502 and requires reconciliation. This teaching project supports non-streaming text only. It does not implement payments, tools, provider discounts or automatic retries. Keep the admin API private.

**Stack** · Go, Gin, GORM, PostgreSQL, Viper, Zap, React, TypeScript, Ant Design ProComponents and Axios.

[Chinese handbook](docs/README.md) · [API](docs/api.md) · [Billing and SQL](docs/billing.md) · [Deployment](docs/setup.md) · [Tests](internal/gateway/router_test.go)
