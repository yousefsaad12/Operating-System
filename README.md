# MiniOS — Miniature Operating System Simulator

A modular Operating System simulator written in **Go**, built block-by-block to explore core OS concepts: device abstractions, hardware resource management, process lifecycle & state machines, CPU scheduling algorithms, and concurrent device shutdowns.

---

## Project Structure

```text
.
├── devices/
│   ├── device.go        # Device (Write) & Shutdowner interfaces
│   ├── disk.go          # Simulated Disk device with latency
│   ├── printer.go       # Simulated Printer device with latency
│   └── nvme.go          # NVMe device supporting sync, two-pass, and constrained dependency shutdown
├── hardware/
│   ├── machine.go       # Thread-safe Machine resource manager (CPU cores, RAM, storage, devices)
│   ├── core.go          # Core struct with private L1 cache and entry invalidation
│   ├── main_memory.go   # Shared MainMemory storage
│   ├── cache.go         # CacheSystem coordinating multi-core L1 reads, writes, and cache coherence
│   └── cache_test.go    # Unit tests verifying stale reads (sync off) vs. fresh reads (sync on)
├── program/
│   └── program.go       # Static Program blueprint (name, total execution time)
├── process/
│   ├── process.go       # Process struct (PID, ProgramName, State machine, execution timings)
│   └── processTable.go  # ProcessTable tracking processes by PID and spawning isolated instances
├── scheduler/
│   ├── scheduler.go     # Common Scheduler interface
│   ├── cooperative.go   # Non-preemptive FCFS scheduler + context switch counter
│   ├── round-robin.go   # Preemptive time-sliced scheduler + context switch counter
│   └── metrics.go       # Response & turnaround time calculations and reporting
├── notes/               # Study notes on OS architecture
├── tasks/               # Implementation roadmap and block specifications
├── main.go              # Entry point
└── go.mod               # Go module definition (os-scheduler)
```

---

## Implemented Blocks (1–11)

| Block | Component | Description |
| :---: | :--- | :--- |
| **1** | `devices/` | Uniform `Device` interface (`Write`) implemented by `Disk` and `Printer`. |
| **2** | `process/process.go` | Process record tracking total, remaining, start, and finish times. |
| **3** | `scheduler/cooperative.go` | Non-preemptive FCFS (`CooperativeScheduler`). |
| **4** | `scheduler/round-robin.go` | Preemptive time-sliced scheduling (`RoundRobinScheduler`). |
| **5** | `scheduler/metrics.go` | Per-process and average response & turnaround time metrics. |
| **6** | `devices/nvme.go` | Synchronous sequential NVMe shutdown. |
| **7** | `devices/nvme.go` | Concurrent two-pass NVMe shutdown (`StartShutdown` + `Wait`). |
| **8** | `devices/nvme.go` | Constrained concurrent shutdown with semaphore concurrency limits and device dependencies (`DependOn`, `StartShutdownWithLimit`). |
| **9** | `hardware/machine.go` | Thread-safe `Machine` resource manager tracking total, used, and free CPU cores, RAM (MB), storage blocks, and attached devices with `Alloc`, `Release`, and `PrintStatus`. |
| **10** | `program/`, `process/`, `scheduler/` | `Program` vs. `Process` separation, `ProcessTable` PID tracking & isolated spawning, enforced state machine (`READY`, `RUNNING`, `BLOCKED`, `FINISHED`), and accurate context switch counting in both schedulers (excluding self-preemption). |
| **11** | `hardware/cache.go` | Multi-core `CacheSystem` with private per-core L1 caches (`core.go`), shared `MainMemory` (`main_memory.go`), and toggleable cache coherence demonstrating stale reads vs. invalidation-based fresh reads. |

---

## Process State Machine

```text
READY ──► RUNNING ──► FINISHED
  ▲         │  ▲
  │         ▼  │
  │      BLOCKED
  └─────────┘ (also RUNNING ──► READY on preemption)
```

Invalid transitions (such as `FINISHED -> RUNNING`) are rejected with an error by `Process.SetState`.

---

## Roadmap (Blocks 12–15)

- [ ] **Block 12:** Kernel & System Call Layer (`kernel/kernel.go`)
- [ ] **Block 13:** Tiny Block File System (`fs/tinyfs.go`)
- [ ] **Block 14:** `tmpfs` Mode & `kernel.Reboot()` (`fs/tmpfs.go`)
- [ ] **Block 15:** Full MiniOS Integration & Summary Report (`main.go`)

---

## Getting Started

### Prerequisites
- Go **1.27+** (or any recent Go toolchain compatible with `go.mod`)

### Build & Run
```bash
# Build all packages
go build ./...

# Run the simulator
go run .
```
