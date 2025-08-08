# usecase /api

# ユースケースとAPIエンドポイント定義

このドキュメントは、システムの主要なユースケースを定義し、それを実現するためのAPIエンドポイントを設計するものです。

## 1. 認証 (Authentication)

### ユースケース 1.1: ユーザーがアカウントを作成する (学校・生徒共通)

- **フロー**:
    1. ユーザーが必要情報（氏名/学校名, メールアドレス, パスワード, 役割）を入力する。
    2. APIが情報を受け取り、`users`テーブルに新しいユーザーを登録する。
- **APIエンドポイント**: `POST /api/auth/register`
    - **リクエストボディ**:

        ```
        {
          "name": "〇〇大学",
          "email": "school@example.com",
          "password": "password123",
          "role": "school"
        }
        
        ```

    - **レスポンス (成功)**: `201 Created`

        ```
        {
          "id": "uuid-of-new-user",
          "name": "〇〇大学",
          "email": "school@example.com",
          "role": "school"
        }
        
        ```


### ユースケース 1.2: ユーザーがログインする (学校・生徒共通)

- **フロー**:
    1. ユーザーがメールアドレスとパスワードを入力する。
    2. APIが認証を行い、成功すればJWT（JSON Web Token）などのアクセストークンを発行する。
- **APIエンドポイント**: `POST /api/auth/login`
    - **リクエストボディ**:

        ```
        {
          "email": "school@example.com",
          "password": "password123"
        }
        
        ```

    - **レスポンス (成功)**: `200 OK`

        ```
        {
          "token": "your-jwt-access-token"
        }
        
        ```


## 2. 証明書管理 (Certificate Management)

### ユースケース 2.1: 学校が証明書を発行する

- **フロー**:
    1. 学校（管理者）がログインしている状態で、証明書発行フォームに必要情報を入力する（発行先生徒、種類、内容など）。
    2. APIがリクエストを受け取る。
    3. バックエンドが証明書データのハッシュ値を計算し、ブロックチェーントランザクションを作成してノードに送信する。
    4. トランザクションがブロックに取り込まれた後、その`tx_id`と`block_height`を取得する。
    5. 証明書データを`certificates`テーブルに保存する。
- **APIエンドポイント**: `POST /api/certificates` (要認証: 学校ロール)
    - **リクエストボディ**:

        ```
        {
          "owner_id": "uuid-of-student",
          "type": "diploma",
          "content": { "degree": "Bachelor of Engineering", "major": "Computer Science" },
          "issued_at": "2025-03-31"
        }
        
        ```

    - **レスポンス (成功)**: `201 Created`

        ```
        {
          "id": "uuid-of-new-certificate",
          "issuer_id": "uuid-of-school",
          "owner_id": "uuid-of-student",
          "type": "diploma",
          // ... 他の証明書データ
        }
        
        ```


### ユースケース 2.2: 生徒が自分の証明書一覧を取得する

- **フロー**:
    1. 生徒がログインしている状態で、ダッシュボードページを開く。
    2. APIが認証情報から生徒IDを特定し、その生徒が所有する証明書を`certificates`テーブルから取得して返す。
- **APIエンドポイント**: `GET /api/certificates/my` (要認証: 生徒ロール)
    - **レスポンス (成功)**: `200 OK`

        ```
        [
          {
            "id": "uuid-of-certificate-1",
            "type": "diploma",
            "issued_at": "2025-03-31"
          },
          {
            "id": "uuid-of-certificate-2",
            "type": "transcript",
            "issued_at": "2025-03-30"
          }
        ]
        
        ```


## 3. 証明書検証 (Certificate Verification)

### ユースケース 3.1: 第三者が証明書を検証する

- **フロー**:
    1. 第三者が、生徒から共有されたユニークなURL（証明書IDを含む）にアクセスする。
    2. APIが証明書IDを受け取り、`certificates`テーブルから該当データを取得する。
    3. （オプション）バックエンドが証明書内容のハッシュを再計算し、ブロックチェーンノードに問い合わせて、記録されているハッシュと一致するかを検証する。
    4. 検証結果を含む証明書データを返す。
- **APIエンドポイント**: `GET /api/certificates/:id` (認証不要)
    - **レスポンス (成功)**: `200 OK`