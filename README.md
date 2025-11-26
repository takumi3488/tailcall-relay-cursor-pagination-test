# Tailcall Relay Cursor Pagination Test

TailcallでgRPCサーバーを呼び出す際に、[Relay Cursor Connections仕様](https://relay.dev/graphql/connections.htm)に準拠したGraphQLページネーションを実現するテストプロジェクト。

## アーキテクチャ

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│  GraphQL Client │────▶│  Tailcall (8000) │────▶│ UserService     │
│                 │◀────│                  │◀────│ gRPC (50051)    │
└─────────────────┘     └──────────────────┘     └─────────────────┘
```

## 必要条件

- Go 1.21+
- [buf](https://buf.build/docs/installation)
- [tailcall](https://tailcall.run/docs/getting-started)
- [goreman](https://github.com/mattn/goreman)

## セットアップ

```bash
# protobufからGoコードを生成
buf generate

# 依存関係のインストール
go mod tidy
```

## 起動

```bash
# 全サービスを一括起動
goreman start

# または個別に起動
go run ./cmd/user &
tailcall start ./main.graphql
```

## GraphQLクエリ例

### 最初の3件を取得

```graphql
query {
  users(input: {first: 3}) {
    edges {
      node {
        id
        name
        email
        age
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
    totalCount
  }
}
```

### カーソルを使った次のページ取得

```graphql
query {
  users(input: {first: 3, after: "Y3Vyc29yOjM="}) {
    edges {
      node {
        id
        name
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
      startCursor
      endCursor
    }
  }
}
```

### 末尾から取得（逆順ページネーション）

```graphql
query {
  users(input: {last: 3}) {
    edges {
      node {
        id
        name
      }
      cursor
    }
    pageInfo {
      hasNextPage
      hasPreviousPage
    }
  }
}
```

### 単一ユーザー取得

```graphql
query {
  user(id: "1") {
    id
    name
    email
    age
  }
}
```

## curlでのテスト

```bash
# 最初の3件を取得
curl -X POST http://localhost:8000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users(input: {first: 3}) { edges { node { id name } cursor } pageInfo { hasNextPage endCursor } } }"}'
```

## Relay Cursor Connections仕様

このプロジェクトは以下のRelay仕様に準拠しています：

- **Connection型**: `edges`と`pageInfo`フィールドを持つ
- **Edge型**: `node`と`cursor`フィールドを持つ
- **PageInfo型**: `hasNextPage`, `hasPreviousPage`, `startCursor`, `endCursor`フィールドを持つ
- **ページネーション引数**: `first`, `after`, `last`, `before`をサポート
