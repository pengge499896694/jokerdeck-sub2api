package service

import (
	"sort"
	"strings"
)

type AccountPoolModelCoverage struct {
	Model             string `json:"model"`
	TotalAccounts     int    `json:"total_accounts"`
	AvailableAccounts int    `json:"available_accounts"`
	Allowed           bool   `json:"allowed"`
}
type AccountPoolCoverage struct {
	GroupID              int64                      `json:"group_id"`
	TotalAccounts        int                        `json:"total_accounts"`
	AvailableAccounts    int                        `json:"available_accounts"`
	TotalModels          int                        `json:"total_models"`
	AvailableModels      int                        `json:"available_models"`
	UncataloguedAccounts int                        `json:"uncatalogued_accounts"`
	Models               []AccountPoolModelCoverage `json:"models"`
}

// Coverage reflects current scheduling and isolation state. It sends no probe
// and deliberately does not invent a model catalog for unrestricted accounts.
func BuildAccountPoolCoverage(group *Group, accounts []Account, requested []string) AccountPoolCoverage {
	out := AccountPoolCoverage{GroupID: group.ID, TotalAccounts: len(accounts), Models: []AccountPoolModelCoverage{}}
	catalog := map[string]bool{}
	original := make([]*Account, len(accounts))
	add := func(model string) {
		model = strings.TrimSpace(model)
		if model != "" && !strings.ContainsAny(model, "*?") {
			catalog[model] = true
		}
	}
	for _, model := range requested {
		add(model)
	}
	if group.ModelAllowlist.Enabled {
		for _, model := range group.ModelAllowlist.Models {
			add(model)
		}
	}
	for i := range accounts {
		a := &accounts[i]
		original[i] = accountWithoutHealthIsolation(a)
		if group.Status == StatusActive && a.IsSchedulable() {
			out.AvailableAccounts++
		}
		mapping := a.GetModelMapping()
		if len(mapping) == 0 {
			out.UncataloguedAccounts++
		}
		for model := range mapping {
			add(model)
		}
	}
	names := make([]string, 0, len(catalog))
	for model := range catalog {
		names = append(names, model)
	}
	sort.Strings(names)
	for _, model := range names {
		item := AccountPoolModelCoverage{Model: model, Allowed: group.ModelAllowlist.Allows(model)}
		for i := range accounts {
			a := &accounts[i]
			// Count configured support separately from the health isolation predicate.
			if original[i].IsModelSupported(model) {
				item.TotalAccounts++
			}
			if item.Allowed && group.Status == StatusActive && a.IsSchedulable() && a.IsModelSupported(model) {
				item.AvailableAccounts++
			}
		}
		if item.TotalAccounts > 0 && item.Allowed {
			out.TotalModels++
		}
		if item.AvailableAccounts > 0 {
			out.AvailableModels++
		}
		out.Models = append(out.Models, item)
	}
	return out
}
