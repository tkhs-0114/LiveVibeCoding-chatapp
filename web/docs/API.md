# チャットアプリ API仕様

`server/` 配下のGin実装をもとにしたAPI仕様書です。フロントエンド開発はこのドキュメントを基準に進めてください。

## ベースURL

```
/api
```

nginxのリバースプロキシ経由でアクセスする想定です。

## 共通仕様

- リクエスト/レスポンスのContent-Typeは `application/json` です。
- エラー時は以下の形式でJSONを返します。

```json
{ "error": "エラーメッセージ" }
```

- 日時は `created_at` フィールドにRFC3339形式（例: `2026-07-31T12:00:00Z`）で含まれます。
- 投稿者の識別にはリクエスト元IPアドレスをサーバー側でハッシュ化した値を利用しており、生のIPアドレスがレスポンスに含まれることはありません。

## チャット（投稿）

投稿には`type`が`text`（テキスト投稿）と`stamp`（スタンプ投稿。`content`にスタンプIDを文字列で指定）の2種類があります。

### 投稿一覧取得

```
GET /api/rooms/:roomId/chats
```

指定ルームの投稿（削除済みを除く）を古い順（`id`昇順）で返します。

**レスポンス** `200 OK`

```json
{
  "me": "a1b2c3...（ハッシュ値）",
  "chats": [
    {
      "id": 10,
      "room_id": 1,
      "type": "text",
      "name": "名無し",
      "content": "こんにちは",
      "created_at": "2026-07-31T12:00:00Z",
      "is_mine": true
    }
  ]
}
```

| フィールド           | 型      | 説明                                                                                             |
| -------------------- | ------- | ------------------------------------------------------------------------------------------------ |
| `me`                 | string  | リクエスト元IPのハッシュ値。各投稿の`is_mine`判定に使われた値と同一                              |
| `chats[].id`         | number  | 投稿ID                                                                                           |
| `chats[].room_id`    | number  | ルームID                                                                                         |
| `chats[].type`       | string  | `text` または `stamp`                                                                            |
| `chats[].name`       | string  | 投稿者名（未指定時は`"名無し"`）                                                                 |
| `chats[].content`    | string  | テキスト本文、またはスタンプID                                                                   |
| `chats[].created_at` | string  | 投稿日時                                                                                         |
| `chats[].is_mine`    | boolean | リクエスト元と同一投稿者（同一ハッシュ化IP）かどうか。自分の投稿の削除操作可否の判定に使用できる |

エラー: `400 Bad Request`（`roomId`が数値でない場合）、`500 Internal Server Error`

### 投稿作成

```
POST /api/rooms/:roomId/chats
```

**リクエストボディ**

```json
{ "type": "text", "name": "名無し", "content": "こんにちは" }
```

| フィールド | 型     | 必須 | 説明                                                             |
| ---------- | ------ | ---- | ---------------------------------------------------------------- |
| `type`     | string | ○    | `text` または `stamp` のいずれか                                 |
| `name`     | string | -    | 投稿者名。省略・空文字の場合はサーバー側で`"名無し"`に設定される |
| `content`  | string | ○    | テキスト本文、またはスタンプID                                   |

**レスポンス**

- `201 Created`: 作成された投稿オブジェクト（`chats[]`の1要素と同じ形式。ただし`is_mine`は含まない）
- `400 Bad Request`: `roomId`が不正、または`type`/`content`のバリデーションエラー
- `404 Not Found`: 指定IDのルームが存在しない場合
- `500 Internal Server Error`

### 投稿削除

```
DELETE /api/rooms/:roomId/chats/:chatId
```

投稿者本人（リクエスト元IPのハッシュ値が投稿時と一致する場合）のみ削除可能な論理削除です。

**レスポンス**

- `204 No Content`: 削除成功
- `400 Bad Request`: `roomId`または`chatId`が数値でない場合
- `403 Forbidden`: 自分の投稿ではない場合
- `404 Not Found`: 指定の投稿が存在しない場合
- `500 Internal Server Error`

## ルーム

### ルーム一覧取得

```
GET /api/rooms
```

削除されていないルームを`id`昇順で返します。

**レスポンス** `200 OK`

```json
[{ "id": 1, "name": "general", "created_at": "2026-07-31T12:00:00Z" }]
```

| フィールド   | 型     | 説明     |
| ------------ | ------ | -------- |
| `id`         | number | ルームID |
| `name`       | string | ルーム名 |
| `created_at` | string | 作成日時 |

### ルーム詳細取得

```
GET /api/rooms/:roomId
```

**レスポンス**

- `200 OK`: ルーム一覧と同じ形式のオブジェクトを1件返します。
- `400 Bad Request`: `roomId`が数値でない場合。
- `404 Not Found`: 指定IDのルームが存在しない場合。
