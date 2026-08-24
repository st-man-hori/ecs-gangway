package execute

import (
	"reflect"
	"testing"
)

func TestBuildArgs(t *testing.T) {
	got := buildArgs(Target{
		Cluster:   "my-cluster",
		Task:      "task-id",
		Container: "app",
		Region:    "ap-northeast-1",
	})
	want := []string{
		"ecs", "execute-command",
		"--cluster", "my-cluster",
		"--task", "task-id",
		"--container", "app",
		"--command", "sh -c 'if command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi'",
		"--interactive",
		"--region", "ap-northeast-1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBuildArgsWithProfile(t *testing.T) {
	got := buildArgs(Target{
		Cluster:   "my-cluster",
		Task:      "task-id",
		Container: "app",
		Region:    "ap-northeast-1",
		Profile:   "myprofile",
	})
	if got[len(got)-2] != "--profile" || got[len(got)-1] != "myprofile" {
		t.Fatalf("expected trailing --profile myprofile, got %v", got)
	}
}
