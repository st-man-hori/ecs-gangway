package selector

import (
	"reflect"
	"testing"
)

func TestFilterByKeywordNoKeyword(t *testing.T) {
	items := []string{"a", "b"}
	got := FilterByKeyword(items, "")
	if !reflect.DeepEqual(got, items) {
		t.Fatalf("got %v, want %v", got, items)
	}
}

func TestFilterByKeywordMatches(t *testing.T) {
	items := []string{"app-prod", "app-stg", "app-dev"}
	got := FilterByKeyword(items, "prod")
	want := []string{"app-prod"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFilterByKeywordFallsBackWhenNoMatch(t *testing.T) {
	items := []string{"app-stg", "app-dev"}
	got := FilterByKeyword(items, "prod")
	if !reflect.DeepEqual(got, items) {
		t.Fatalf("got %v, want fallback to %v", got, items)
	}
}

func TestDetectEnv(t *testing.T) {
	cases := map[string]string{
		"my-prd-cluster":  "prd",
		"my-prod-cluster": "prd",
		"my-stg-cluster":  "stg",
		"my-dev-cluster":  "dev",
		"other":           "dev",
	}
	for name, want := range cases {
		if got := DetectEnv(name); got != want {
			t.Errorf("DetectEnv(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestIsProduction(t *testing.T) {
	cases := []struct {
		cluster string
		env     string
		want    bool
	}{
		{"my-prd-cluster", "", true},
		{"my-prod-cluster", "", true},
		{"my-cluster", "prd", true},
		{"my-cluster", "prod", true},
		{"my-cluster", "stg", false},
		{"my-stg-cluster", "stg", false},
	}
	for _, c := range cases {
		if got := IsProduction(c.cluster, c.env); got != c.want {
			t.Errorf("IsProduction(%q, %q) = %v, want %v", c.cluster, c.env, got, c.want)
		}
	}
}
