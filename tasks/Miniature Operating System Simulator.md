# MiniOS — Miniature Operating System Simulator

**Go Module / Repo:** `minios-sim` (extends your existing `os-scheduler` codebase)  
**Stage:** Stage 5 & 6 — Implementation Blocks (Go)  
**Covers:** OS System Architecture (Topics 1–10) + CPU Scheduling & Async Shutdown

---

## Completed Foundation (Blocks 1–8)

- [x] **Block 1: Device interface** (`devices/device.go`) — Uniform `Write()` across `Disk` and `Printer`
- [x] **Block 2: Process record** (`process/process.go`) — Tracks total, remaining, start, and finish times
- [x] **Block 3: Cooperative runner** (`scheduler/cooperative.go`) — Non-preemptive FCFS (`B=62s`, `C=64s` on `A=60, B=2, C=2`)
- [x] **Block 4: Round-robin runner** (`scheduler/round-robin.go`) — Preemptive time-sliced execution (`slice = 5s`)
- [x] **Block 5: Scheduling metrics** (`scheduler/metrics.go`) — Response and turnaround comparisons
- [x] **Block 6: Synchronous shutdown** (`devices/nvme.go`) — Sequential NVMe shutdown (`N × duration`)
- [x] **Block 7: Two-pass shutdown** (`devices/nvme.go`) — Pass 1 starts all (`StartShutdown`), Pass 2 waits (`Wait`)
- [x] **Block 8: Constrained shutdown twist** (`devices/nvme.go`) — Semaphore limit (`max 2`) + dependency (`NVMe-3` waits for `NVMe-1`)

---

## Remaining Implementation Blocks (Blocks 9–15)

### Block 9: Hardware Resource Manager (`hardware/machine.go`)
- **Topics:** 1, 2, 3, 4, 5 (System Architecture, CPU, Memory, Storage, Network)
- **Input:** Config (`cpuCores`, `memoryMB`, `storageBlocks`) + your existing `[]devices.Device` slice
- **Output:** A `Machine` struct tracking total, used, and free resources with `Alloc` and `Release` methods
- **Done when:**
  - I can initialize the simulated machine and print free resources.
  - I can allocate and release RAM and storage blocks.
  - Over-allocating returns an explicit error.
- **Depends on:** Block 1 (`devices`)

### Block 10: Process Table & State Machine (`process/process.go` + `scheduler/`)
- **Topics:** 8, 9 (Program vs. Process, Process Management)
- **Input:** Your existing `Process` struct extended with `PID`, `ProgramName`, `State` (`READY`, `RUNNING`, `BLOCKED`, `FINISHED`), and a `ProcessTable`
- **Output:** A process table tracking all processes by PID, enforcing valid state transitions, and counting context switches in your schedulers
- **Done when:**
  - Spawning 2 processes from 1 `Program` definition keeps their runtime state isolated.
  - Valid moves (`READY -> RUNNING -> FINISHED`) succeed, and bad moves (`FINISHED -> RUNNING`) return an error.
  - `CooperativeScheduler` and `RoundRobinScheduler` count context switches accurately (excluding self-preemption when only 1 process remains).
- **Depends on:** Blocks 2, 3, 4, 9

### Block 11: Two Cores with L1 Cache Sync (`hardware/cache.go`)
- **Topics:** 2, 3 (CPU, Cache Coherence, Memory)
- **Input:** 2 `Core` structs (each with a private `l1Cache map[string]int`), 1 shared `MainMemory` map, and a `coherencyEnabled` flag
- **Output:** `ReadVar` and `WriteVar` methods demonstrating stale reads when sync is off vs. fresh reads via cache invalidation when sync is on
- **Done when:**
  - `Core 0` and `Core 1` both read `x = 1` into their L1 caches.
  - `Core 0` writes `x = 99`.
  - With `coherencyEnabled = false`, `Core 1` still reads the stale `1`.
  - With `coherencyEnabled = true`, `Core 0`'s write invalidates `Core 1`'s cache entry so `Core 1` reads `99`.
- **Depends on:** Block 9

### Block 12: Kernel & System Call Layer (`kernel/kernel.go`)
- **Topics:** 6, 9, 10 (Kernel, Process Management, User Space vs. Kernel Space, Device Drivers, System Calls)
- **Input:** A `SyscallRequest` from a `PID` (`SYS_ALLOC_MEM`, `SYS_WRITE_DEV`, `SYS_FS_WRITE`, `SYS_FS_READ`)
- **Output:** A `Kernel` struct holding unexported `machine`, `procTable`, and `fs` fields that validates PID and state before touching resources
- **Done when:**
  - User code cannot directly mutate hardware or storage without calling `kernel.Syscall()`.
  - Calls from an unknown PID or a `FINISHED` process are rejected with an error.
  - Calls from a `RUNNING` process succeed and update resource usage.
- **Depends on:** Blocks 9, 10

### Block 13: Tiny Block File System (`fs/tinyfs.go`)
- **Topics:** 4, 7 (Storage, File System)
- **Input:** Fixed-size byte blocks (e.g., `32` blocks × `64` bytes) and file operations by name (`Create`, `Write`, `Read`, `Delete`)
- **Output:** A `TinyFS` struct mapping file names to block indexes, plus a counter tracking total block accesses (metadata lookups + data block reads/writes)
- **Done when:**
  - Creating, writing, reading, and deleting a `100-byte` file through `kernel.Syscall()` succeeds and uses `2` data blocks.
  - The block-access counter clearly shows the extra metadata cost compared to `2` raw block writes.
- **Depends on:** Blocks 9, 12

### Block 14 (Twist): `tmpfs` Mode & Reboot (`fs/tmpfs.go` + `kernel/kernel.go`)
- **Topics:** 3, 7 (Volatile Memory vs. Persistent Storage, File System)
- **Input:** A common `FileSystem` interface implemented by both `TinyFS` (storage-backed) and `TmpFS` (RAM-backed, capped by `Machine` memory)
- **Output:** Identical file API across both mounts (`/disk` and `/tmp`), lower access cost on `TmpFS`, and a `kernel.Reboot()` method
- **Done when:**
  - The same file operations work on both `TinyFS` and `TmpFS` without changing caller code.
  - After `kernel.Reboot()`, `TinyFS` files survive while all `TmpFS` files vanish and their RAM is freed.
- **Depends on:** Block 13

### Block 15: Full MiniOS Integration & Report (`main.go`)
- **Topics:** All Topics (1–10)
- **Input:** Your existing Blocks 1–8 simulation combined with Blocks 9–14
- **Output:** One unified execution trace and summary report covering the full OS lifecycle:
  1. Machine boot & resource initialization
  2. Multi-core stale cache vs. cache invalidation
  3. FCFS vs. Round-Robin scheduling metrics + context switches
  4. Syscall validation (rejected invalid PID vs. granted `RUNNING` process)
  5. `TinyFS` vs. `TmpFS` file operations & `kernel.Reboot()` persistence check
  6. Sequential vs. Two-Pass vs. Constrained NVMe shutdown timings
- **Done when:** Running `go run main.go` executes the entire simulation end-to-end with zero manual edits and prints one clean report.
- **Depends on:** Blocks 1–14

---

## Dependency Map

```text
Block 1 (Devices) ──► Block 9 (Machine) ──┬──► Block 11 (L1 Cache Sync)
                                          │
Blocks 2–4 (Process/Sched) ───────────────┴──► Block 10 (Process Table & States)
                                                    │
                                                    ▼
                                               Block 12 (Kernel & Syscalls)
                                                    │
                                                    ▼
                                               Block 13 (TinyFS)
                                                    │
                                                    ▼
                                               Block 14 (tmpfs & Reboot)
                                                    │
Blocks 5–8 (Metrics & NVMe Shutdown) ───────────────┴──► Block 15 (Full Report)