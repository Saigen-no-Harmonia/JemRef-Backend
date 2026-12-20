# JemRef Backend

JemRefのバックエンド(API サーバ)のソースです。

## JemRefについて

JemRefは、和文文献の収集・整理に特化した書誌情報管理ツールです。

https://beta.jemref.com
(利用にはGoogleアカウントが必要です)

JemRefが目指すのは、 **文献を〈忘れない〉、〈見逃さない〉、〈積み残さない〉** ための文献管理ツールです。 その開発を進める動機は、次の3つです。
1. 文系の和文文献に適した文献管理ツールがほしい  
既存の文献管理ツールは、ほとんどが英語圏の文献に最適化されています。
和文文献を重視する研究者にとって、直感的な操作が難しく、書式もフィットしません。
いきおい、文献の見落とし・見忘れ、記録の重複・紛失などのために、貴重な研究時間を無駄にしてしまいます。

2. 書誌情報を記録するだけでなく、文献の収集をサポートする機能がほしい  
文献は年々増加し、質も多様化しています。そのフォローは容易ではありません。
研究者の多忙化や、業績を求める圧力の高まりが、その問題をいっそう複雑にしています。
文献の見逃しや積み残しをなくし、それを適切に評価・整理できるようサポートすることが、研究の質の底上げにつながると考えます。

3. プロ・アマを問わず、本格的に研究できる環境を作りたい  
文系(人文・社会科学)の研究は、民間からの支援を受けづらい分野です。
そのため文系は「大学こそが研究の場」でしたが、研究環境は年々劣化しています。
アマチュア研究者も存在しますが、肩書きがないために受ける不利益が少なくありません。
良質な研究ツールをWeb上で広く提供し、プロ・アマを問わず誰もが本格的な研究に取り組める環境を整えることが、文系研究の存続・発展にとって重要と考えます。


利用想定者は研究者ですが、ゆくゆくは色々な人の知識を共有するハブとなるよう機能拡充できればと思います。
頂戴したご意見は、プロダクト版の開発に役立てます。

※本リポジトリはバックエンドサーバとなります。  
フロントエンドサーバのソースは下記の通りです。  
https://github.com/Saigen-no-Harmonia/JemRef-Frontend

## 使用した技術等

| 分類 | 技術等 |
|---|---|
| 言語 | Go(バージョンは `go.mod` 参照) |
| Webフレームワーク | [gin](https://github.com/gin-gonic/gin) |
| 認証 | Firebase Authentication|
| DB | MySQL 8.0 |
| APIドキュメント | Swagger([swag](https://github.com/swaggo/swag))|
| テスト | `go test` / [testcontainers-go](https://golang.testcontainers.org/)(DB統合テスト) |
| CI | GitHub Actions(テスト / govulncheck / Swagger UI のデプロイ) |

## システム構成

```
ブラウザ ──▶ フロントエンド(Vercel) ──▶ JemRef Backend(AWS) ──▶ MySQL
```

## ディレクトリ構成

```
.
├── cmd/server/          # エントリポイント・ルーティング・依存の配線
├── internal/
│   ├── domain/          # ドメインモデル・値オブジェクト
│   ├── usecase/         # ビジネスロジック
│   ├── repository/      # リポジトリのインターフェース等
│   ├── infrastructure/  # リポジトリの実装(MySQL / Firebase)
│   ├── handler/         # gin ハンドラ・リクエスト/レスポンスDTO
│   ├── middleware/      # 認証・ロガー等
│   ├── apperr/          # エラー台帳
│   ├── api/             # エラー → HTTPレスポンスの変換
│   ├── config/          # 環境変数の読み込み
│   ├── context/         # gin.Context に格納する値の操作
│   └── testutil/        # テスト用ヘルパ・モック
└── sql/                 # DDL(ddl.sql)・マスタデータ(seed.sql)
```


## ローカル開発

### 前提

- Go(`go.mod` 記載のバージョン)
- Docker(DB統合テストで MySQL コンテナを起動するため)
- MySQL 8.0
- [Firebase CLI](https://firebase.google.com/docs/cli)(Auth Emulator を使うため)
- swag(Swagger 定義を再生成する場合): `go install github.com/swaggo/swag/cmd/swag@latest`

### セットアップ

```sh
# 1. 環境変数を用意
cp .env.example .env
# .env の DB_* / API_KEYS 等を自分の環境に合わせて編集

# 2. スキーマとマスタデータを投入
mysql -u <user> -p <db_name> < sql/ddl.sql
mysql -u <user> -p <db_name> < sql/seed.sql

# 3. Firebase Auth Emulator を起動(Auth: 9099 / Emulator UI: 9199)
firebase emulators:start

# 4. サーバを起動(既定: 127.0.0.1:8080)
make run
```

動作確認:

```sh
curl http://127.0.0.1:8080/api/v0/health
```

### 環境変数

雛形は [.env.example](.env.example) 。

| 変数 | 必須 | 説明 |
|---|---|---|
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASS` / `DB_NAME` | ○ | MySQL の接続情報 |
| `LOG_LEVEL` | ○ | `DEBUG` / `INFO` / `WARN` / `ERROR` |
| `API_KEYS` | ○ | 許可する API キー |
| `ENV` | | `local` 以外は本番扱い(既定: `release`) |
| `APP_ADDR` | | 待ち受けアドレス(既定: `127.0.0.1:8080`) |
| `TRUSTED_PROXIES` | | 信頼するプロキシ(カンマ区切り) |
| `FIREBASE_CREDENTIALS_FILE` | `local` 以外で○ | サービスアカウントの認証情報ファイル |
| `FIREBASE_AUTH_EMULATOR_HOST` | | Auth Emulator の接続先(`ENV=local` のときのみ設定可) |
| `GOOGLE_CLOUD_PROJECT` | | Emulator 使用時のプロジェクトID |

## コマンド

| コマンド | 内容 |
|---|---|
| `make run` | ローカル起動 |
| `make test` | 全テスト実行(Docker 必須) |
| `make test-repository` | DB統合テストのみ実行 |
| `make cover-<pkg>` | カバレッジ計測(`record` / `usecase` / `handler` / `middleware` / `api`) |
| `make show-cover` | カバレッジを HTML で表示 |


## CI

| ワークフロー | トリガ | 内容 |
|---|---|---|
| `test.yml` | push / pull_request | `go test ./...`(DB統合テストを含む) |
| `vulncheck.yml` | push / pull_request | `govulncheck ./...` |
| `docs.yml` | `main` への push | Swagger 定義を生成し GitHub Pages へデプロイ |

## ライセンス

Copyright (c) 2026 Saigen-no-Harmonia. All rights reserved.

本リポジトリのソースコードの複製・改変・再配布は許諾していません。
