package main

import (
	"log/slog"
	"os"
	"strings"

	model "github.com/goharbormaster/harbormaster/pkg/plugins"
	"github.com/hashicorp/go-plugin"
)

// pluginLoggerHandler renders JSON log lines in the hclog shape the
// go-plugin host expects (@message/@level keys, lowercase level).
func pluginLoggerHandler() slog.Handler {
	return slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.MessageKey:
				a.Key = "@message"
			case slog.LevelKey:
				a.Key = "@level"
				a.Value = slog.StringValue(strings.ToLower(a.Value.String()))
			}
			return a
		},
	})
}

func main() {
	slog.SetDefault(slog.New(pluginLoggerHandler()))
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: model.Handshake,
		Plugins: map[string]plugin.Plugin{
			model.DrydockPluginName: &model.DrydockPlugin{Impl: &MockDrydock{}},
		},
	})
}

func (m *MockDrydock) GetConnectionSchema() ([]model.ConnFieldSchema, error) {
	return ConnectionSchema, nil
}

func (m *MockDrydock) GetAdditionalSchema() ([]model.AdditionalFieldSchema, error) {
	return AdditionalSchema, nil
}

func (m *MockDrydock) GetSettingsSchema() ([]model.SettingsFieldSchema, error) {
	return SettingsSchema, nil
}

func (m *MockDrydock) GetPerNodeSchema() ([]model.PerNodeFieldSchema, error) {
	return PerNodeSchema, nil
}
