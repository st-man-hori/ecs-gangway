// Package messages provides the ja/en UI strings for ecs-gangway.
package messages

import (
	"fmt"
	"os"
	"strings"
)

type Lang string

const (
	Japanese Lang = "ja"
	English  Lang = "en"
)

type Key string

const (
	SelectPrompt       Key = "select_prompt"
	Title              Key = "title"
	FetchingClusters   Key = "fetching_clusters"
	ErrNoClusters      Key = "err_no_clusters"
	ClusterAuto        Key = "cluster_auto"
	ChooseCluster      Key = "choose_cluster"
	InvalidChoice      Key = "invalid_choice"
	FetchingServices   Key = "fetching_services"
	ErrNoServices      Key = "err_no_services"
	ServiceAuto        Key = "service_auto"
	ChooseService      Key = "choose_service"
	FetchingTasks      Key = "fetching_tasks"
	ErrNoTasks         Key = "err_no_tasks"
	ChooseTask         Key = "choose_task"
	SelectedTaskID     Key = "selected_task_id"
	FetchingContainers Key = "fetching_containers"
	ErrNoContainers    Key = "err_no_containers"
	ChooseContainer    Key = "choose_container"
	PrdHeader          Key = "prd_header"
	NormalHeader       Key = "normal_header"
	LabelCluster       Key = "label_cluster"
	LabelService       Key = "label_service"
	LabelContainer     Key = "label_container"
	LabelTask          Key = "label_task"
	PrdConfirmMsg      Key = "prd_confirm_msg"
	PrdConfirmPrompt   Key = "prd_confirm_prompt"
	Canceled           Key = "canceled"
	PrdConnecting      Key = "prd_connecting"
)

var catalog = map[Lang]map[Key]string{
	Japanese: {
		SelectPrompt:       "👉 番号を入力してください: ",
		Title:              " ecs-gangway",
		FetchingClusters:   "🔍 クラスター一覧を AWS から取得中...",
		ErrNoClusters:      "❌ エラー: クラスターが1つも見つかりませんでした。",
		ClusterAuto:        "🏗️  対象クラスター（自動決定）: %s",
		ChooseCluster:      "🏗️  クラスターを選択してください:",
		InvalidChoice:      "❌ 無効な選択です。再入力してください。",
		FetchingServices:   "🔍 クラスター [%s] からサービス一覧を取得中...",
		ErrNoServices:      "❌ エラー: クラスター [%s] 内にサービスが見つかりませんでした。",
		ServiceAuto:        "📦 対象サービス（自動決定）: %s",
		ChooseService:      "📦 サービスを選択してください:",
		FetchingTasks:      "🏃 起動中（RUNNING）のタスクを取得中...",
		ErrNoTasks:         "❌ エラー: サービス [%s] に起動中のタスクが見つかりませんでした。",
		ChooseTask:         "🎯 複数のタスクが起動しています。対象タスクを選択してください:",
		SelectedTaskID:     "👉 対象タスクID: %s",
		FetchingContainers: "🐳 タスク内のコンテナ一覧を取得中...",
		ErrNoContainers:    "❌ エラー: タスク内にコンテナが見つかりませんでした。",
		ChooseContainer:    "🚢 コンテナを選択してください:",
		PrdHeader:          " 🚨 本番環境（PRD）への接続確認 🚨",
		NormalHeader:       " 🚀 以下のターゲットに接続します",
		LabelCluster:       "   Cluster   : %s",
		LabelService:       "   Service   : %s",
		LabelContainer:     "   Container : %s",
		LabelTask:          "   Task ID   : %s",
		PrdConfirmMsg:      "本番環境のコンテナに入りますか？",
		PrdConfirmPrompt:   "問題なければ [yes] と入力してください: ",
		Canceled:           "❌ 接続を安全にキャンセルしました。",
		PrdConnecting:      "🚀 本番環境に接続します...",
	},
	English: {
		SelectPrompt:       "👉 Enter a number: ",
		Title:              " ecs-gangway",
		FetchingClusters:   "🔍 Fetching clusters from AWS...",
		ErrNoClusters:      "❌ Error: No clusters found.",
		ClusterAuto:        "🏗️  Target cluster (auto-selected): %s",
		ChooseCluster:      "🏗️  Select a cluster:",
		InvalidChoice:      "❌ Invalid selection. Please try again.",
		FetchingServices:   "🔍 Fetching services from cluster [%s]...",
		ErrNoServices:      "❌ Error: No services found in cluster [%s].",
		ServiceAuto:        "📦 Target service (auto-selected): %s",
		ChooseService:      "📦 Select a service:",
		FetchingTasks:      "🏃 Fetching RUNNING tasks...",
		ErrNoTasks:         "❌ Error: No RUNNING tasks found for service [%s].",
		ChooseTask:         "🎯 Multiple tasks are running. Select a target task:",
		SelectedTaskID:     "👉 Target task ID: %s",
		FetchingContainers: "🐳 Fetching containers in the task...",
		ErrNoContainers:    "❌ Error: No containers found in the task.",
		ChooseContainer:    "🚢 Select a container:",
		PrdHeader:          " 🚨 Production (PRD) Connection Confirmation 🚨",
		NormalHeader:       " 🚀 Connecting to the following target",
		LabelCluster:       "   Cluster   : %s",
		LabelService:       "   Service   : %s",
		LabelContainer:     "   Container : %s",
		LabelTask:          "   Task ID   : %s",
		PrdConfirmMsg:      "You are about to enter a production container.",
		PrdConfirmPrompt:   "Type [yes] to continue: ",
		Canceled:           "❌ Connection canceled safely.",
		PrdConnecting:      "🚀 Connecting to production...",
	},
}

// Resolve determines the UI language from an explicit override (CLI flag)
// or, when empty, from the LC_ALL/LANG environment variables.
func Resolve(override string) (Lang, error) {
	if override != "" {
		switch strings.ToLower(override) {
		case "ja":
			return Japanese, nil
		case "en":
			return English, nil
		default:
			return "", fmt.Errorf("unsupported language: %s. Use 'ja' or 'en'", override)
		}
	}

	locale := os.Getenv("LC_ALL")
	if locale == "" {
		locale = os.Getenv("LANG")
	}
	if strings.HasPrefix(strings.ToLower(locale), "ja") {
		return Japanese, nil
	}
	return English, nil
}

// Printer returns a translation function bound to a language.
type Printer struct {
	lang Lang
}

func NewPrinter(lang Lang) Printer {
	return Printer{lang: lang}
}

// T returns the raw (possibly containing %s) message for key.
func (p Printer) T(key Key) string {
	if msg, ok := catalog[p.lang][key]; ok {
		return msg
	}
	return ""
}

// F formats the message for key with args, like fmt.Sprintf.
func (p Printer) F(key Key, args ...any) string {
	return fmt.Sprintf(p.T(key), args...)
}
