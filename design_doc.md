# デザインドキュメント（未知語復習アプリ）

## 1. 目的とスコープ
- 本ドキュメントは、`user_prd.md` のユーザー視点PRDをもとに、Go製バックエンドとFlutterモバイルアプリでMVP〜初期拡張を実装するための技術設計方針を定義する。
- 初期開発（個人開発規模）で実現すべきアーキテクチャ、データモデル、API、AI生成フロー、運用体制を明確にし、将来の拡張（通知、人気単語共有、課金）に備える。

## 2. 要件サマリ
- **必須体験（MVP）**
  - 単語のみの登録からAIが英語説明・日本語訳・例文を自動生成。
  - 復習キューで10問前後のゲーム的クイズ（穴埋め / 説明→単語回答）。
  - スコアと日次ストリークでモチベ維持。
- **初期拡張（MVP+）**
  - ローカル通知リマインダー、週次サマリー。
  - 人気単語ランキング共有とキュー取り込み。
  - 追加ゲームモード、バッジ。
  - 課金による再生成枠・追加分析など。
- **非機能要件**
  - 低コスト運用（単一インフラ、API呼び出しの制御・キャッシュ）。
  - 継続利用計測（セッション回数、ストリーク）。
  - コンテンツ安全性（スパム／不適切語の排除、通報・ブロック）。

## 3. ユースケース & 体験フロー
1. ユーザーがスマホアプリで未知語を入力（単語必須、任意でタグ・補足）。
2. バックエンドが生成ジョブを登録し、非同期でAI（LLM API）に英語説明・日本語訳・例文をリクエスト。
3. 生成完了後、カードが復習キューへ入り、ステータス更新をアプリにプッシュ（ポーリング／WebSocket）。
4. ユーザーはクイズセッションを開始し、結果に応じてカードの間隔が更新される。
5. スコア・ストリークが更新され、進捗と軽量サマリーがアプリで表示される。
6. MVP+では、人気単語や通知、週次メール／アプリ内レポートが追加される。

## 4. 全体アーキテクチャ
- **クライアント**：Flutterモバイルアプリ（初期はAndroid優先、iOS対応を見据える）。
  - Riverpod or Blocで状態管理、Dio/HTTPパッケージでAPI通信、SQLite（Floor/Drift）でオフラインキャッシュ。
- **APIバックエンド**：Go（Echo/Fiberなど軽量フレームワーク）。
  - 認証、語彙データ管理、復習ロジック、スコアリング、人気単語集計、AIジョブ管理を担当。
- **データベース**：PostgreSQL（マネージドサービス例：Supabase / Railway / Render PostgreSQL）。
- **ジョブ処理**：Goワーカー（同一バイナリ内のgoroutine or 別プロセス）＋DBベースのジョブキュー。
- **AIサービス**：外部LLM API（OpenAI等）。生成結果をDBにキャッシュ、LLMコスト制御のためリトライ・制限設定。
- **通知**：MVPはアプリ側ローカル通知。サーバー側はリマインダー候補データの配信API（MVP+で活用）。
- **アナリティクス**：イベントテーブル＋軽量BI（Supabase SQL、Metabaseなど）を想定。

## 5. バックエンド設計
### 5.1 技術スタック案
- Go 1.22+、Echo (REST API)、GORM or sqlcを用いたDBアクセス。
- JWTベースのトークン認証（メールリンク / ソーシャルログインは後続検討）。
- 簡易設定ファイル（Viper）、構成管理（env + Secret Manager）。

### 5.2 サービスモジュール
- **Authサービス**：ユーザー登録・ログイン。初期はメール＋ワンタイムコード程度。同一端末利用を想定して匿名ID→後からメール紐付けも検討。
- **Vocabularyサービス**：単語登録・閲覧・編集（AI生成後に軽微修正可だが必須ではない）。
- **Generationジョブサービス**：LLMへのリクエストキュー管理、生成結果の保存、再生成回数制御。
- **Reviewサービス**：セッション開始、問題生成、回答評価、スケジューラ更新。
- **Gamificationサービス**：スコア・ストリーク・バッジロジック。
- **Popularityサービス**：他ユーザー単語への「いいね」集計、ランキング生成（スパムフィルタつき）。
- **Notificationサービス**：ローカル通知用推薦時間計算（MVP+）。
- **Moderationサービス**：不適切単語の自動判定（LLMガードプロンプト、NGリスト）と通報フロー。

### 5.3 データモデル（初期）
| テーブル | 主なカラム | 説明 |
| --- | --- | --- |
| users | id, email, display_name, locale, created_at | ユーザー基本情報。匿名利用時はemail null許容。 |
| word_entries | id, user_id, lemma, tags, status, created_at | ユーザーが登録した単語。`status`は`draft/generated/active`。 |
| word_contents | id, word_entry_id, english_definition, japanese_translation, example_sentence, quality_score, source, version, generated_at | AI生成された語義セット。再生成時はversionをincrement。 |
| generation_jobs | id, word_entry_id, attempt, status, error_code, finished_at, retry_after | 非同期ジョブ管理。 |
| review_cards | id, word_entry_id, difficulty, next_review_at, consecutive_correct, last_session_id | 復習スケジューリング情報。 |
| review_sessions | id, user_id, started_at, completed_at, score, total_questions, correct_count | セッション単位の結果。 |
| review_questions | id, session_id, word_entry_id, mode, prompt, answer, result | 出題履歴。 |
| streaks | user_id, current_streak, longest_streak, last_active_date | 日次ストリーク管理。 |
| likes | id, user_id, target_word_entry_id, created_at | 「いいね」による人気単語集計。 |
| reports | id, reporter_id, word_entry_id, reason, created_at, handled | 通報処理。 |
| quotas | user_id, period_start, regen_count, regen_limit, card_limit | 無料/有料枠の制限管理。 |
| events | id, user_id, type, payload_json, created_at | 学習・AI利用等のイベントログ。 |

### 5.4 APIレイヤ（主要エンドポイント）
- `POST /v1/words`：単語登録。レスポンスは即時で`status=draft`。生成ジョブを非同期起票。
- `GET /v1/words/{id}`：単語詳細（最新`word_contents`、生成ステータス含む）。
- `POST /v1/words/{id}/regen`：再生成要求。無料ユーザーは日毎/週毎の回数制限（`quotas`で判定）、有料プランは緩和。
- `GET /v1/review/next`：キューから問題セット（10問）を取得。モード混在ロジック。
- `POST /v1/review/{session_id}/answer`：回答送信。結果に応じて`review_cards`更新。
- `GET /v1/progress/summary`：スコア・ストリーク・直近学習状況。
- `GET /v1/popular`：人気単語リスト。閾値（一定以上の`likes`かつ最新`moderation`通過）を満たすもののみ返却。
- `POST /v1/words/{id}/like` / `DELETE /v1/words/{id}/like`：人気単語に共感。
- `POST /v1/words/{id}/report`：通報。モデレーター通知または自動ブロックログ。
- `GET /v1/quotas`：残り再生成枠・カード登録上限（課金設計連動）。

### 5.5 復習スケジューリング
- 初期アルゴリズム：ライト版SM-2（SuperMemo）またはLeitner方式をGoで実装。
  - `difficulty`（1〜5）と`consecutive_correct`で次回`next_review_at`を算出。
  - `result=incorrect`時は間隔をリセット、`hard`評価時は短縮。
- 長期的にはML活用も視野だが、MVPではルールベースで十分。

## 6. AI生成パイプライン
- **フロー**
 1. `POST /v1/words`受信 → `word_entries`作成 → `generation_jobs`に`pending`登録。
 2. ワーカーが`pending`をポーリング or LISTEN/NOTIFYで取得し、LLM APIにリクエスト。
 3. 応答を`word_contents`へ保存し`status=generated`、`review_cards`を初期化。
 4. アプリは`GET /v1/words/{id}`のポーリング（3〜5秒間隔）またはWebSocketで更新反映。
- **プロンプト戦略**
  - システムプロンプト側で対象語が不適切でないかチェック、問題があれば`error_code=moderation_block`で停止。
  - 出力フォーマットをJSON指定し、英語説明・日本語訳・CEFRレベル推定・例文（英語＋簡易日本語訳）を生成。
- **再生成制御**
  - 無料ユーザー：日5回/週15回など時間枠ごとの制限、登録語数上限（例：500語）を設定。課金で上限解除。
  - 複数試行時はバックグラウンドで順次処理し、ユーザー通知（アプリ内トースト/ステータス表示）。
- **キャッシュ**
  - 同一語の生成結果は`word_contents`にバージョン管理。過去バージョンも保持しロールバック可能。
  - 人気単語共有時は最新バージョンのみ公開。

## 7. Flutterアプリ設計
- **アーキテクチャ**
  - Riverpod + StateNotifierで状態管理、`freezed`でデータクラス生成。
  - `dio`でAPI通信、`go_router`でルーティング、`isar` or `sqflite`でローカルキャッシュ。
  - Clean Architectureに準拠し、`data / repository / application / presentation`層に分割。
- **主要画面**
  - 単語登録画面：単語入力、タグ追加、進行状況表示（生成中インジケータ）。
  - 復習ダッシュボード：今日のカード数、ストリーク、スコアの要約。
  - クイズ画面：1問ずつ提示、回答入力（穴埋め・選択肢）、正答表示と解説。
  - 人気単語ブラウズ：ランキング、いいね、キューへの取り込み。
  - 設定・アカウント：課金状況、再生成枠、通知設定、通報履歴。
- **オフライン対応**
  - 単語登録をローカルにキューイングし、オンライン復帰時に同期。
  - 復習カードは事前フェッチしてセッション中はオフラインで回答可能、終了時にまとめて送信。
- **通知**
  - MVPはアプリ内バナー。MVP+で`flutter_local_notifications`によるローカル通知（サーバーが推奨時間を返却）。
- **UX考慮**
  - 手動編集を強制せず、生成結果への軽微な修正導線のみ提供。
  - ステータスバッジ・連続日数表示はホームで常に見える位置に配置。

## 8. ゲーミフィケーション & 人気単語
- **スコア計算**：正答 +10、誤答 -5、連続正答ボーナスなど単純ルールから開始。セッション終了時に集計。
- **ストリーク更新**：UTCではなくユーザータイムゾーン（初期は端末設定）を基準。1日1回以上のセッション完了で`current_streak+1`。
- **バッジ計画**：MVPでは未実装。MVP+で「7日連続」「50語マスター」など。
- **人気単語共有**
  - `likes`が一定数以上かつ最新更新から30日以内のものをランキング化。
  - 投稿時にモデレーションチェッカーを通過した単語のみ表示。
  - 共有された単語は匿名表示（ユーザー名任意）で、他ユーザーは自キューへ複製。

## 9. セキュリティ & モデレーション
- JWTとRefreshトークンでセッション管理。端末紛失時のリセット導線を提供予定。
- HTTPS必須、APIキー・LLMキーはサーバー側にのみ保持。
- 単語登録時にサーバー側でNGワード辞書とLLMモデレーションを実行。違反時は`status=blocked`。
- 通報APIで運営レビュー。閾値超過で自動非表示、ブロック対象は`word_entries.is_public=false`。
- 人気単語は集計前に自動スコア（毒性判定）<閾値か検証。

## 10. 分析 & メトリクス
- `events`テーブルに以下を記録：単語登録、生成完了、セッション開始/完了、正答率、いいね、再生成要求。
- 週次で成功指標（セッション回数、ストリーク継続率、再生成利用状況）をSQLで集計。
- AWS QuickSight / Metabase等の低コストBI、またはSupabaseダッシュボードを活用。
- A/Bテストは後続。現状は機能フラグ（`feature_flags`テーブル）で段階的リリース。

## 11. インフラ & DevOps
- **最小構成**
  - Go API：Dockerコンテナ → Render/Fly.io/Cloud Runなど安価なマネージド環境。
  - PostgreSQL：同一プロバイダのマネージドDB（バックアップ込み）。
  - オブジェクトストレージ（任意）：将来の音声・画像対応に備えてS3互換を検討。
  - CI/CD：GitHub Actionsでテスト・Lint・ビルド。mainマージで自動デプロイ。
- **監視**
  - ログ：構造化ログ（Zap）。Stackdriver/Datadog等の廉価プラン。
  - メトリクス：Prometheus互換（OTel） + Grafana Cloud Free Tier。
  - アラート：AIコスト上限、エラー率、ジョブ滞留数。
- **スケーリング**
  - 初期は単一インスタンス。人気が出たらAPIとワーカーを水平分割。
  - ジョブテーブルにロック機構（SELECT FOR UPDATE SKIP LOCKED）で複数ワーカー対応。

## 12. 課金・プラン設計（設計観点）
- プラン種別：無料 / プレミアム（月額）。
  - 無料：AI再生成 日5回・週15回、登録数500語、人気単語閲覧は上位20件まで。
  - プレミアム：再生成無制限（ハード上限あり）、登録数無制限、人気単語全件、詳細分析・追加ゲームモード。
- 決済基盤：初期はGoogle Play Billing。サーバー側でレシート検証し、`quotas`更新。
- プラン情報はキャッシュし、更新時にアプリへPush（ポーリング）。

## 13. ロードマップ（開発フェーズ）
1. **MVP**（8〜10週想定）
   - 認証（匿名ID+任意メール）、単語登録、AI生成ジョブ、復習キュー、クイズ2モード、スコア/ストリーク表示。
   - 基本的なモデレーション、通報ベータ、イベントログ基盤。
2. **MVP+**（追加6週）
   - ローカル通知支援、週次サマリー画面、人気単語ランキング（いいね）、課金の再生成枠拡張。
   - Gamification拡張、バッジ導入。
3. **成長期**
   - マルチプラットフォーム展開（iOS/Web）、高度な分析（忘却曲線最適化）、A/Bテスト基盤。

## 14. リスクと対応策
- **AIコストの膨張**：キャッシュと再利用、オフピーク処理バッチ、課金での上限引き上げを明示。コスト監視アラート設定。
- **生成品質低下**：品質スコアリング、ユーザーフィードバックボタン、閾値下回りで自動再生成。
- **人気単語の荒れ**：通報即時反映、NGワードリスト、ガードプロンプト強化。
- **継続率低下**：行動ログ分析で離脱理由を特定し、通知・バッジの優先開発指針を更新。
- **個人開発リソース不足**：スプリントごとに機能優先度を見直し、MVPでは運用の簡素さを優先。

## 15. オープン課題
- 認証方式（匿名→メール紐付け、ソーシャルログイン）の具体的UX。
- スケジューリングアルゴリズムの調整（難易度計算の自動化）。
- 人気単語のランキング周期とAPI負荷（リアルタイム or 日次バッチ）。
- 週次サマリーの配信手段（アプリ内 vs メール vs Push）。
- 将来的なWeb版UI共通化（Flutter Web or Next.js）の是非。
