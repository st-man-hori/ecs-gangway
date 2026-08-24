// Package selector implements the pure filtering/detection rules used to
// narrow down clusters, services and to guard production connections.
package selector

import "strings"

// FilterByKeyword returns the items containing keyword as a substring. If
// keyword is empty, or nothing matches, all items are returned unfiltered —
// mirroring the original script's "fall back to full list" behavior.
func FilterByKeyword(items []string, keyword string) []string {
	if keyword == "" {
		return items
	}
	var matched []string
	for _, item := range items {
		if strings.Contains(item, keyword) {
			matched = append(matched, item)
		}
	}
	if len(matched) == 0 {
		return items
	}
	return matched
}

// DetectEnv guesses an environment keyword from a cluster name when the user
// didn't pass --env, so that later service filtering still has a keyword to
// work with.
func DetectEnv(clusterName string) string {
	switch {
	case strings.Contains(clusterName, "prd"), strings.Contains(clusterName, "prod"):
		return "prd"
	case strings.Contains(clusterName, "stg"):
		return "stg"
	default:
		return "dev"
	}
}

// IsProduction reports whether the cluster/env combination should trigger
// the production confirmation guardrail.
func IsProduction(clusterName, env string) bool {
	return strings.Contains(clusterName, "prd") ||
		strings.Contains(clusterName, "prod") ||
		env == "prd" || env == "prod"
}
