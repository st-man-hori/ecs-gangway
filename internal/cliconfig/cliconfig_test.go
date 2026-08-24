package cliconfig

import "testing"

func TestParseFlags(t *testing.T) {
	cfg, err := Parse([]string{"--env", "prod", "--region", "us-east-1", "--profile", "myprofile", "--lang", "en"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Config{Env: "prod", Region: "us-east-1", Profile: "myprofile", Lang: "en"}
	if cfg != want {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestParseShortFlags(t *testing.T) {
	cfg, err := Parse([]string{"-e", "stg", "-r", "ap-northeast-1", "-p", "p1", "-l", "ja"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Config{Env: "stg", Region: "ap-northeast-1", Profile: "p1", Lang: "ja"}
	if cfg != want {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestParsePositionalBackwardCompat(t *testing.T) {
	cfg, err := Parse([]string{"prod", "us-east-1", "myprofile", "ja"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Config{Env: "prod", Region: "us-east-1", Profile: "myprofile", Lang: "ja"}
	if cfg != want {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestParseDefaultRegion(t *testing.T) {
	cfg, err := Parse(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Region != defaultRegion {
		t.Fatalf("got region %q, want %q", cfg.Region, defaultRegion)
	}
}

func TestParseMissingValue(t *testing.T) {
	if _, err := Parse([]string{"--env"}); err == nil {
		t.Fatal("expected error for missing --env value")
	}
	if _, err := Parse([]string{"--env", "-r"}); err == nil {
		t.Fatal("expected error when value looks like a flag")
	}
}

func TestParseUnknownOption(t *testing.T) {
	if _, err := Parse([]string{"--bogus"}); err == nil {
		t.Fatal("expected error for unknown option")
	}
}

func TestParseHelp(t *testing.T) {
	if _, err := Parse([]string{"-h"}); err != HelpRequested {
		t.Fatalf("got %v, want HelpRequested", err)
	}
	if _, err := Parse([]string{"--help"}); err != HelpRequested {
		t.Fatalf("got %v, want HelpRequested", err)
	}
}

func TestParseVersion(t *testing.T) {
	if _, err := Parse([]string{"-v"}); err != VersionRequested {
		t.Fatalf("got %v, want VersionRequested", err)
	}
	if _, err := Parse([]string{"--version"}); err != VersionRequested {
		t.Fatalf("got %v, want VersionRequested", err)
	}
}

func TestParseDoubleDashPassesThroughPositionals(t *testing.T) {
	cfg, err := Parse([]string{"--", "-prod", "us-east-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Env != "-prod" || cfg.Region != "us-east-1" {
		t.Fatalf("got %+v", cfg)
	}
}

func TestParseExplicitFlagsOverridePositionalDefaults(t *testing.T) {
	cfg, err := Parse([]string{"--region", "eu-west-1", "prod"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Region != "eu-west-1" {
		t.Fatalf("got region %q, want eu-west-1", cfg.Region)
	}
	if cfg.Env != "prod" {
		t.Fatalf("got env %q, want prod", cfg.Env)
	}
}
