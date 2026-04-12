# コードパターン（権威ある参照実装）

実装時はこのコードを基準とする。

---

## 値オブジェクト（Value Object）

「名前」「メールアドレス」「料金」など、それ自体が意味を持つ値。
システムの中で「正しい形式であること」を保証し、単なる文字列や数字の型以上の意味を持たせる。

```go
package value_objects

import (
	"errors"
	"unicode/utf8"
)

type Name string

func NewName(value string) (Name, error) {
	size := utf8.RuneCountInString(value)
	if size < 1 || size > 255 {
		return "", errors.New("名前は1文字以上255文字以内で入力してください")
	}
	return Name(value), nil
}
```

### ルール

- プリミティブ型のエイリアスとして定義: `type Name string`
- コンストラクタ: `NewName(value string) (Name, error)`
- コンストラクタで検証するのは**形式のみ**（文字数、正規表現など）
- **ドメインルールのチェックはしない**（例: 名前の重複チェックは値オブジェクトの責務ではない）

---

## エンティティ（Entity）

「ユーザー」や「注文」など、一意の識別子(ID)を持つオブジェクト。
属性が変化しても、同一IDとして追跡し続ける。

```go
package entities

import (
	"context"
	"app/src/domain/value_objects"
)

type User struct {
	ID             value_objects.ID
	Username       value_objects.Username
	Email          value_objects.Email
	HashedPassword value_objects.HashedPassword
}

func NewUser(id int, username, email, hashedPassword string) (*User, error) {
	uid, err := value_objects.NewID(id)
	if err != nil {
		return nil, err
	}
	uname, err := value_objects.NewUsername(username)
	if err != nil {
		return nil, err
	}
	emailVO, err := value_objects.NewEmail(email)
	if err != nil {
		return nil, err
	}
	hashVO, err := value_objects.NewHashedPassword(hashedPassword)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:             uid,
		Username:       uname,
		Email:          emailVO,
		HashedPassword: hashVO,
	}, nil
}

type UserRepository interface {
	Create(user *User) (*User, error)
	FindByID(id value_objects.ID) (*User, error)
	FindByEmail(email value_objects.Email) (*User, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	Update(user *User) error
	Delete(id value_objects.ID) error
}
```

### ルール

- エンティティのフィールドは値オブジェクト型で構成する
- コンストラクタ `NewUser(...)` で各値オブジェクトの生成バリデーションを通す
- **リポジトリinterfaceはエンティティと同じパッケージに定義する**
  - リポジトリの正体はDB（外部層）だが、クリーンアーキテクチャの原則によりdomain層にはinterfaceのみを定義
  - interfaceには関数名・引数・戻り値のみを記述（実装は持たない）

---

## ドメインサービス（Domain Service）

値オブジェクトやエンティティに持たせると不自然なロジックを記述する。
システム全体やルールを跨ぐ計算・参照など。

```go
package services

import (
	"context"
	"app/src/domain/entities"
	"app/src/domain/value_objects"
)

type AuthDomainService interface {
	HashPassword(password string) (string, error)
	VerifyPassword(hashedPassword value_objects.HashedPassword, rawPassword string) error
	IssueToken(ctx context.Context, user *entities.User) (string, error)
	VerifyToken(ctx context.Context, token string) (*entities.User, error)
}
```

### interface にするべきケース（3条件のいずれかに該当する場合）

1. **疎結合（デカップリング）**: ユースケース層が具体的な実装を知らずに済むようにする
2. **テストの容易性**: ユニットテストでモックに差し替えやすくする
3. **依存性の逆転（DIP）**: 外部ライブラリ等に依存しそうな場合、interfaceをdomain層に置き実装を外側に逃がす

### 具象struct でよいケース

- 上記3条件に該当しない、純粋な計算ロジックのみの場合

---

## ユースケース（Use Case）

ユーザー登録や商品購入などの機能を実装する。
domain層で定義したルールやinterfaceを組み合わせて、目的を果たす手順を記載する。

### 書き順（必須）

1. **Input DTO** — ユースケースへの入力データ構造体
2. **Output DTO** — ユースケースからの出力データ構造体
3. **Interface** — ユースケースinterface（Execute メソッド）
4. **Interactor 構造体** — 依存関係（Repository, Service等）を保持する非公開struct
5. **Constructor** — 生成関数（interface型を返す）
6. **Execute メソッド** — ビジネスロジック

```go
package usecase

import (
	"app/src/domain/entities"
	"app/src/domain/services"
	"context"
)

// 1. Input DTO
type UserSignupInput struct {
	Username string
	Email    string
	Password string
}

// 2. Output DTO
type UserSignupOutput struct {
	ID    int
	Token string
}

// 3. Interface
type UserSignupUseCase interface {
	Execute(ctx context.Context, input UserSignupInput) (*UserSignupOutput, error)
}

// 4. Interactor（非公開）
type userSignupInteractor struct {
	userRepo    entities.UserRepository
	userService services.AuthDomainService
}

// 5. Constructor
func NewUserSignupInteractor(r entities.UserRepository, s services.AuthDomainService) UserSignupUseCase {
	return &userSignupInteractor{
		userRepo:    r,
		userService: s,
	}
}

// 6. Execute
func (i *userSignupInteractor) Execute(ctx context.Context, input UserSignupInput) (*UserSignupOutput, error) {
	// 1. パスワードをハッシュ化
	hashedPassword, err := i.userService.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	// 2. ユーザーエンティティを作成
	user, err := entities.NewUser(0, input.Username, input.Email, hashedPassword)
	if err != nil {
		return nil, err
	}

	// 3. データベースに保存
	created, err := i.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	// 4. JWT トークンを発行
	token, err := i.userService.IssueToken(ctx, created)
	if err != nil {
		return nil, err
	}

	// 5. Output DTO を組み立てて返す（presenter は使わない）
	return &UserSignupOutput{
		ID:    created.ID,
		Token: token,
	}, nil
}
```

### ルール

- **1ファイルに1ユースケース** を定義する（推奨）
  - Interactor の肥大化を防ぐ
  - モックの準備が最小限になる
- **presenter には依存しない** — Output DTO を直接返す
- ユースケースをinterfaceとして定義する理由: presentation層から呼び出すため
- DIのインスタンス化手法:
  - ライブラリ: Google wire / Uber fx
  - 手動: Registry パターン

### ユースケースinterfaceを定義する理由

presentation層で呼び出す際に使用するため。
