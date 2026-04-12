# Clean Architecture Template — AI 実装参照

## プロジェクト概要

- 言語: Go
- アーキテクチャ: クリーンアーキテクチャ（4層）
- 依存方向: `domain ← usecase ← presentation ← infrastructure`（内側のみに依存）

## ディレクトリ構造

```
src/
  domain/
    value_objects/    # 値オブジェクト（1ファイル = 1値オブジェクト）
    entities/         # エンティティ + リポジトリinterface（1ファイル = 1エンティティ）
    services/         # ドメインサービスinterface
  usecase/            # ユースケース（1ファイル = 1ユースケース）
  presentation/       # ハンドラ（ルーターとユースケースの橋渡し）
  infrastructure/
    domain_service/   # ドメインサービス実装（domain層interfaceの具象）
    repository/       # リポジトリ実装（domain層interfaceの具象）
    router/           # DI配線 + ルート登録（コンポジションルート）
    database/         # DB接続 + マイグレーション
```

## 層の依存ルール

| 層 | import 許可 |
|---|---|
| domain | なし |
| usecase | domain のみ |
| presentation | usecase のみ |
| infrastructure | domain + usecase |

**禁止**: 外側の層から内側への import。domain は一切の層に依存しない。

## 命名規則

| 要素 | 規約 | 例 |
|---|---|---|
| 値オブジェクト型 | プリミティブのエイリアス | `type Name string` |
| 値オブジェクト コンストラクタ | `New + 型名` | `NewName(value string) (Name, error)` |
| エンティティ struct | `type User struct` | パスカルケース |
| エンティティ コンストラクタ | `New + エンティティ名` | `NewUser(...) (*User, error)` |
| リポジトリ interface | `エンティティ名 + Repository` | `UserRepository interface` |
| ドメインサービス | `用途 + DomainService` | `AuthDomainService interface` |
| ユースケース interface | `用途 + UseCase` | `UserSignupUseCase interface` |
| ユースケース実装 | `用途 + Interactor`（非公開） | `userSignupInteractor struct` |
| ユースケース コンストラクタ | `New + 用途 + Interactor` | `NewUserSignupInteractor(deps...) UserSignupUseCase` |
| Input DTO | `用途 + Input` | `UserSignupInput struct` |
| Output DTO | `用途 + Output` | `UserSignupOutput struct` |
| ファイル名 | snake_case | `user_signup.go` |

## 主要ルール

1. 値オブジェクトは**形式バリデーションのみ**（文字数、正規表現等）。ドメインルール（一意性など）は検査しない
2. リポジトリ interface は domain 層に定義、実装は infrastructure 層
3. 外部サービスに依存するドメインサービスは **interface 必須**（疎結合・テスト容易性・DIP）
4. 純粋計算のみのドメインサービスは具象 struct でよい
5. ユースケースの書き順: Input DTO → Output DTO → Interface → Interactor → Constructor → Execute
6. 1ファイルに1ユースケース
7. presenter 依存なし — Execute は Output DTO を直接返す
8. presentation 層: 1ハンドラ = 1ユースケース、フォーマット変換のみ
9. ルーター = DI コンポジションルート（全パーツの連結場所）
10. DI はコンストラクタ注入を基本とする

## ドメインを守る意味

ビジネスの本質的なルールが、データベースの都合や画面のデザイン変更に振り回されないようにするため。

## コードスケルトン

### 値オブジェクト

```go
type Name string
func NewName(value string) (Name, error) { ... }
```

### エンティティ + リポジトリinterface

```go
type User struct {
    ID       value_objects.ID
    Username value_objects.Username
    // ...
}
func NewUser(id int, username, email, hashedPassword string) (*User, error) { ... }

type UserRepository interface {
    Create(user *User) (*User, error)
    FindByID(id value_objects.ID) (*User, error)
    // ...
}
```

### ドメインサービス

```go
type AuthDomainService interface {
    HashPassword(password string) (string, error)
    VerifyToken(ctx context.Context, token string) (*entities.User, error)
    // ...
}
```

### ユースケース

```go
type UserSignupInput struct { ... }
type UserSignupOutput struct { ... }
type UserSignupUseCase interface {
    Execute(ctx context.Context, input UserSignupInput) (*UserSignupOutput, error)
}
type userSignupInteractor struct {
    userRepo    entities.UserRepository
    userService services.AuthDomainService
}
func NewUserSignupInteractor(r entities.UserRepository, s services.AuthDomainService) UserSignupUseCase { ... }
func (i *userSignupInteractor) Execute(ctx context.Context, input UserSignupInput) (*UserSignupOutput, error) { ... }
```

## 詳細ドキュメント

- コードパターン全文: [docs/architecture/patterns.md](docs/architecture/patterns.md)
- 依存ルール・DI規約: [docs/architecture/dependency-rules.md](docs/architecture/dependency-rules.md)
