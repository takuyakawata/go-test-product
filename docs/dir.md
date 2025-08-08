# プロジェクトフォルダ構成案

このドキュメントは、「ブロックチェーン成績証明システム」の推奨フォルダ構成を定義します。

## 1. ルート構成（モノレポ）

プロジェクトの最上位階層です。各サービスが独立したディレクトリとして存在します。

```
academic-blockchain-service/
├── .gitignore
├── README.md
├── frontend/         // Next.js (フロントエンド)
├── backend/          // Go/Echo (Web APIサーバー)
└── blockchain-node/  // Go (ブロックチェーンノード)

```

## 2. フロントエンド (`frontend/`)

Next.js (App Router) を使用したフロントエンドの構成です。

```
frontend/
├── app/                      // App Routerのコアディレクトリ
│   ├── api/                  // (オプション) Next.jsのAPIルート
│   ├── dashboard/            // ダッシュボードページ
│   │   └── page.tsx
│   ├── login/                // ログインページ
│   │   └── page.tsx
│   ├── register/             // 登録ページ
│   │   └── page.tsx
│   ├── verify/               // 証明書検証ページ
│   │   └── [id]/             // 動的ルート (例: /verify/uuid-of-cert)
│   │       └── page.tsx
│   ├── globals.css           // グローバルCSS
│   ├── layout.tsx            // ルートレイアウト
│   └── page.tsx              // トップページ (/)
├── components/               // 再利用可能なコンポーネント
│   ├── ui/                   // shadcn/uiによって自動生成されるコンポーネント
│   └── shared/               // アプリケーション共通のカスタムコンポーネント (Header, Footerなど)
├── lib/                      // ヘルパー関数、ユーティリティ
│   └── utils.ts
├── hooks/                    // カスタムReactフック
├── types/                    // TypeScriptの型定義
├── next.config.mjs
├── package.json
└── tsconfig.json

```

## 3. バックエンドAPI (`backend/`) - ドメイン駆動構成

GoとEchoを使用し、**ドメイン（機能）ごとにパッケージを分割**する、保守性の高いクリーンアーキテクチャを採用します。

```
backend/
├── cmd/
│   └── api/
│       └── main.go           // アプリケーションのエントリーポイント, 依存性の注入(DI)
├── internal/
│   ├── auth/                 // 認証機能
│   │   ├── auth_handler.go   // ログイン、登録のハンドラ
│   │   └── auth_usecase.go   // ログイン、登録のビジネスロジック
│   ├── user/                 // ユーザー機能
│   │   ├── user.go           // Userドメインモデル
│   │   └── user_repository.go// Userリポジトリのインターフェース
│   ├── certificate/          // 証明書機能
│   │   ├── certificate.go
│   │   ├── certificate_handler.go
│   │   ├── certificate_repository.go
│   │   └── certificate_usecase.go
│   └── infrastructure/       // インフラ層: 技術的な詳細を実装
│       ├── datastore/        // PostgreSQLによるリポジトリの実装
│       │   ├── user.go
│       │   └── certificate.go
│       └── router/           // Echoルーターの設定
│           └── router.go
├── go.mod
├── go.sum
└── .env.example

```

- **ドメインごとのパッケージ (`auth`, `user`, `certificate`)**:
    - 関連する機能（モデル、ハンドラ、ユースケース、リポジトリインターフェース）を一つのパッケージにまとめます。これにより、どこに何があるかが一目瞭然になり、機能の追加や修正が容易になります。
- **`auth`パッケージ**:
    - ご指摘の通り、認証はユーザーの振る舞いと密接に関連します。`auth`パッケージのユースケースは、`user`パッケージで定義されたリポジトリインターフェースを利用して、ユーザーの検索やパスワードの検証を行います。このように、`auth`を独立した機能パッケージとして扱うことで、責務が明確になります。
- **`infrastructure`パッケージ**:
    - データベース接続やルーティング設定など、アプリケーションのコアロジックとは無関係な「外部の技術」に関する実装をここにまとめます。