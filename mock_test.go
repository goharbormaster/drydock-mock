package main

import (
	"path/filepath"
	"testing"

	model "github.com/goharbormaster/harbormaster/pkg/plugins"
)

func newMock(t *testing.T) (*MockDrydock, string) {
	t.Helper()
	m := &MockDrydock{}
	if err := m.Init(model.PluginConfig{Conn: map[string]string{
		"statePath": filepath.Join(t.TempDir(), "mock-state.json"),
	}}); err != nil {
		t.Fatal(err)
	}
	return m, m.statePath
}

func TestMockLifecycle(t *testing.T) {
	m, _ := newMock(t)
	create := model.CreateVMArgs{
		VMArgs:   model.VMArgs{ClusterName: "demo", Name: "demo-worker-01"},
		CPU:      2,
		RAM:      2048,
		Template: "ubuntu-24.04",
	}
	if err := m.CreateVM(create); err != nil {
		t.Fatal(err)
	}
	ip, err := m.GetVMIP(create.VMArgs)
	if err != nil || ip == "" {
		t.Fatalf("GetVMIP = %q, %v", ip, err)
	}
	state, err := m.GetVMPowerState(create.VMArgs)
	if err != nil || state != model.PowerStateOn {
		t.Fatalf("power = %q, %v", state, err)
	}

	// A fresh plugin instance (new process) sees the persisted VM.
	m2, _ := newMock(t)
	m2.statePath = m.statePath
	ip2, err := m2.GetVMIP(create.VMArgs)
	if err != nil || ip2 != ip {
		t.Fatalf("persisted GetVMIP = %q, %v (want %q)", ip2, err, ip)
	}

	if err := m.StopVM(create.VMArgs); err != nil {
		t.Fatal(err)
	}
	if _, err := m.GetVMIP(create.VMArgs); err == nil {
		t.Fatal("GetVMIP on powered-off VM must fail")
	}
	if err := m.StartVM(create.VMArgs); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteVM(model.DeleteVMArgs{VMArgs: create.VMArgs}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.GetVMIP(create.VMArgs); err == nil {
		t.Fatal("GetVMIP after delete must fail")
	}
	// Delete is idempotent.
	if err := m.DeleteVM(model.DeleteVMArgs{VMArgs: create.VMArgs}); err != nil {
		t.Fatalf("second DeleteVM: %v", err)
	}
}

func TestMockCreateResumeAndForce(t *testing.T) {
	m, _ := newMock(t)
	args := model.CreateVMArgs{VMArgs: model.VMArgs{ClusterName: "c", Name: "n1"}, CPU: 1, RAM: 1024}
	if err := m.CreateVM(args); err != nil {
		t.Fatal(err)
	}
	ip1, _ := m.GetVMIP(args.VMArgs)
	// Resume without force keeps the same IP.
	if err := m.CreateVM(args); err != nil {
		t.Fatal(err)
	}
	ip2, _ := m.GetVMIP(args.VMArgs)
	if ip1 != ip2 {
		t.Fatalf("resume changed IP: %q -> %q", ip1, ip2)
	}
}
