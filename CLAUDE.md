# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## プロジェクト概要

JemRef(和文文献の収集・整理に特化した書誌情報管理ツール)のバックエンド。Go + gin。Firebase Authでの認証、MySQLでの永続化、Swaggerでのドキュメント公開を行う。

## コマンド

```sh
make run                 # go run ./cmd/server でローカル起動
make test                # go test ./...
make test-repository     # DB統合テストのみ(./internal/infrastructure/db)
make swagger             # swag init でSwagger定義を再生成(要: go install github.com/swaggo/swag/cmd/swag@latest)
make docs                # public/docs/api/ にSwagger UI一式を配置
make cover-<pkg>         # record/usecase/handler/middleware のカバレッジ計測 + go tool cover -func
make show-cover          # cover.out をHTMLで表示
```

`internal/infrastructure/db` 配下のテストは `testcontainers-go` で実MySQLコンテナを起動する統合テストのため、**Dockerが起動している環境が必須**(`go test ./...` はここも含む)。`sql/ddl.sql` を読み込んでスキーマを作成する(`internal/infrastructure/db/main_test.go`)。

ハンドラのSwaggerアノテーション(`// @Summary` 等)を変更したら `make swagger` で `docs/` を再生成する。

## 環境変数

`internal/config` の `Load()` が `godotenv` で `.env` を読み込む。雛形は `.env.example`。**起動に必須となる変数が未設定であれば `log.Fatalf` で即座にプロセスが落ち**、そうでなければ本番設定（安全側）に倒す。
- 必須: `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASS` / `DB_NAME` / `LOG_LEVEL` / `API_KEYS`(カンマ区切り。キー入れ替え中は新旧を並べる。空要素のみも起動失敗)
- 任意: `ENV`(既定 release。local 以外は本番扱い: JSONログ + gin release モード)/ `APP_ADDR`(既定 127.0.0.1:8080)/ `TRUSTED_PROXIES`(カンマ区切り。未設定ならどのプロキシも信頼せず、ClientIP() は接続元のIPになる)
- Firebase: `FIREBASE_CREDENTIALS_FILE`(サービスアカウントの認証情報ファイル。`option.WithAuthCredentialsFile` で渡す)/ `FIREBASE_AUTH_EMULATOR_HOST`(Admin SDKが直接参照。ローカルはエミュレータ接続)/ `GOOGLE_CLOUD_PROJECT`(Emulator使用時のみ必要。本番は認証情報ファイルから読まれる)。
  - `ENV=local` 以外では `FIREBASE_AUTH_EMULATOR_HOST` の設定を禁止し(署名のないトークンを受け入れてしまうため)、`FIREBASE_CREDENTIALS_FILE` を必須とする。違反は `Load()` が `ErrEmulatorNotAllowed` / `ErrFirebaseCredentialsRequired` を返して起動を止める(`log.Fatalf` ではなく error で返すのはテスト可能にするため)。ファイルの存在・形式は起動時の `app.Auth()` で検証される。
- Swagger UI(`/swagger/*any`)は `ENV=local` のときだけ登録する(公開用ドキュメントはGitHub Pages)。

`ENV=local` のとき、ログは `tint` の人間可読形式。それ以外はJSON形式(`internal/middleware/logger.go`)。`LOG_LEVEL` は `DEBUG` / `WARN` / `ERROR` を解釈し、それ以外(未知の値・空文字)は `INFO` にフォールバックする。

## CI

- `.github/workflows/test.yml`: push / pull_request で `go test ./...`。**DB統合テストもCIで実行される**ため、CIでだけ落ちる差異(時刻の丸め等)に注意。
- `.github/workflows/docs.yml`: `main` へのpushで `make swagger` を実行し、Swagger UIをGitHub Pagesへデプロイ。

## アーキテクチャ

レイヤードアーキテクチャ。DIコンテナは使わず `cmd/server/main.go` 内の `newXxxHandler`/`newXxxUsecase` 関数で手動配線している。

```
handler (gin) → usecase → repository (interface) → infrastructure/db (実装)
```

- **internal/domain**: 純粋なドメインモデル・値オブジェクト(`record`, `user`, `policy`, `id`)。
  - 列挙的な値オブジェクトの多く(`record.ReadStatus`, `record.ContributorRole`, `record.RecordType`, `record.RecordField`, `policy.PolicyType`)は `type Xxx string` + id⇔値のマップで実装され、`GetId()` / `XxxFromId()` / `IsValid()` を持つ。`XxxFromId()` は未知のidに対して `panic` する — **呼び出し側が事前に `IsValid()` で検証していることを前提とした設計**(不変条件違反はバグとして落とす方針)。
  - `user.PolicyAgreementStatus` はこの型に当てはまらない例外で、id変換を持たず `ChkAgreementStat(agreedVer, latestVer)` で状態を判定するだけ。
  - NULL許容カラムに入れる値オブジェクトは `(*ReadStatus).GetNullableId()` のように「未設定(nil)なら nil を返す」メソッドを domain 側に置き、repository はそれを渡すだけにする。
  - `record.ContributorRelation` は `ContributorEntry` と `ContributionEntry` のペア(両テーブルは現状1:1で登録し、名寄せはしない)。
- **internal/repository**: リポジトリのインターフェース、共通 sentinel error(`ErrNotFound`, `ErrDuplicateEntry`)、トランザクション抽象(`tx_manager.go` の `TxManager`、`dbtx.go` の `DBTX`)を定義。実装は `internal/infrastructure/db`(`database/sql` を使った実MySQL実装)。
  - 更新処理は usecase が `txManager.WithTransaction(ctx, func(ctx, tx) error {...})` で囲み、repository は `*sql.DB` ではなく常に引数の `tx repository.DBTX` に対して実行する(テストでは `*sql.DB` をそのまま渡せる)。`TxManagerImpl` は `defer tx.Rollback()` + 正常終了時 `Commit()`。
  - SQLは `*_query.go`(`user_query.go` / `record_query.go` 等)にパッケージレベルの const として置く。一括INSERTは固定部分(`xxxQueryBase`)と1行分のプレースホルダ(`xxxQueryValues`)に分け、`buildBulkInsertQuery(base, values, rows)` で展開する。
  - **カラムは明示列挙し、SQLのプレースホルダ順と `args` の順序を一致させる**(SQLと引数が別ファイルになるため、ズレてもコンパイルエラーにならない。全カラムを検証する統合テストが唯一の防波堤)。
- **internal/usecase**: ビジネスロジック。インターフェースは `interface.go`、実装は `*_impl.go`、入出力DTOは `usecase/dto`、独自の sentinel error は `usecase/errors.go`。
- **internal/handler**: ginハンドラ。リクエスト/レスポンスDTOは `handler/dto`、独自の sentinel error は `handler/error.go`、ルートパラメータ名は `handler/params.go`、bindエラーの変換は `handler/binding.go`。
- **internal/middleware**: 各ミドルウェア固有の sentinel error は同ディレクトリの `error.go`。
  - `auth.go`: `FirebaseAuth`(IDトークン検証 → email/firebaseUid をcontextへ)、`ChkUnregistered`(会員登録APIで「未登録であること」を検証)、`FindCurrentUser`(DBからユーザを引いて internal uid / public uid をcontextへ。退会済みならFirebaseユーザを削除して中断)、`RequireRecentAuth`(最終サインインが `recentAuthMaxAge` 以内であることを検証。現在は `DELETE /users` 専用で、`router.go` の `recentAuth` グループ経由で適用)。見るのは `iat` ではなく `auth_time`(`iat` はSDKのトークン更新で本人操作なしに新しくなるため)。超過時にはフロントが再認証して再送する。
  - `api_key.go`: `ApiKeyAuth`(`X-API-Key` ヘッダが `API_KEYS` のいずれかと一致することを検証。呼び出し元がVercelサーバであることの確認で、ユーザ認証とは別)。`/api/v0/health` と `/swagger` 以外の全ルートに、`router.go` の `api` グループ経由で適用する。新しいルートグループは `api` から派生させること。
  - `body_limit.go`: `BodyLimit`(ボディ上限。`router.go` の `maxRequestBodyBytes`=1MiB を `api` グループに `ApiKeyAuth` の後で適用)。Content-Length超過はボディを読まずに `E0027`(413)。Content-Length不明時は `http.MaxBytesReader` で読み込みを打ち切り、ハンドラの `toBindingError` が `*http.MaxBytesError` を同じ `E0027` に変換する。
  - `logger.go`: リクエストログ。`/api/v0/health` はログ対象外。テストからログ出力先を差し替えられるよう `CommonLoggerWithWriter(cfg, io.Writer)` を用意し、`CommonLogger(cfg)` はその `os.Stdout` 版。
- **internal/context**: gin.Context に格納する値のキー定数(`keys.go`)と、型安全に取り出す `GetUserId`/`GetFirebaseUid`/`GetPublicUid`/`GetEmail`(`auth.go`)。ミドルウェアが `c.Set` し、以降のハンドラ/ミドルウェアがこれらのgetterで読む。
- **internal/apperr**: アプリケーションエラーの表現。コードと公開メッセージの台帳(`catalog.go`)と `Def`/`Error` 型(`apperr.go`)。どの層からも参照されるリーフパッケージで、HTTPもginも知らない。
- **internal/api**: エラーをHTTPレスポンスへ変換する層。`error.go`(`ApiError` と `Kind`→HTTPステータスの対応)と `error_handler.go`(`ErrorHandler()` ミドルウェアと `toApiError`)。

### 書誌の用語(「親」「子」を使わない)

`e_records` は `CONTAINER_ID` で自己参照するため「親子」と呼ぶと、書誌に紐づく別テーブル(貢献/URL/メモ/項目値)の「子」と混同する。次の3語を使い分け、**「親」「子」「parent」「child」はコード・コメント・テスト名のいずれでも使わない**。

- **コンテナ / 収録物**(`Container`): 他の書誌を収録する側(雑誌・編著書)。`CONTAINER_ID` が指す先。収録物を単体で削除・参照する要求は `CountActiveArticles > 0` で404に寄せる。
- **書誌**(`Article`): コンテナに収録される側。`RecordType.IsArticle()` が真になるのは雑誌記事・編著書記事だけで単著書は含まないため、**日本語では「記事」と呼ばず「書誌」**(対比が必要な箇所のみ「対象書誌」)とする。
- **構成要素**(`Components`): 書誌に紐づく別テーブルの行(貢献/URL/メモ/項目値)。`SelectComponents` で一括取得し、同じentryに2回呼ぶと重複する。

「雑誌記事」「編著書記事」は書誌タイプの固有名詞(`m_record_types.DISPLAY_NAME`)なのでそのまま使う。

### エラーハンドリングの流れ

各レイヤーは `c.Error(err)` で gin の `c.Errors` にエラーを積むだけで、HTTPステータスやレスポンス形式を意識しない。最後に `internal/api.ErrorHandler()`(ginミドルウェア)が `c.Errors.Last()` を見てHTTPレスポンスに変換する。

エラーは**1つの値で3つの読み手に応える**(`internal/apperr`)。

| 読み手 | 情報 | 出力先 |
|---|---|---|
| フロント | `Def.Code`(`E0009` 等) | レスポンス |
| エンドユーザ | `Def.Message` | レスポンス |
| 運用者 | `Error()`(ログ用の詳細) | リクエストログの `errors` |

- **`internal/apperr/catalog.go` が、フロントへ公開するエラーコードと文言の唯一の正**。他にコード・メッセージを定義する場所はない(Swaggerにもコードの値は出ず、`dto.ErrorResponse` の形だけが載る)。`Def` は必ず `def(kind, code, message)` 経由で宣言し、`All()` に自動登録される(直接 `Def{...}` と書くと不変条件テストの対象から漏れる)。
- `Kind` は意味的な分類で、**HTTPステータスを知るのは `internal/api` だけ**(`kindToStatus`)。つまりステータスは「台帳の `Kind`」×「`kindToStatus`」で決まる。
- 各レイヤーの `errors.go` は台帳を参照して sentinel を定義する。公開メッセージがそのまま原因の説明になるなら `Xxx.Err()`、ログに別の詳細を残すなら `Xxx.New("詳細")`。**認証失敗の5件が `Unauthorized.New(...)` で同じ `E0001` を共有する**ように、N:1の集約は台帳の共有で表現する。
- `internal/api` に**変換表はない**。`errors.As` で `*apperr.Error` を取り出すだけで、`apperr.Error` でないエラー(想定外の失敗)は内容を漏らさず500に寄せる。

新しいエラーを追加する際の流れ(**テストの修正は不要**):
1. `internal/apperr/catalog.go` に `def(...)` で1行追加(コードは連番)
2. 発生元のレイヤーの `errors.go` に `apperr.Xxx.Err()` または `apperr.Xxx.New("ログ用の詳細")` で sentinel を定義

テストは台帳を走査する作りにしてあるため、エラーを増やしても追随する。`Kind` の書き忘れは `KindUnspecified`(ゼロ値)として `apperr` の不変条件テストが検出する(実行時は `kindToStatus` の `default` で500に倒れる)。意図して500にする場合は `apperr.Internal` を使い、意図を明示する。

**コードとHTTPステータスの対応(`E0009` は400 等)はテストで固定していない。** 期待値を台帳から読むとトートロジーになるため、台帳側は構造的な不変条件(Kind設定済み・コード一意・形式・メッセージ非空)のみを検証し、対応の妥当性はレビューと実機確認で担保する方針。


### ミドルウェアの登録順序に依存関係がある

`cmd/server/main.go` の `setupMiddleware`: `gin.Recovery()` → `middleware.CommonLogger(cfg)` → `api.ErrorHandler()` の順で登録すること。Loggerは `c.Next()` でハンドラチェーンの完了を待ってからログ出力するため、ErrorHandlerより先に登録し、後続で確定するレスポンス内容(ステータスコード等)を拾えるようにする必要がある。

## テストの型

### ファイルの分け方(全レイヤー共通)

- メソッドごとに `<実装>_<メソッド>_test.go` に分ける(`record_handler_create_test.go` / `record_usecase_list_test.go` / `record_repository_delete_test.go`)。共通の定数・ヘルパ(handlerは `RegisterRoutes` のテストも)は `<実装>_test.go` に置く。
- 目安は1ファイル500行以内。超えるときは観点で分ける(`record_handler_create_error_test.go` / `record_handler_list_response_test.go` / `record_repository_list_order_test.go`)。ただし、ケースのデータが大半でフィクスチャを正常系・異常系で共有する usecase のファイル(`record_usecase_{create,update,list}_test.go`)は分けない。

### 表とサブテスト(handler / usecase / middleware / domain)

- テーブル駆動 + `t.Run`。サブテスト名は日本語で `正常_xxx` / `異常_xxx` だけを使う。
  - 「準正常」は使わない。エラーを返さないなら `正常_` にし、何が特殊かを名前とコメントに書く(`正常_Firebaseユーザ削除に失敗しても成功を返す`)。
  - メソッド名は関数名にあるので、サブテスト名に `CreateUser_` のような接頭辞を付けない。
- テスト関数は観点ごとに分け(`Test<型>_<メソッド>_<観点>`)、表には観点に必要なフィールドだけを置く。
- `expectError bool` は置かない。異常系かどうかは `expectedErrorBody != nil` で判定する。
- ポインタの期待値は `testutil.Ptr(v)` で作る(型ごとのヘルパや、`&x` を取るためだけのローカル変数を作らない)。
- 異常系が「どの repository 呼び出しが失敗するか」で分かれるときは、正常系と同じ準備に失敗を1つ注入するフィールド(`selectErr` / `termsErr`、呼び出し順に返す `createErrs []error` 等)で表す。

### handler

- 観点は `_正常`(リクエスト→usecase入力の変換、レスポンスの組み立て)/ `_異常`(入力不正。usecaseを呼ばない)/ `_usecaseエラー`(usecaseのエラーを包み直さずに伝播する)。「usecaseが呼ばれたか」は観点で決まるため、表のフィールドにせず実行部で検証する。
- gin.Context の組み立てと実行は `serveRecord` / `serveUser` に任せる(土台は `helper_test.go` の `newTestContext` / `newJsonRequest` / `assertHandlerError`)。contextの値は既定で正しく入り、取得失敗のケースだけ `recordCtx{omitInternalUid: true}` のように明示する(ゼロ値を「取得失敗」の意味に使わない)。
- json tag と binding の挙動を検証するテストでは、リクエストボディを生のJSON文字列で渡す。

### usecase

- 観点は `_正常` / `_異常`。
- record は、ケースの型 `recordXxxCase`、ケースの定義 `recordXxxCases() (normal, abnormal)`(フィクスチャを両方で共有する)、実行部 `runRecordXxxCase` の3つで構成する。
- user は、mockを `newGeneralRepoMock` / `newSelectUserRepoMock` 等のビルダで作り、ケースごとに直書きしない。

### infrastructure/db

- モックを使わず testcontainers-go で実MySQLを起動する統合テスト。テーブル駆動にせず、`TestUserRepository_Create_正常` のように**1ケース1関数**でケース名を関数名に含める。
- `sql/seed.sql`(マスタ。本番と同じものを使う) → `testdata/*.sql`(フィクスチャ)の順に読み込む。repositoryは `ctxutil.GetApiId` でAPI IDを取り出すため、**ctxにAPI IDを入れないとpanicする**(`newRecordTestCtx(apiId)` を使う)。検証はDBの生値を保持する行構造体(`testutil/record_db_helper.go`)で行う(NULLと空文字を区別するため)。「更新されないこと」を検証する行は、フィクスチャで `UPD_PG='already_deleted'` のように判別できる値にしておく。
- `testutil.CleanUpTables` は `e_records` が `CONTAINER_ID` で自己参照FKを持つため、**単一コネクション上で `FOREIGN_KEY_CHECKS` を一時解除**して削除する(セッション単位の設定なのでプール越しの `db.Exec` では効かない)。

### モックと sentinel error

- モック(`internal/testutil/mock`)は `MockXxx` に `XxxFunc func(...) (...)` を持たせ、呼び出し記録を残してから `XxxFunc` に委譲する。**repository系**は1リクエストで複数回呼ばれうるためカウンタを `int` とし、引数は `CreatedEntries` / `DeletedRecordIds` のように呼び出し順のスライスで保持する。**usecase系**は1リクエスト1回なのでカウンタは `bool`、引数は `LastXxxInput` と、handlerが渡したcontextを検証する `LastCtx`。
- `var _ repository.Xxx = (*MockXxx)(nil)` でインターフェース適合を固定できるのはrepository系のみ(usecase系は `internal/usecase` のテストが `internal/testutil/mock` をimportしているためimport cycleになる)。
- 各レイヤーに `ErrTestUnexpected` という専用の sentinel error を設置し、「分岐でカバーしていない予期しないエラー」のテストに使う。

### 結合テスト(実機確認)

- 起動中のサーバと Auth Emulator に対して API を呼ぶスクリプトを `test/api/<API ID>/` に置く(`setup.py` でデータ作成、`cases.py` で実行、手順とデータは `README.md`)。DBは直接触らず、登録系のAPIでデータを作る。

## 守ること
- 実装を進める場合は次のステップで行い、ステップごとに確認を求める。**1. 実装方針と処理ステップの提示** 指示をもとに、既存ドキュメントから実装・修正方針と影響範囲を洗い出した後、推奨度の高い処理ステップ案を提示。**2. テストケースの整理・提示** 修正方針をもとに、handler, usecase, repositoryのユニットテストケースを示す。**3. プログラム実装** 方針に基づきプログラムを実装する。**4.ユニットテスト実装** 先に示したテスト方針に基づき、ユニットテストを実装する。テストはhandler, usecase, repositoryごとに実装し、都度確認を求める。
- **ログ用の詳細(`apperr.Xxx.New(...)` / `fmt.Errorf`)にメールアドレスを含めない**(プライバシーポリシーとの整合)。識別子は firebase uid / internal uid を使う。`middleware/logger.go` の `maskEmailAttr` が文字列属性中のメールアドレス形式を伏せるが、これは混入時の安全網であって前提にしない。
- エラーの比較は常に `errors.Is` を使う。テストのエラー検証も `assert.ErrorIs(t, actualErr, tt.expectedErrorBody)`。
- **DB往復した `time.Time` の比較は `assert.WithinDuration(t, expected, actual, time.Microsecond)` を使う**(`assert.True(t, a.Equal(b))` は不可)。MySQLのカラム精度による丸めで、ローカルでは通ってもCI環境でだけ失敗することがある(実績: コミット `6c571e6`)。DBが生成する `INS_DT`/`UPD_DT` は実行時刻との比較になるため `3*time.Second` を許容する。
- **日時はUTCで保存する。** `infrastructure.DsnParams` の `loc=UTC` と `time_zone='+00:00'` で接続単位にUTCへ固定しており(サーバの `system_time_zone` がJSTでも上書きされる)、テストも同じパラメータで接続する。SQLでは `now()` ではなく `UTC_TIMESTAMP(6)` を、Goでは `time.Now().UTC()` を使う。
- `XxxFromId()` 系を呼ぶ前に `IsValid()` で検証する(未知のidは `panic` する)。
- 必須チェックはDTOの `binding` タグに寄せ、ハンドラに手書きしない。リクエストDTOの `binding:"required"` が必須制約の**単一の正**(Swaggerの `required` も同じタグから生成される)。ハンドラは bind 失敗を `toBindingError(err, 対応表)`(`handler/binding.go`)で専用 sentinel に翻訳するだけにし、手書きの空文字チェックは置かない。対応表は `map[構造体フィールド名]error` をハンドラごとに定義する(`createRecordRequiredErrors` 等)。キーは `validator.FieldError.StructField()`。複数フィールドが同時に未入力のとき返るエラーはフィールド宣言順に従う。
