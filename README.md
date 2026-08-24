# ecs-gangway

English version: [README_US.md](./README_US.md)

ECS Execで動いているコンテナに、クラスター/サービス/タスク/コンテナを対話的に選びながら乗り込むためのCLIツールです（Go製）。

`aws ecs execute-command` を毎回打つのは面倒なので、クラスター名やタスクIDを調べる手間を省き、選択肢から選ぶだけで対象コンテナに接続できるようにしています。本番環境に接続する際は確認プロンプトを挟むガードレール付きです。

## 特徴

- クラスター・サービス・タスク・コンテナを [bubbletea](https://github.com/charmbracelet/bubbletea) 製のUIで対話的に選択（矢印キー操作＋インクリメンタル絞り込み。候補が1つしかない場合は自動決定）
- [lipgloss](https://github.com/charmbracelet/lipgloss) によるカラー表示（本番接続時は赤枠、通常時はシアン枠で視覚的に区別）
- 環境名（`prod` / `stg` など）でクラスター・サービスを絞り込み可能
- 本番環境（`prd` / `prod` を含む名前）に接続する際は、`yes` と正しく入力しない限り接続できないガードレール付き
- コンテナに `bash` が入っていなくても `sh` にフォールバックして接続
- 複数のAWSプロファイル・リージョンに対応
- UI表示の日本語/英語切り替え（`ja` / `en`）に対応

## 前提条件

- [Go 1.25+](https://go.dev/dl/)（ビルドする場合）
- [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html)（`ecs execute-command` の実行に使用）
- [Session Manager Plugin](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html)
- 対象のECSタスク定義で [ECS Exec が有効化されていること](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs-exec.html)
- 実行するIAMユーザー/ロールに `ecs:ExecuteCommand` などの権限があること（クラスター/サービス/タスクの一覧取得はAWS SDK for Go v2経由で直接呼び出すため、対応する `ecs:List*` / `ecs:DescribeTasks` 権限も必要です）

## インストール

### Homebrew（macOS/Linux、Goツールチェイン不要）

```bash
brew install st-man-hori/tap/ecs-gangway
```

### ソースから

```bash
git clone https://github.com/st-man-hori/ecs-gangway.git
cd ecs-gangway
make build
# => ./bin/ecs-gangway
```

`$GOPATH/bin` にインストールする場合:

```bash
go install ./cmd/ecs-gangway
```

## 使い方

以下は `ecs-gangway` がPATHにある前提です（ソースからビルドした場合は `./bin/ecs-gangway` に読み替えてください）。

```bash
ecs-gangway [ENV] [REGION] [PROFILE] [LANG]

# or (recommended)
ecs-gangway [--env ENV] [--region REGION] [--profile PROFILE] [--lang LANG]
```

| 引数    | 必須 | 説明                                                              |
| ------- | :--: | ----------------------------------------------------------------- |
| ENV     |  -   | クラスター/サービス名を絞り込むキーワード（例: `prod`, `stg`, `dev`）。省略時は全件表示 |
| REGION  |  -   | AWSリージョン。省略時は `ap-northeast-1`                          |
| PROFILE |  -   | AWS CLIのプロファイル名。省略時はデフォルトプロファイル/環境変数を使用 |
| LANG    |  -   | UI言語。`ja` または `en`。省略時は `LC_ALL`/`LANG` から自動判定 |

### 例

```bash
# 全クラスターから対話的に選ぶ
ecs-gangway

# "stg" を含むクラスター/サービスに絞り込む
ecs-gangway stg

# リージョンとプロファイルを指定
ecs-gangway prod us-east-1 my-profile

# UI表示を英語に固定
ecs-gangway prod us-east-1 my-profile en

# LANGだけ指定して英語UIで開始（他は対話選択/デフォルト）
ecs-gangway --lang en

# オプション形式で明示指定
ecs-gangway --env prod --region us-east-1 --profile my-profile --lang en
```

候補が1つしかないステップ（クラスター・サービス・タスク・コンテナ）は自動で決定され、複数ある場合のみ選択UIが起動します。選択UI内では `/` で絞り込み、`↑`/`↓`（または `j`/`k`）で移動、`Enter` で決定、`Esc`/`q`/`Ctrl+C` でキャンセルできます。

## 本番環境への接続について

クラスター名やサービス名に `prd` / `prod` が含まれる場合、接続前に確認プロンプトが表示されます。`yes` と正しく入力しない限り接続はキャンセルされます。

## 開発

```bash
make build   # ./bin/ecs-gangway にビルド
make test    # go test ./...
make fmt     # gofmt チェック
```

## License

[MIT](./LICENSE)
