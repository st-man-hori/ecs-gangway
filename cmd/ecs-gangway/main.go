// Command ecs-gangway interactively walks a user through picking an ECS
// cluster, service, task and container, then opens an ECS Exec shell into
// it — with an extra confirmation guardrail for production targets.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"

	"github.com/st-man-hori/ecs-gangway/internal/cliconfig"
	"github.com/st-man-hori/ecs-gangway/internal/ecsclient"
	"github.com/st-man-hori/ecs-gangway/internal/execute"
	"github.com/st-man-hori/ecs-gangway/internal/messages"
	"github.com/st-man-hori/ecs-gangway/internal/selector"
	"github.com/st-man-hori/ecs-gangway/internal/ui"
)

// version is set via -ldflags at release build time (see .goreleaser.yaml);
// it stays "dev" for local `go build`/`go run`.
var version = "dev"

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := cliconfig.Parse(os.Args[1:])
	if errors.Is(err, cliconfig.HelpRequested) {
		fmt.Print(cliconfig.Usage)
		return 0
	}
	if errors.Is(err, cliconfig.VersionRequested) {
		fmt.Println("ecs-gangway " + version)
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprint(os.Stderr, cliconfig.Usage)
		return 1
	}

	lang, err := messages.Resolve(cfg.Lang)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	t := messages.NewPrinter(lang)

	ctx := context.Background()

	fmt.Println("==================================================")
	fmt.Println(t.T(messages.Title))
	fmt.Println("==================================================")

	client, err := ecsclient.New(ctx, cfg.Region, cfg.Profile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	// --- Cluster ---
	fmt.Println(t.T(messages.FetchingClusters))
	clusters, err := client.ListClusterNames(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(clusters) == 0 {
		fmt.Println(t.T(messages.ErrNoClusters))
		return 1
	}

	filteredClusters := selector.FilterByKeyword(clusters, cfg.Env)
	clusterName, autoSelected, err := selectOption(filteredClusters, t.T(messages.ChooseCluster))
	if err != nil {
		return handleSelectionError(err, t)
	}
	if autoSelected {
		fmt.Println(t.F(messages.ClusterAuto, clusterName))
	}

	env := cfg.Env
	if env == "" {
		env = selector.DetectEnv(clusterName)
	}
	fmt.Println("--------------------------------------------------")

	// --- Service ---
	fmt.Println(t.F(messages.FetchingServices, clusterName))
	services, err := client.ListServiceNames(ctx, clusterName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(services) == 0 {
		fmt.Println(t.F(messages.ErrNoServices, clusterName))
		return 1
	}

	filteredServices := selector.FilterByKeyword(services, env)
	serviceName, autoSelected, err := selectOption(filteredServices, t.T(messages.ChooseService))
	if err != nil {
		return handleSelectionError(err, t)
	}
	if autoSelected {
		fmt.Println(t.F(messages.ServiceAuto, serviceName))
	}
	fmt.Println("--------------------------------------------------")

	// --- Task ---
	fmt.Println(t.T(messages.FetchingTasks))
	taskARNs, err := client.ListRunningTaskARNs(ctx, clusterName, serviceName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(taskARNs) == 0 {
		fmt.Println(t.F(messages.ErrNoTasks, serviceName))
		return 1
	}

	taskARN, _, err := selectOption(taskARNs, t.T(messages.ChooseTask))
	if err != nil {
		return handleSelectionError(err, t)
	}
	taskID := path.Base(taskARN)
	fmt.Println(t.F(messages.SelectedTaskID, taskID))
	fmt.Println("--------------------------------------------------")

	// --- Container ---
	fmt.Println(t.T(messages.FetchingContainers))
	containers, err := client.ContainerNames(ctx, clusterName, taskARN)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(containers) == 0 {
		fmt.Println(t.T(messages.ErrNoContainers))
		return 1
	}

	containerName, _, err := selectOption(containers, t.T(messages.ChooseContainer))
	if err != nil {
		return handleSelectionError(err, t)
	}
	fmt.Println("--------------------------------------------------")

	// --- Confirmation & connect ---
	isPrd := selector.IsProduction(clusterName, env)

	summary := fmt.Sprintf(
		"%s\n%s\n%s\n%s",
		t.F(messages.LabelCluster, clusterName),
		t.F(messages.LabelService, serviceName),
		t.F(messages.LabelContainer, containerName),
		t.F(messages.LabelTask, taskID),
	)
	if isPrd {
		fmt.Println(ui.PrdHeaderStyle.Render(t.T(messages.PrdHeader)))
		fmt.Println(ui.ErrStyle.Render(summary))
	} else {
		fmt.Println(ui.NormalHeaderStyle.Render(t.T(messages.NormalHeader)))
		fmt.Println(ui.InfoStyle.Render(summary))
	}

	if isPrd {
		confirmed, err := ui.Confirm(t.T(messages.PrdHeader), t.T(messages.PrdConfirmMsg), t.T(messages.PrdConfirmPrompt))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if !confirmed {
			fmt.Println(ui.WarnStyle.Render(t.T(messages.Canceled)))
			return 0
		}
		fmt.Println(ui.ErrStyle.Render(t.T(messages.PrdConnecting)))
	}

	err = execute.Interactive(ctx, execute.Target{
		Cluster:   clusterName,
		Task:      taskID,
		Container: containerName,
		Region:    cfg.Region,
		Profile:   cfg.Profile,
	})
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// selectOption returns options[0] directly (autoSelected=true) when it's the
// only candidate, otherwise it launches the interactive picker.
func selectOption(options []string, pickTitle string) (choice string, autoSelected bool, err error) {
	if len(options) == 1 {
		return options[0], true, nil
	}
	choice, err = ui.Pick(pickTitle, options)
	return choice, false, err
}

func handleSelectionError(err error, t messages.Printer) int {
	if errors.Is(err, ui.ErrCanceled) {
		fmt.Println(t.T(messages.Canceled))
		return 0
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}
