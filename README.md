# Mock Drydock

<a href="#contributors"><img src="https://img.shields.io/badge/all_contributors-0-orange.svg?style=flat-square" alt="All Contributors"></a>

A fake drydock for tests, demos, and UI development. It pretends to provision VMs and records them in a local JSON state file, so HarborMaster's orchestration (deploy/delete/power flows, jobs, status mirroring, UI) can be exercised without any infrastructure.

> **Note:** guest provisioning (SSH, kubeadm) intentionally cannot work — the mock has no real machines. Deploy jobs will fail at the guest-preparation stage; power/delete/cleanup paths and the whole HarborMaster control flow around them work fully.

## Installation via HarborMaster CLI

Install this drydock into HarborMaster from its GitHub release
(SHA-256-verified) with one command:

```bash
harbormaster drydock install goharbormaster/drydock-mock
# or by bare name via the plugin index (latest release):
harbormaster drydock install mock
```

Requires the `drydocks:manage` permission on the HarborMaster server.
Afterwards the plugin appears in the Drydocks view with its connection
settings. Building from source is covered below.

## Connection fields

| Field | Required | Description |
|---|---|---|
| `statePath` | no | JSON state file for the fake inventory. Empty = `harbormaster-mock-drydock.json` in the OS temp dir. Delete the file to reset the mock. |

Additional field: `maxConcurrentVMOperations` (host-level concurrency cap for VM operations, default `1`).

## Behavior

- **CreateVM** registers a fake VM (CPU/RAM/disks/networks/template recorded in the state file), assigns a deterministic documentation-range IP (`192.0.2.10`, `.11`, …), and powers it on. Re-running without `force` resumes the existing entry (same IP); `force` recreates it.
- **GetVMIP** returns the assigned IP while powered on.
- **StartVM/StopVM/GetVMPowerState** toggle and report the recorded power state.
- **DeleteVM** removes the entry (idempotent).

State is persisted across plugin process restarts, so the host's per-job plugin launches see a consistent inventory.


## Contributors

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->

This project follows the [all-contributors](https://github.com/all-contributors/all-contributors) specification. Contributions of any kind welcome!
