# 错误处理与运行维护

错误格式为 `{"error":{"code":"insufficient_quota","message":"insufficient_quota","type":"gateway_error"}}`。进入上游阶段后响应头带 X-Request-ID，去掉 chatcmpl- 前缀就是 calls 表的 id。

| HTTP / code | 含义 | 可执行检查 |
| --- | --- | --- |
| 400 invalid_request | JSON、角色或参数不受支持 | 去掉额外字段和 stream:true，先发最小 Hi 示例 |
| 400 unknown_model | 别名不存在或路由未启用 | 看「模型与价格」，检查 key_env 的环境变量是否设置并重启 |
| 400 invalid_settings | 设置不完整或范围越界 | 确认 budget_cents 为正整数，传入 enabled |
| 401 invalid_admin_key | 管理员验证失败 | 使用当前进程 ADMIN_KEY，演示脚本重启后会更换 |
| 401 invalid_api_key | 调用 Key 错误或已停用 | 检查 Bearer、前缀和启用状态 |
| 402 insufficient_quota | 可用额度不足以预留 | 降低输出上限、等待在途请求结束或调高额度 |
| 404 key_not_found | 指定 ID 不存在 | 重新读取密钥列表 |
| 429 rate_limit_exceeded | 最近 60 秒内获准次数已达上限 | 等最早的请求移出窗口后再调用 |
| 502 upstream_error | 上游非 200、连接或格式错误 | 复核 URL、上游密钥、模型权限与参数，检查厂商状态 |
| 502 invalid_usage | 用量不可验证 | 对照厂商账单，确认提供完整 usage 与输出限制 |
| 503 db_unavailable | 数据库不可用 | 检查 /healthz、连接池和 PostgreSQL 日志 |
| 503 settlement_failed | 上游可能已经成功但本地记账失败 | 先按请求 ID 核账，避免直接重发 |
| 504 timeout | 上游超过 45 秒 | 检查上游是否接受过请求，决定是否重试 |

## 常见启动问题

- 页面 404 但 /healthz 正常。回到仓库根目录运行 npm --prefix web ci 和 npm --prefix web run build。Go 服务按相对路径读取 web/dist。
- 找不到 psql 或 initdb。核对 `Get-Command psql, initdb, pg_ctl`。Windows 示例路径为 `C:\Program Files\PostgreSQL\18\bin`。
- 手动启动连不上库。先用 `psql -h 127.0.0.1 -U fan -d fan_api` 验证账号。容器中的 localhost 是容器自身，Compose 使用服务名 db。
- 登录后只有 demo。Windows 演示脚本特意隔离真实上游。切换到手动或 Compose 模式，确认变量已传进服务进程。
- 前端开发服务访问 API 出现跨域错误。使用 Vite 代理和相对路径。公开网页应通过自己的后端调用网关。
- 502 没有上游原始错误。网关刻意隐藏上游错误正文和凭证。根据时间、模型和请求 ID 排查，避免将敏感内容复制到日志。

## 数据和凭证

应用日志记录调用 ID、别名和状态。数据库保留 Key 摘要、前缀、名称、用量、价格快照和耗时。没有对话表，真实上游仍会收到消息。备份和截图也应按敏感数据管理。不要把调用 Key 当作用户身份系统。

更换调用 Key 时先新建、切换客户端、验证，再停用旧 Key。更换 ADMIN_KEY 或上游密钥后重启服务。所有已启用调用 Key 共享相同的模型可见范围。生产环境应限制 /admin 入口、启用 TLS、配置访问控制和额外的来源限流。教学项目没有内置公网防护或管理登录尝试次数限制。

## 备份和还原演练

在已有独立开发库上，使用 PostgreSQL 客户端工具备份。备份文件保存在仓库外。只向空的演练库还原，核对账单后再考虑迁移。下例在用户目录中使用新文件名。

```powershell
$dump = Join-Path $HOME ("fan-" + (Get-Date -Format yyyyMMdd-HHmmss) + ".dump")
pg_dump -h 127.0.0.1 -U fan -d fan_api -Fc -f $dump
pg_restore --list $dump
# 先让数据库管理员建立空库 fan_restore 并授权 fan
pg_restore --exit-on-error -h 127.0.0.1 -U fan -d fan_restore $dump
```

示例没有自动删除明细。不要直接清空 calls，否则历史汇总、限流和对账都会不一致。重启后如发现异常 pending，按 [SQL 核账](billing.md) 查历史，并与厂商记录核对。

## 维护这个文档站

文档站与管理台使用独立的依赖。以下命令在仓库根目录执行，Node.js 版本使用 24。开发预览和静态站点都以 `/fan-api/` 为根路径。

```sh
npm --prefix docs ci
npm --prefix docs run dev
# 停止开发服务器后，验证生产构建
npm --prefix docs run build
npm --prefix docs run preview
```

修改 docs 下的 Markdown 即可更新正文。如果增加章节，记得在 [VitePress 配置](../docs/.vitepress/config.mts) 的 sidebar 添加入口。帆船图形来自管理台，构建前会自动复制。架构图和时序图用 Mermaid 语法编写，构建时生成 SVG。

推送到 main 后，[文档工作流](https://github.com/zhangfanhang/fan-api/actions/workflows/pages.yml) 会在文档、帆船素材或部署配置变化时构建并发布。GitHub Pages 只托管生成的静态文件，不运行 Go 服务，也不需要数据库、管理员密钥或上游密钥。不要把真实凭证写入文档示例或截图。

[手册首页](README.md)
