package main

import (
	model "github.com/goharbormaster/harbormaster/pkg/plugins"
)

// ConnectionSchema: the mock drydock needs no infrastructure — only
// where its persistent fake inventory lives.
var ConnectionSchema = []model.ConnFieldSchema{
	{
		Key:         "statePath",
		Hint:        "Path of the JSON state file where the mock records simulated VMs on this host.",
		Label:       "State file path",
		Labels:      map[string]string{"en": "State file path"},
		Type:        "text",
		Placeholder: "harbormaster-mock-drydock.json (system temp dir)",
	},
}

// AdditionalSchema declares deployment-wide additional fields.
var AdditionalSchema = []model.AdditionalFieldSchema{
	{
		ConnFieldSchema: model.ConnFieldSchema{
			Key:         "maxConcurrentVMOperations",
			Hint:        "How many VM operations this drydock may run in parallel (1 = sequential, safest on small hosts).",
			Label:       "Max concurrent VM operations",
			Labels:      map[string]string{"en": "Max concurrent VM operations"},
			Type:        "number",
			Placeholder: "1",
			Default:     "1",
		},
	},
}

// SettingsSchema declares plugin settings editable in
// Settings → Drydocks (delivered via PluginConfig.Settings at Init).
var SettingsSchema = []model.SettingsFieldSchema{}

// PerNodeSchema is unused by the mock (networks/disks are accepted
// and recorded, but nothing is configured anywhere).
var PerNodeSchema = []model.PerNodeFieldSchema{}
