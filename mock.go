package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	model "github.com/goharbormaster/harbormaster/pkg/plugins"
)

// MockDrydock is a fake drydock for tests, demos, and UI development:
// it pretends to provision VMs, persisting a fake inventory in a
// local JSON state file so CreateVM/GetVMIP/power/delete behave
// across plugin process restarts. No infrastructure is touched —
// guest provisioning against mock IPs will of course fail at the
// SSH/kubeadm stage; the mock exists to exercise HarborMaster's own
// orchestration, scheduling, and UI flows end-to-end up to that
// point (and the full lifecycle of power/delete/cleanup paths).
type MockDrydock struct {
	statePath string
}

type mockVM struct {
	ClusterName string          `json:"clusterName"`
	Name        string          `json:"name"`
	Template    string          `json:"template,omitempty"`
	CPU         int             `json:"cpu"`
	RAMMB       int             `json:"ramMb"`
	Power       string          `json:"power"` // on|off
	IP          string          `json:"ip"`
	Disks       []model.Disk    `json:"disks,omitempty"`
	Networks    []model.Network `json:"networks,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
}

type mockState struct {
	NextIP int                `json:"nextIp"`
	VMs    map[string]*mockVM `json:"vms"`
}

func (m *MockDrydock) Init(config model.PluginConfig) error {
	path := strings.TrimSpace(config.Conn["statePath"])
	if path == "" {
		path = filepath.Join(os.TempDir(), "harbormaster-mock-drydock.json")
	}
	m.statePath = path
	return nil
}

func (m *MockDrydock) resolvedPath() string {
	if m.statePath != "" {
		return m.statePath
	}
	return filepath.Join(os.TempDir(), "harbormaster-mock-drydock.json")
}

func (m *MockDrydock) load() (*mockState, error) {
	st := &mockState{NextIP: 10, VMs: map[string]*mockVM{}}
	data, err := os.ReadFile(m.resolvedPath())
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return nil, fmt.Errorf("read mock state: %w", err)
	}
	if len(data) == 0 {
		return st, nil
	}
	if err := json.Unmarshal(data, st); err != nil {
		return nil, fmt.Errorf("parse mock state: %w", err)
	}
	if st.VMs == nil {
		st.VMs = map[string]*mockVM{}
	}
	if st.NextIP <= 0 {
		st.NextIP = 10
	}
	return st, nil
}

func (m *MockDrydock) save(st *mockState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	path := m.resolvedPath()
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create mock state dir: %w", err)
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write mock state: %w", err)
	}
	return os.Rename(tmp, path)
}

func mockKey(clusterName, vmName string) string { return clusterName + "/" + vmName }

func (m *MockDrydock) mutate(fn func(st *mockState) error) error {
	st, err := m.load()
	if err != nil {
		return err
	}
	if err := fn(st); err != nil {
		return err
	}
	return m.save(st)
}

func (m *MockDrydock) CreateVM(cfg model.CreateVMArgs) error {
	return m.mutate(func(st *mockState) error {
		key := mockKey(cfg.ClusterName, cfg.Name)
		vm, exists := st.VMs[key]
		if exists && !cfg.Force {
			// Resume: refresh recorded spec, power on.
			vm.CPU, vm.RAMMB = cfg.CPU, cfg.RAM
			vm.Disks, vm.Networks = cfg.Disks, cfg.Networks
			vm.Power = "on"
			slog.Info("mock VM already exists, resuming", "cluster", cfg.ClusterName, "name", cfg.Name, "ip", vm.IP)
			return nil
		}
		if !exists {
			vm = &mockVM{
				ClusterName: cfg.ClusterName,
				Name:        cfg.Name,
				IP:          fmt.Sprintf("192.0.2.%d", st.NextIP),
				CreatedAt:   time.Now().UTC(),
			}
			st.NextIP++
			st.VMs[key] = vm
		}
		vm.Template = cfg.Template
		vm.CPU, vm.RAMMB = cfg.CPU, cfg.RAM
		vm.Disks, vm.Networks = cfg.Disks, cfg.Networks
		vm.Power = "on"
		slog.Info("mock VM created", "cluster", cfg.ClusterName, "name", cfg.Name, "ip", vm.IP, "template", cfg.Template)
		return nil
	})
}

func (m *MockDrydock) DeleteVM(cfg model.DeleteVMArgs) error {
	return m.mutate(func(st *mockState) error {
		key := mockKey(cfg.ClusterName, cfg.Name)
		if _, ok := st.VMs[key]; !ok {
			slog.Debug("mock VM not found, skipping deletion", "cluster", cfg.ClusterName, "name", cfg.Name)
			return nil
		}
		delete(st.VMs, key)
		slog.Info("mock VM deleted", "cluster", cfg.ClusterName, "name", cfg.Name)
		return nil
	})
}

func (m *MockDrydock) lookup(clusterName, vmName string) (*mockVM, error) {
	st, err := m.load()
	if err != nil {
		return nil, err
	}
	vm, ok := st.VMs[mockKey(clusterName, vmName)]
	if !ok {
		return nil, fmt.Errorf("mock VM %q not found for cluster %q", vmName, clusterName)
	}
	return vm, nil
}

func (m *MockDrydock) setPower(cfg model.VMArgs, power string) error {
	return m.mutate(func(st *mockState) error {
		vm, ok := st.VMs[mockKey(cfg.ClusterName, cfg.Name)]
		if !ok {
			return fmt.Errorf("mock VM %q not found for cluster %q", cfg.Name, cfg.ClusterName)
		}
		vm.Power = power
		slog.Info("mock VM power state changed", "cluster", cfg.ClusterName, "name", cfg.Name, "power", power)
		return nil
	})
}

func (m *MockDrydock) GetVMIP(cfg model.VMArgs) (string, error) {
	vm, err := m.lookup(cfg.ClusterName, cfg.Name)
	if err != nil {
		return "", err
	}
	if vm.Power != "on" {
		return "", fmt.Errorf("mock VM %q is powered %s", cfg.Name, vm.Power)
	}
	return vm.IP, nil
}

func (m *MockDrydock) StartVM(cfg model.VMArgs) error { return m.setPower(cfg, "on") }
func (m *MockDrydock) StopVM(cfg model.VMArgs) error  { return m.setPower(cfg, "off") }

func (m *MockDrydock) GetVMPowerState(cfg model.VMArgs) (model.PowerState, error) {
	vm, err := m.lookup(cfg.ClusterName, cfg.Name)
	if err != nil {
		return model.PowerStateUnknown, err
	}
	if vm.Power == "on" {
		return model.PowerStateOn, nil
	}
	return model.PowerStateOff, nil
}
