# 運用手順

## 構成の概要

`health-connect`は1インスタンスで1人のGoogle Healthデータを収集してPostgreSQLへ保存し、GraphQL APIとGrafana用Viewを提供する。

- `initContainer`(`migrate up`): `health_connect`ロールでGooseマイグレーションを適用する
- `Deployment`(`run`): `health_connect_runtime`ロールでGraphQL APIとGoogle OAuth認可エンドポイントを提供する
- `CronJob`(`collect`): 15分間隔で`health_connect_runtime`ロールを使いGoogle Health APIからデータを収集する
- `Grafana`: `health_connect_grafana`ロールで`analytics`スキーマのみを参照する

## 環境変数

| 変数名 | 必須 | 用途 |
|---|---|---|
| `DATABASE_URL` | 必須 | PostgreSQL接続文字列。APIとCronJobには`health_connect_runtime`ロールを渡し、マイグレーションには`health_connect`ロールを渡す |
| `OIDC_ISSUER` | API | ZITADELの発行者URL(`https://auth.walnuts.dev`) |
| `OIDC_AUDIENCE` | API | ZITADEL OIDCアプリケーションのクライアントID |
| `EXPECTED_OWNER_SUBJECT` | API | 所有者のZITADELユーザーID |
| `GOOGLE_CLIENT_ID` | API/CronJob | Google Auth Platformで作成したOAuthクライアントID |
| `GOOGLE_CLIENT_SECRET` | API/CronJob | Google Auth Platformで作成したOAuthクライアントシークレット |
| `GOOGLE_REDIRECT_URL` | API/CronJob | 登録済みのHTTPSコールバックURL(`https://health-connect.walnuts.dev/oauth/google/callback`) |
| `GOOGLE_TOKEN_KEY` | API/CronJob | リフレッシュトークン暗号化用の32バイト鍵(Base64形式) |
| `EXPECTED_GOOGLE_HEALTH_USER_ID` | 任意 | 初回認可時からGoogle Health IDを固定したい場合に指定する |
| `SYNC_HISTORY_START` | 任意 | 過去データ取得の下限日(既定値: `2007-01-01`) |

## Google OAuth初回設定

Google Auth PlatformでOAuthクライアント(Webアプリケーション)を作成し、リダイレクトURIに`https://health-connect.walnuts.dev/oauth/google/callback`を登録する。要求する読み取りスコープは次のとおり。

- `https://www.googleapis.com/auth/googlehealth.activity_and_fitness.readonly`
- `https://www.googleapis.com/auth/googlehealth.health_metrics_and_measurements.readonly`
- `https://www.googleapis.com/auth/googlehealth.sleep.readonly`
- `https://www.googleapis.com/auth/googlehealth.nutrition.readonly`
- `https://www.googleapis.com/auth/googlehealth.profile.readonly`
- `https://www.googleapis.com/auth/googlehealth.settings.readonly`
- `https://www.googleapis.com/auth/googlehealth.ecg.readonly`
- `https://www.googleapis.com/auth/googlehealth.irn.readonly`
- `https://www.googleapis.com/auth/googlehealth.location.readonly`

作成したクライアントIDとシークレットは1Passwordへ登録し、Kubernetesの`ExternalSecret`経由で渡す。

## 初回認可と再認可

1. 所有者のZITADELアクセストークンを使って`POST /oauth/google/start`を呼び出す。
2. 応答の`authorizationUrl`へブラウザーで遷移し、Googleの同意を完了する。
3. `GET /oauth/google/status`が`authorized`を返すことを確認する。

初回認可で確認されたGoogle Health IDは`health.provider_accounts`に固定される。再認可で別のGoogleアカウントが選択された場合はHTTP 403で拒否され、既存の認可情報とデータは保護される。

## 暗号化鍵ローテーション

`GOOGLE_TOKEN_KEY`を変更すると、変更前の鍵で暗号化されたリフレッシュトークンは復号できなくなる。鍵はDBバックアップと別系統で保管する。鍵を変更した後は、所有者による再認可(`POST /oauth/google/start`)を実行して新しい鍵でリフレッシュトークンを保存し直す。

## バックアップと復元

PostgreSQLデータベースはCloudNativePGのScheduledBackupで暗号化バックアップされる。復元時は`health_connect`データベースと`ops.google_credentials`、`health.provider_accounts`が復元されることを確認し、同期開始前に`EXPECTED_GOOGLE_HEALTH_USER_ID`または`health.provider_accounts.external_subject`が所有者本人と一致することを確認する。

## データ削除

全データを削除する場合は、先にCronJobを一時停止し、Googleアカウント側でアプリ認可を取り消してから、`health`、`ingest`、`ops`スキーマのデータを削除する。削除ログには健康値やレコードIDを含めない。

## Beta APIの利用リスク

`skin-temperature-sensors`はGoogle Health API `v4beta`を利用する。仕様変更でレスポンスに未知フィールドが追加された場合、レコードは`ingest.quarantine`へ隔離され、`ops.coverage`に`schema_error`として記録される。他のデータ型の同期は継続する。
