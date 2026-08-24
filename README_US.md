# ecs-gangway

A CLI tool (written in Go) to interactively jump into containers running on Amazon ECS Exec by selecting cluster, service, task, and container step by step.

Typing `aws ecs execute-command` manually every time is tedious. This tool removes the ARN lookup overhead and lets you connect by choosing from interactive options. It also includes a production safety guard that requires explicit confirmation.

## Features

- Interactive selection for cluster, service, task, and container via a [bubbletea](https://github.com/charmbracelet/bubbletea)-powered UI (arrow-key navigation + incremental filtering; auto-selects when there is only one candidate)
- [lipgloss](https://github.com/charmbracelet/lipgloss)-based coloring — a red border for production targets, cyan for everything else, so risk level is visible at a glance
- Optional environment keyword filtering for cluster/service names (`prod`, `stg`, etc.)
- Production guardrail: if target names include `prd`/`prod`, connection is blocked unless you type `yes` exactly
- Fallback shell support: tries `bash`, falls back to `sh`
- Supports multiple AWS profiles and regions
- UI language support in Japanese and English (`ja`/`en`)

## Prerequisites

- [Go 1.25+](https://go.dev/dl/) (to build from source)
- [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) (used to run `ecs execute-command`)
- [Session Manager Plugin](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html)
- [ECS Exec enabled in your ECS task definition](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs-exec.html)
- IAM permissions for the caller: `ecs:ExecuteCommand`, plus `ecs:List*` / `ecs:DescribeTasks` (cluster/service/task listing is done directly via the AWS SDK for Go v2)

## Installation

### Homebrew (macOS/Linux, no Go toolchain needed)

```bash
brew install st-man-hori/tap/ecs-gangway
```

### From source

```bash
git clone https://github.com/st-man-hori/ecs-gangway.git
cd ecs-gangway
make build
# => ./bin/ecs-gangway
```

To install into `$GOPATH/bin` instead:

```bash
go install ./cmd/ecs-gangway
```

## Usage

The examples below assume `ecs-gangway` is on your PATH (use `./bin/ecs-gangway` if you built from source).

```bash
ecs-gangway [ENV] [REGION] [PROFILE] [LANG]

# or (recommended)
ecs-gangway [--env ENV] [--region REGION] [--profile PROFILE] [--lang LANG]
```

| Argument | Required | Description |
| ------- | :--: | ----------- |
| ENV | - | Keyword to filter cluster/service names (e.g. `prod`, `stg`, `dev`). If omitted, all are shown |
| REGION | - | AWS region. Default: `ap-northeast-1` |
| PROFILE | - | AWS CLI profile name. If omitted, default profile/environment variables are used |
| LANG | - | UI language: `ja` or `en`. If omitted, auto-detected from `LC_ALL`/`LANG` |

## Examples

```bash
# Choose interactively from all clusters
ecs-gangway

# Filter cluster/service names containing "stg"
ecs-gangway stg

# Specify region and profile
ecs-gangway prod us-east-1 my-profile

# Force English UI
ecs-gangway prod us-east-1 my-profile en

# Specify language only (others stay interactive/default)
ecs-gangway --lang en

# Full option style
ecs-gangway --env prod --region us-east-1 --profile my-profile --lang en
```

If only one candidate exists in a step (cluster, service, task, container), it is auto-selected. The interactive picker only opens when there are multiple candidates. Inside the picker: `/` to filter, `↑`/`↓` (or `j`/`k`) to move, `Enter` to select, `Esc`/`q`/`Ctrl+C` to cancel.

## Production Connection Safety

If the cluster or service name includes `prd` or `prod`, a confirmation prompt appears before connection. It proceeds only when you type `yes` exactly.

## Development

```bash
make build   # build ./bin/ecs-gangway
make test    # go test ./...
make fmt     # gofmt check
```

## License

[MIT](./LICENSE)
