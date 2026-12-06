# Slack Explorer MCP Server

Slackのメッセージやスレッドなどの**情報の取得**に特化したModel Context Protocol (MCP) サーバーです。User Token（xoxp）を使用して、認可したユーザーがアクセス可能なメッセージを取得するツールを提供します。

## 提供するツール

- メッセージ検索 (`search_messages`)
  - 高度な検索フィルタ付きでSlackメッセージを検索します。チャンネル指定、ユーザー指定、日付範囲、特定の機能（リアクション、ファイル等）を含むメッセージの検索が可能です。
  - パラメータ
    - `query`: 基本検索クエリ。無印の修飾子は専用フィールドへ（`query` への直書きはエラー）。除外指定（`-in:#channel` のような `-` プレフィックス付き）はこのフィールドに書けます
    - `in_channel`: チャンネル名での絞り込み（例: "general", "チーム-dev"）
    - `from_user`: 特定ユーザーのメッセージを検索（ユーザーID）
    - `with`: 特定ユーザーとのDM/スレッドを検索（ユーザーID配列）
    - `before`, `after`, `on`: 日付範囲指定（YYYY-MM-DD形式）
    - `during`: 期間指定（例: "July", "2023"）
    - `has`: 特定機能を含むメッセージ（絵文字、"pin", "file", "link", "reaction"）
    - `hasmy`: 自分がリアクションした絵文字を含むメッセージ
    - `sort`: ソート方法（"score" or "timestamp"）
    - `count`: ページあたりの結果数（1-100、デフォルト: 20）
    - `page`: ページ番号（1-100、デフォルト: 1）

- スレッド返信取得 (`get_thread_replies`)
  - 特定メッセージのスレッド返信一覧を取得します。ページネーション対応で大量の返信も効率的に取得できます。
  - パラメータ
    - `channel_id`: チャンネルID（必須）
    - `thread_ts`: 親メッセージのタイムスタンプ（必須）
    - `limit`: 取得する返信数（1-1000、デフォルト: 100）
    - `cursor`: ページネーション用カーソル

- チャンネル履歴取得 (`get_channel_history`)
  - チャンネルに投稿されたメッセージを新しい順に取得します。時間範囲の指定とページネーションに対応しています。スレッド返信は含まれないため、`get_thread_replies` で取得してください。
  - パラメータ
    - `channel_id`: チャンネルID（必須）
    - `oldest`: このタイムスタンプより後のメッセージのみ取得（例: "1234567890.123456"）
    - `latest`: このタイムスタンプより前のメッセージのみ取得（例: "1234567890.123456"）
    - `inclusive`: `oldest` / `latest` と同じタイムスタンプのメッセージを含めるか（デフォルト: false）
    - `limit`: 取得するメッセージ数（1-1000、デフォルト: 100）
    - `cursor`: ページネーション用カーソル

- ユーザープロフィール一括取得 (`get_user_profiles`)
  - 複数のユーザーのプロフィール情報を一括で取得します。ユーザーIDのリストを指定して、表示名、実名、メールアドレスなどの情報を取得できます。
  - パラメータ
    - `user_ids`: ユーザーID配列（必須、最大100個）

- 表示名によるユーザー検索 (`search_users_by_name`)
  - 表示名を指定してユーザーを検索します。完全一致検索または部分一致検索が選択でき、大文字小文字を区別します。
  - パラメータ
    - `display_name`: 検索する表示名（必須）
    - `exact`: 完全一致検索をするか

- ファイル検索 (`search_files`)
  - キャンバス、PDF、画像などのファイルを検索します。ファイルタイプ、チャンネル、ユーザー、日付範囲でフィルタリングが可能です。
  - パラメータ
    - `query`: 基本検索クエリ。無印の修飾子は専用フィールドへ（`query` への直書きはエラー）。除外指定（`-type:pdfs` のような `-` プレフィックス付き）はこのフィールドに書けます
    - `types`: ファイルタイプで絞り込み（例: ["canvases", "pdfs"]）。利用可能なタイプ: lists, canvases, documents, emails, images, pdfs, presentations, snippets, spreadsheets, audio, videos
    - `in_channel`: チャンネル名での絞り込み（例: "general", "チーム-dev"）
    - `from_user`: 特定ユーザーのファイルを検索（ユーザーID）
    - `with_users`: 特定ユーザーとのDM/スレッド内のファイルを検索（ユーザーID配列）
    - `before`, `after`, `on`: 日付範囲指定（YYYY-MM-DD形式）
    - `count`: ページあたりの結果数（1-100、デフォルト: 20）
    - `page`: ページ番号（1-100、デフォルト: 1）

- キャンバスコンテンツ取得 (`get_canvas_content`)
  - キャンバスのHTMLコンテンツを取得します。キャンバスIDを指定して、その内容を取得できます。
  - パラメータ
    - `canvas_ids`: キャンバスID配列（必須、最大20個）

## セットアップ

### Slack User Tokenの取得

1. [Slack API](https://api.slack.com/apps)でアプリを作成
2. OAuth & Permissionsで以下のUser Token Scopesを追加：
   - `channels:history` - 公開チャンネル用
   - `groups:history` - 非公開チャンネル用
   - `im:history` - DM用
   - `mpim:history` - グループDM用
   - `search:read` - メッセージ検索用
   - `users.profile:read` - ユーザープロフィール取得用
   - `users:read` - ユーザー情報取得用
   - `files:read` - ファイルコンテンツ取得用
3. ワークスペースにアプリをインストール
4. User OAuth Token（xoxp-で始まるトークン）を取得
   - もし同じワークスペースで複数ユーザーで使いたい場合、Collaboratorsとして追加し、各ユーザーがOAuth & PermissionsからReinstallを実行しUser OAuth Tokenを取得すると楽です

### MCPサーバーの設定

1. mcp.jsonを設定

    ```json
    {
      "mcpServers": {
        "slack-explorer-mcp": {
          "command": "docker",
          "args": ["run", "-i", "--rm", "--pull", "always",
            "-e", "SLACK_USER_TOKEN=xoxp-your-token-here",
            "ghcr.io/shibayu36/slack-explorer-mcp:latest"
          ]
        }
      }
    }
    ```

    Claude Codeを使用している場合:

    ```bash
    claude mcp add slack-explorer-mcp -- docker run -i --rm --pull always \
      -e SLACK_USER_TOKEN=xoxp-your-token-here \
      ghcr.io/shibayu36/slack-explorer-mcp:latest
    ```

2. エージェントを利用してSlack検索を実行

    例:
    - 「generalチャンネルで先週の会議関連のメッセージを検索して」
    - 「@john.doeさんのメッセージで"プロジェクト"に関するものを探して」
    - 「この投稿のスレッド返信を全部取得して」

## 使い方

### よくある検索パターン

- **特定チャンネルでの検索**
  ```
  generalチャンネルで"リリース"に関するメッセージを検索
  ```

- **特定ユーザーのメッセージ検索**
  ```
  @john.doeさんの昨日のメッセージを検索
  ```

- **リアクション付きメッセージの検索**
  ```
  :fire:のリアクションがついているメッセージを検索
  ```

- **自分がリアクションしたメッセージ**
  ```
  自分が:eyes:のリアクションをつけたメッセージを検索
  ```

- **ファイル付きメッセージの検索**
  ```
  ファイルが添付されているメッセージを検索
  ```

### Streamable HTTPサーバーとして利用

デフォルトはstdio経由でのMCP配信ですが、`TRANSPORT=http`環境変数を指定することでStreamable HTTPサーバーとして起動できます。Slackトークンは`X-Slack-User-Token`ヘッダーで渡します。

起動方法:
```bash
# HTTPサーバーとして起動（デフォルト: 全インターフェース0.0.0.0、ポート8080）
docker run -i --rm --pull always \
  -e TRANSPORT=http \
  -p 8080:8080 \
  ghcr.io/shibayu36/slack-explorer-mcp:latest

# カスタムホストとポートで起動
docker run -i --rm --pull always \
  -e TRANSPORT=http \
  -e HTTP_HOST=127.0.0.1 \
  -e HTTP_PORT=9090 \
  -p 9090:9090 \
  ghcr.io/shibayu36/slack-explorer-mcp:latest
```
