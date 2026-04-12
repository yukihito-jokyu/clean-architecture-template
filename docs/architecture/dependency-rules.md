# 層間依存ルールと DI 規約

---

## 層の依存方向

```
infrastructure → presentation → usecase → domain
```

内側（domain）に向かってのみ依存する。外側への依存は禁止。

### import 許可表

| 層 | import してよい層 |
|---|---|
| **domain** | なし（他層のパッケージを一切 import しない） |
| **usecase** | domain のみ |
| **presentation** | usecase のみ |
| **infrastructure** | domain（interface 定義のため）, usecase（DI 配線のため） |

## 依存性の逆転原則（DIP）

- domain 層が interface を定義する（Repository, DomainService）
- infrastructure 層がその interface の実装を提供する
- usecase 層は interface にのみ依存し、具体的な実装クラスには依存しない

```
domain (interface定義)
   ↑ 実装
infrastructure (interface実装)
   ↑ 利用
usecase (interface経由で利用)
```

## DI（依存性注入）

DIは**手法（デザインパターン）**であり、その根底にあるのは**依存性の逆転（DIP）という概念（原則）**。

### 手法

- **コンストラクタ注入**を基本とする（本プロジェクトの規約）
- その他の注入方式:
  - セッター注入: メソッド経由で後から渡す
  - フィールド注入: アノテーション等で直接流し込む

### コンポジションルート

ルーターが DI のコンポジションルート（組成ルート）になる。
バラバラだった各パーツを一つのシステムとして連結する最も重要な場所。

### インスタンス化の自動化

| 手法 | 内容 |
|---|---|
| DI コンテナライブラリ | Google wire / Uber fx で自動生成 |
| Registry パターン | 手動でユースケースをまとめる Registry 構造体を作る |

## DI と IoC の関係

| 項目 | DI（依存性の注入） | IoC（制御の反転） |
|---|---|---|
| 分類 | 手法 / デザインパターン | 概念 / 原則 / 哲学 |
| 役割 | 依存関係を外部から渡す具体的なコード構成 | 「自分で作るな、呼び出されるまで待て」という設計方針 |
| 目的 | コードの結合度を下げる、テストしやすくする | ソフトウェア全体の柔軟性と拡張性を高める |

## 禁止パターン

- domain 層から他層（usecase, presentation, infrastructure）を import しない
- usecase 層から infrastructure 層を import しない
- presentation 層から domain 層を直接 import しない（usecase interface 経由のみ）
- コンストラクタ内で依存先を `new` しない（外部から受け取る）

## プレゼンテーション層の役割

- ルーターから送られてくるオブジェクトをユースケースが要求する形式に変換する
- ユースケースを1つだけ実行する（1ハンドラ = 1ユースケース）
- 結果をルーターへ返す
- 役割はルーターとユースケースの橋渡し

## インフラストラクチャ層の構成要素

### ルーター
- API の入り口であり、DI による全パーツの連結場所

### リポジトリ（Repository実装）
- domain 層で定義された interface を実装
- 具体的な保存処理（DB操作）を担当
