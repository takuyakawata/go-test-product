# データベース設計：ブロックチェーン成績証明システム

このドキュメントは、定義されたドメインモデルに基づき、PostgreSQLデータベースのテーブル構造を設計するものです。

## 1. 設計方針

- **Userドメインの統合**: `School`と`Student`は共通の属性が多いため、役割（`role`）で区別する単一の`users`テーブルに統合します。これにより、設計がシンプルになり拡張性も保たれます。
- **オフチェーンとオンチェーンの分離**:
    - **オフチェーン (PostgreSQL)**: 頻繁にアクセス・更新されるユーザー情報や、証明書の詳細データなど、柔軟性が必要な情報を格納します。
    - **オンチェーン (独自ブロックチェーン)**: 証明書データのハッシュ値（存在証明）のみを記録し、不変性を保証します。
- **データ型**: PostgreSQLが持つ強力なデータ型（`UUID`, `JSONB`など）を積極的に活用し、堅牢で効率的なデータ管理を目指します。

## 2. テーブル定義

### 2.1. `users` テーブル

学校と生徒、両方のユーザー情報を格納します。

```
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), -- 主キー (一意なUUID)
    name VARCHAR(255) NOT NULL,                     -- 学校名 or 生徒名
    email VARCHAR(255) NOT NULL UNIQUE,             -- メールアドレス (一意)
    password_hash VARCHAR(255) NOT NULL,            -- ハッシュ化されたパスワード
    role VARCHAR(50) NOT NULL,                      -- 役割 ('school' or 'student')
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),  -- 作成日時
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()   -- 更新日時
);

```

### 2.2. `certificates` テーブル

発行された証明書の詳細情報を格納します。

```
CREATE TABLE certificates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),     -- 主キー (一意なUUID)
    issuer_id UUID NOT NULL REFERENCES users(id),      -- 発行者ID (usersテーブルへの外部キー)
    owner_id UUID NOT NULL REFERENCES users(id),       -- 所有者ID (usersテーブルへの外部キー)
    type VARCHAR(100) NOT NULL,                        -- 証明書の種類 (例: 'diploma', 'transcript')
    content JSONB NOT NULL,                            -- 証明内容 (成績などの詳細をJSONB形式で格納)
    issued_at DATE NOT NULL,                           -- 発行日
    blockchain_tx_id VARCHAR(255) NOT NULL UNIQUE,     -- ブロックチェーンのトランザクションID (一意)
    block_height BIGINT NOT NULL,                      -- ブロック高
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),     -- 作成日時
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()      -- 更新日時
);

-- 検索を高速化するためのインデックス
CREATE INDEX idx_certificates_issuer_id ON certificates(issuer_id);
CREATE INDEX idx_certificates_owner_id ON certificates(owner_id);

```

## 3. ドメインとテーブルの対応

- **Userドメイン**: `users`テーブルに対応します。`role`カラムによって`School`と`Student`を区別します。
- **Certificateドメイン**: `certificates`テーブルに対応します。`issuer_id`と`owner_id`で`users`テーブルと関連付けられます。
- **Blockchain Transactionドメイン**: このドメインは**PostgreSQL上にテーブルを持ちません**。その主要な属性（`トランザクションID`, `ブロック高`）は、`certificates`テーブル内にカラムとして保持され、オフチェーンデータとオンチェーン上の「存在証明」をリンクさせる役割を果たします。トランザクションの本体は、我々のGo製ブロックチェーン（BadgerDB）に記録されます。