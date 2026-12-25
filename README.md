# health-connect

1インスタンスで1人分のGoogle Healthデータを収集します。Kubernetesでは、initContainerがGooseのマイグレーションを適用し、CronJobが収集、DeploymentがGraphQL APIを担当します。収集は初回のGoogle同意が完了するまで待機します。

初回連携と再認可の開始には、ZITADELが発行した対象アプリ向けのトークンを使います。所有者向けの画面から `POST /oauth/google/start` を同一オリジンで呼び出し、応答の `authorizationUrl` へブラウザーを遷移させます。Googleの登録済みリダイレクトは同じホストの `/oauth/google/callback` です。初回に確認したGoogle Health IDが固定され、再認可で別のIDが選ばれると拒否されます。

`GET /oauth/google/status` は `awaiting_consent`、`authorized`、`reauthorization_required` を返します。これらの管理用リクエストと `POST /graphql` は、設定されたZITADEL発行者、対象、所有者のトークンを要求します。GoogleトークンはDBに暗号化して保存し、Kubernetesの設定には置きません。

APIとCronJobには同じGoogle OAuthクライアント設定、HTTPSのリダイレクトURL、Secret管理下の32バイトの鍵（Base64形式）を渡します。鍵はDBバックアップと分けて保管してください。鍵を変更すると、過去の鍵で暗号化した認可情報には再認可が必要です。初回からGoogle Health IDを指定する場合は、APIに `EXPECTED_GOOGLE_HEALTH_USER_ID` を渡せます。
