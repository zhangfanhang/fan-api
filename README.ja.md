<p align="center"><img src="web/public/logo.svg" width="108" height="108" alt="fan-api"></p>
<h1 align="center">fan-api</h1>
<p align="center"><a href="https://zhangfanhang.github.io/fan-api/">オンライン手順書（中国語）</a></p>
<p align="center"><a href="README.md">English</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ru.md">Русский</a> · <a href="README.ja.md">日本語</a></p>

**フロントエンド開発者が Go を学ぶためのモデルゲートウェイです。** React のフォームから PostgreSQL のトランザクションまで、1 件のリクエストを追いかけて利用額を検算できます。ローカルのシミュレーターには外部サービスのアカウントが不要です。

![fan-api のログイン画面](docs/images/login.png)

## 主な機能

- OpenAI とその互換サービスを `POST /v1/chat/completions` から呼び出し、モデルを別名で切り替えます。
- キーごとに累計利用額の上限（米ドル）と直近 60 秒間のリクエスト上限を設定できます。キーの無効化も可能です。
- モデル別の呼び出し回数、入出力トークン数、呼び出し時の単価、応答時間、利用額を確認できます。メッセージ本文はデータベースに保存しません。
- 管理画面は簡体字中国語です。以下では画面のラベルを併記しています。

## Docker Compose で起動する

```bash
git clone https://github.com/zhangfanhang/fan-api.git
cd fan-api
cp .env.example .env
```

.env の POSTGRES_PASSWORD と ADMIN_KEY に、それぞれ異なるランダムな 16 進文字列を設定します。`openssl rand -hex 32` を 2 回実行すると生成できます。ローカルで試す場合、OPENAI_API_KEY は空欄にします。

```bash
docker compose up -d --build
curl http://127.0.0.1:8080/healthz
```

[管理画面](http://127.0.0.1:8080) に ADMIN_KEY でログインし、**新建密钥**（キーの新規作成）を選択します。名前を入力して保存し、一度だけ表示される呼び出し用キーをコピーしてください。

**接口调试**（API テスト）で demo を選び、`Hi` を送信します。ターミナルから試す場合は、発行したキーを環境変数 FAN_KEY に設定して次のコマンドを実行します。

```bash
curl http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $FAN_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"demo","messages":[{"role":"user","content":"Hi"}]}'
```

応答は `Echo · Hi` です。入力 2 トークン、出力 9 トークンで、シミュレーション上の利用額は $0.000020 です。**密钥管理 → 用量明细**（キー管理 → 利用明細）で確認できます。`docker compose down` で停止してもデータベースのボリュームは残ります。

![モデル別の利用明細](docs/images/usage.png)

## ローカル開発

Windows では PowerShell 7.2 以上、Go 1.26 以上、Node.js 24、PostgreSQL 18 のコマンドを PATH に登録します。リポジトリのルートで次のスクリプトを実行すると、専用データベースが起動し、一時的な管理キーが表示されます。Ctrl+C で停止します。

```powershell
pwsh -NoProfile -File scripts/Start-Demo.ps1
```

手動で起動する場合は専用の PostgreSQL データベースを用意し、環境変数 DATABASE_URL と ADMIN_KEY（16 バイト以上）を設定します。`npm --prefix web ci`、`npm --prefix web run build`、`go run .` の順に実行します。画面の開発には `npm --prefix web run dev` が使えます。結合テストは TEST_DATABASE_URL にテスト専用の接続先を設定してから `go test ./...` を実行します。

## 実際のモデルを接続する

[config.yaml](config.yaml) でモデル ID と単価を確認します。OPENAI_API_KEY を設定してサービスを再起動し、openai を選択します。他の互換サービスでは、別名、HTTPS のベース URL、キーを格納する環境変数名、100 万トークンあたりの入出力単価を追加します。コンテナにも環境変数を渡してください。末尾の /chat/completions は自動で追加されます。

サンプルの価格は説明用です。利用枠を一時確保し、応答の usage に基づいて精算します。利用量を検証できない場合は 502 を返すため、手動で照合してください。対応範囲は非ストリーミングのテキスト会話です。決済、ツール呼び出し、自動再試行は含みません。管理 API の公開範囲を制限してください。

[中国語の手順書](docs/README.md) · [API](docs/api.md) · [料金計算と SQL](docs/billing.md) · [テスト](internal/gateway/router_test.go)
