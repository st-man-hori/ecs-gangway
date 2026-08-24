// Package cliconfig parses ecs-gangway's command line arguments, supporting
// both the modern --flag form and the legacy positional form for backward
// compatibility with the original shell script.
package cliconfig

import (
	"fmt"
)

const defaultRegion = "ap-northeast-1"

const Usage = `Usage:
  ecs-gangway [ENV] [REGION] [PROFILE] [LANG]
  ecs-gangway [--env ENV] [--region REGION] [--profile PROFILE] [--lang ja|en]

Options:
  -e, --env ENV         Filter keyword for cluster/service names (e.g. prod, stg, dev)
  -r, --region REGION   AWS region (default: ap-northeast-1)
  -p, --profile PROFILE AWS CLI profile name
  -l, --lang LANG       UI language: ja or en
  -h, --help            Show this help
  -v, --version         Show version
`

// Config holds the resolved CLI options.
type Config struct {
	Env     string
	Region  string
	Profile string
	Lang    string
}

// HelpRequested is returned by Parse when -h/--help was given; it is not an
// error, just a signal to print Usage and exit 0.
var HelpRequested = fmt.Errorf("help requested")

// VersionRequested is returned by Parse when -v/--version was given; it is
// not an error, just a signal to print the version and exit 0.
var VersionRequested = fmt.Errorf("version requested")

// Parse interprets args (typically os.Args[1:]).
func Parse(args []string) (Config, error) {
	cfg := Config{Region: defaultRegion}
	var positional []string

	takeValue := func(flag string, i int) (string, int, error) {
		if i+1 >= len(args) || args[i+1] == "" || args[i+1][0] == '-' {
			return "", i, fmt.Errorf("option %s requires a value", flag)
		}
		return args[i+1], i + 1, nil
	}

	regionSet := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-e", "--env":
			v, ni, err := takeValue(arg, i)
			if err != nil {
				return Config{}, err
			}
			cfg.Env, i = v, ni
		case "-r", "--region":
			v, ni, err := takeValue(arg, i)
			if err != nil {
				return Config{}, err
			}
			cfg.Region, i = v, ni
			regionSet = true
		case "-p", "--profile":
			v, ni, err := takeValue(arg, i)
			if err != nil {
				return Config{}, err
			}
			cfg.Profile, i = v, ni
		case "-l", "--lang":
			v, ni, err := takeValue(arg, i)
			if err != nil {
				return Config{}, err
			}
			cfg.Lang, i = v, ni
		case "-h", "--help":
			return Config{}, HelpRequested
		case "-v", "--version":
			return Config{}, VersionRequested
		case "--":
			positional = append(positional, args[i+1:]...)
			i = len(args)
		default:
			if len(arg) > 0 && arg[0] == '-' {
				return Config{}, fmt.Errorf("unknown option: %s", arg)
			}
			positional = append(positional, arg)
		}
	}

	// Backward compatibility: ENV REGION PROFILE LANG positional form.
	if cfg.Env == "" && len(positional) > 0 {
		cfg.Env = positional[0]
	}
	if !regionSet && len(positional) > 1 {
		cfg.Region = positional[1]
	}
	if cfg.Profile == "" && len(positional) > 2 {
		cfg.Profile = positional[2]
	}
	if cfg.Lang == "" && len(positional) > 3 {
		cfg.Lang = positional[3]
	}

	return cfg, nil
}
