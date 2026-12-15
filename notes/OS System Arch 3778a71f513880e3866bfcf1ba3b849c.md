# OS System Arch

# Operating Systems: System Architecture

> What changed: your notes are word for word as you wrote them, only regrouped. Everything from AI is in "Check (from AI)" boxes. The loop sits once at the bottom and covers all topics.
> 

Topics: 1. System Architecture · 2. CPU · 3. Memory · 4. Storage · 5. Network · 6. Kernel · 7. File System · 8. Program vs Process · 9. Process Management · 10. User space vs kernel Space, Device Drivers, System calls

---

## 1. System Architecture

### My notes

- System has resources
- Kernel is most important part of the os why ⇒ cuz ist controll all resureces its like core of os

> 💡 so based on all of this u can think that all other things is just apps people made to make it easier for use , or easier to add something to it
> 

### Check (from AI)

- **[ADDED]** Your aside is a good first intuition. One thing to keep in mind: those "apps" (shell, GUI, tools) still have to go through the kernel to touch any resource. That is exactly your last topic (system calls), so the aside connects there.
- **[ADDED]** Trap: "controls all resources" does not mean the kernel runs everything. It decides who gets what and when, the work itself is done by processes and hardware.

---

## 2. CPU

### My notes

- cpu ⇒ is just where the excution happen
- consists of cores ⇒ named processor
- prevously in old days there was only one core every process fight over it now its not like this any more ⇒ this comes with challange in schudling part
like if i have two cores and fetch variblie from memory and i put it in each on cash
and one thered update this varibale and the other need to know that this varible changed too
this named cash syncordizeds
- Executes machine level instructions

### Check (from AI)

- **[CORRECTED]** "cash syncordizeds" is called **cache coherence**. Your example is exactly the problem it solves: a write by one core must eventually become visible to all cores, and if two cores write the same address everyone must see the writes in the same order. [Source 1]
- **[CORRECTED]** This is more a cache/memory-consistency problem than a scheduling problem, and the hardware handles it with a coherence protocol built into the CPU. [Source 1] Scheduling still gets harder with many cores (which process goes on which core), so your "challenge in scheduling" is not wrong, it is just a different challenge sitting next to coherence.
- **[ADDED]** Trap: "one thread" in your example means one thread running on a core. Coherence is tracked per cache block, not per variable, so two unrelated variables sitting in the same block can slow each other down. This is called false sharing. [Source 1]
- **[UNVERIFIED - from memory]** "cores ⇒ named processor": usually a processor (chip/package) contains several cores, and the OS often shows each core as a "CPU". The terms get used loosely, so check how your book defines it.
- **[UNVERIFIED - from memory]** In the single-core days processes did not run at the same time, they took turns very fast (time slicing). So "fight over it" is right, but only one ran at any instant.

---

## 3. Memory

### My notes

- the trip from cpu to memory is slow ⇒ that why apply use it in good form
- fast and volatile ⇒ meaning is that power off then all u loose all ur data
- store process states and data
- limited
- slower than cpu cache

### Check (from AI)

- **[ADDED]** The first line is a bit unclear to me ("apply use it in good form"). If you mean "apps should use memory carefully, because every trip is slow", that is the reason caches exist. Tell me what you meant and I'll fix this box.
- **[ADDED]** "fast" is relative: faster than storage, slower than CPU cache (you wrote both, so your notes are consistent).

---

## 4. Storage

### My notes

- Persisted storage
- HDD, SDD
- Slower than memory

### Check (from AI)

- **[ADDED]** "SDD" should be SSD (solid-state drive). Your line stays as you wrote it.
- **[ADDED]** Persisted is the opposite of volatile from the Memory topic: power off, data stays.

---

## 5. Network

### My notes

- Communicates with hosts
- NIC
- Protocol implementations

### Check (from AI)

- **[ADDED]** NIC = network interface card/controller, the hardware piece. "Protocol implementations" (TCP/IP etc.) is software, and in most OSes it lives in the kernel. That is another reason the kernel is the "core".
- **[UNVERIFIED - from memory]** Network stack in the kernel is true for Linux, Windows and BSD, some special systems move it to user space.

---

## 6. Kernel

### My notes

- The core of the os
- manages resources
- Os is more than the kernel
    - GUI, COMMANDS LIne, Ui and tooling
    - distros ⇒ is about extra tooling

### Check (from AI)

- **[ADDED]** Distro (distribution) = a kernel plus a chosen set of tools, libraries and a package manager, packaged together. Your "extra tooling" is the right idea.
- **[ADDED]** Trap: the kernel is not an app you start. It is already running before any process exists, and it keeps running underneath all of them.

### Diagram

```mermaid
flowchart TD
    A["Apps: GUI, command line, tooling"] --> B["Kernel"]
    B --> C["CPU"]
    B --> D["Memory"]
    B --> E["Storage"]
    B --> F["Network"]
```

How to read it: apps never talk to the hardware directly, they go through the kernel, and the kernel manages the four resources from your notes. (not rendered)

---

## 7. File System

### My notes

- Storage mostly blocks of bytes
- we like work with file system
- file system is just an abstraction of bytes
- files stored in disk in this way ⇒ btrfs, ext4, fat32, NFTS, tmpfs

all of this things have abstraction to make it easy for users to use but the cost of it that we make it slower

### Check (from AI)

- **[CORRECTED]** tmpfs is not a way of storing files on disk. It keeps all its files in virtual memory (RAM, and swap if enabled), no files are created on your hard drive, and if you unmount it everything in it is lost. [Source 2] So it belongs in the "volatile" bucket of your Memory topic, not the Storage one.
- **[ADDED]** "NFTS" should be NTFS. Your line stays as is.
- **[ADDED]** The "cost" part is true but not the whole story. An abstraction costs extra work per operation, but file systems also cache and batch, which can make things faster than raw blocks for normal use. Good question for the discussion stage.
- **[ADDED]** Trap: btrfs, ext4, fat32, NTFS are different ways to lay out files on blocks, not different kinds of disks.

---

## 8. Program vs Process

### My notes

- Program ⇒ compiled executable
- Process ⇒ instance of program
- Process ⇒ is program in motion

### Check (from AI)

- **[ADDED]** "compiled" is the common case, but a script (e.g. a Python file) is also a program. Safer: program = the passive thing stored on disk, process = the running copy with its own state in memory.
- **[ADDED]** Trap: one program can have many processes at the same time (open the same app twice, you get two processes).

---

## 9. Process Management

### My notes

- Kernel manages Processs
- Schedules Process for cpu
- Switches a process for another
- Grant access to resurces

### Check (from AI)

- **[ADDED]** "Switches a process for another" is called a context switch. It costs time (save one process's state, load another's), so switching too often hurts.
- **[ADDED]** This topic is where CPU cores (topic 2) and processes (topic 8) meet: the scheduler decides which process runs on which core.

---

## 10. User space vs kernel Space, Device Drivers, System calls

### My notes

(headings only for now, no notes yet. Add yours here, I won't write them for you.)

### Check (from AI)

- **[ADDED]** Hint for connecting them to the rest: an app (user space) asks the kernel for something through a system call, the kernel does it on the hardware through a device driver. Try to write your own version in your own words first.

---

## The Loop (covers all topics above)

### Stage 4: Discuss it with AI

- You wrote that abstraction makes things slower. When does an abstraction (like a file system) make things faster instead? What did the cache idea from CPU/Memory teach you about it?
- Cache coherence: why can't we just make the cores share one cache? What do we lose?
- If tmpfs is "a file system in memory", what is the difference between it and just a variable in memory? Why is it still useful?
- Your aside says "everything else is just apps". Where exactly is the line between kernel and app, and what happens when an app needs a resource?
- What connects the CPU, process management and context switch? What breaks first if there are 1000 processes and 2 cores?
- Which of my topics is the weakest in my notes right now, and why? (Topic 10 is empty.)

### Stage 5: Project and implementation blocks

**Project:** Mini toy kernel simulator. A small program that pretends to be a tiny OS: it has resources, runs "processes" on "cores", handles system calls and has a tiny file system.

**Test input:** your own examples from the notes: 2 cores, one shared variable updated by one thread while the other core has an old copy; and a process that wants to read a file.

Block 1: Resource model   (topics 1, 2, 3, 4, 5)

- Input: a config like cores = 2, memory size, storage size
- Output: a structure that holds CPU cores, memory, storage and NIC and can report what is free
- Done when: I can print the resources and their free amounts
- Depends on: none

Block 2: Program vs Process   (topic 8)

- Input: a program definition (name, list of instructions)
- Output: a process created from it, with its own id and state; two processes from one program stay independent
- Done when: creating 2 processes from 1 program and changing one does not change the other
- Depends on: Block 1

Block 3: Process table and states   (topic 9)

- Input: new processes
- Output: a table where each process is ready, running or finished
- Done when: a process moves through the states correctly and bad moves are refused
- Depends on: Block 2

Block 4: Scheduler on one core   (topics 2, 9)

- Input: a list of processes and how long each needs
- Output: the order they ran in, with context switches counted
- Done when: for 3 processes with known times, the order and total switches match what I calculated by hand
- Depends on: Block 3

Block 5: Two cores with cache sync   (topic 2)

- Input: 2 cores, each with its own cache, one shared variable in memory
- Output: after core A writes the variable, core B reads the new value, not the old one
- Done when: the scenario from my notes works, and I can show what goes wrong without the sync step
- Depends on: Block 1

Block 6: System call layer   (topics 6, 9, 10)

- Input: a request from a process, like "read file" or "use memory"
- Output: the kernel checks it, grants or refuses access, and returns a result
- Done when: a process cannot touch a resource without going through this layer
- Depends on: Block 3

Block 7: Tiny file system   (topics 4, 7)

- Input: byte blocks as storage, create/write/read by file name
- Output: files that I can use by name, and a counter of how many block accesses each operation used
- Done when: I can create, write and read a file, and I can show the extra cost vs raw blocks
- Depends on: Block 1, Block 6

Block 8 (twist): tmpfs mode   (topics 3, 7)

- Input: same file system as Block 7, but backed by memory instead of storage
- Output: same API, faster, but a "reboot" wipes everything
- Done when: after a simulated reboot, Block 7 files are still there and tmpfs files are gone
- Depends on: Block 7

### Stage 6: My attempt WITHOUT AI

(empty on purpose, this is yours)
Attempt every block yourself first, even if broken. For each block write: how long it took, where I got stuck, what I assumed.

### Stage 7: Discuss the blocks with AI

(empty on purpose, this is yours)
Bring: my attempt, my stuck points, my assumptions. Ask for hints first, solutions last.

### Stage 8: AI implements each block independently

Run this prompt one block at a time, after Stages 6 and 7 for that block:

```
Implement ONLY Block <N>: <name> in <language>.
- Input: <exact input>
- Output: <exact output>
- Done when: <exact condition>
- Constraints: standalone, testable on its own with the fake input; do not implement other blocks.
- Include a few tests and explain the 3 key decisions.
```

### Stage 9: Read the AI code yourself

- [ ]  Can I explain every line without looking anything up?
- [ ]  What is different from my attempt, and which is better, and why?
- [ ]  What input would break it (empty, huge, duplicate, out of order)?
- [ ]  Does it match my notes (the concept, the numbers)? Where does it cheat?
- [ ]  What would I rename or simplify?
- [ ]  Can I rewrite this block from memory tomorrow?

---

## Practice (all topics, one place)

1. [Recall] Name the four resources the kernel manages in your notes, and say which of them is volatile.
2. [Explain-back] Explain cache coherence using your two-cores example, in your own words, without the word "cache sync".
3. [Apply] A machine has 2 cores and 4 processes that each need to run. What does the kernel have to do, and which action is the context switch?
4. [Spot the mistake] "ext4, NTFS and tmpfs are all ways to store files on a disk." What is wrong?
5. [Explain-back] Why can a program exist without any process, but a process cannot exist without a program?
6. [Apply] An app wants to read a file. Walk through who does what: app, system call, kernel, file system, storage.

## Answer Key

(type `>`  before this heading in Notion to turn it into a toggle)

1. CPU, memory, storage, network. Memory is volatile: power off and the data is gone, storage is persisted.
2. Each core keeps its own copy of the variable in its cache. When one core writes, the hardware makes sure the other core sees the new value and not the stale copy. Why it matters: without it the cores would disagree about the same variable. [Source 1]
3. The scheduler picks 2 processes to run on the cores and keeps the other 2 waiting. When it takes a running process off a core and puts another on, that is the context switch (save one process's state, load the other's).
4. tmpfs is not on disk: it keeps its files in virtual memory and loses them when unmounted. ext4 and NTFS are real disk file systems. [Source 2]
5. A program is just the passive code on disk. A process is a running instance created from it, so it needs a program to start from. Also one program can have many processes.
6. The app makes a system call asking to read. The kernel checks it and passes it to the file system, which turns the file name into blocks of bytes. Storage returns the bytes, and the kernel gives the result back to the app.

## Quick revision sheet

- OS = kernel + extra tooling (GUI, command line, distro stuff). Kernel is the core that manages resources.
- Four resources: CPU, memory, storage, network.
- CPU: cores, executes machine instructions. Many cores ⇒ cache coherence problem + scheduling problem.
- Memory: fast, volatile, limited, slower than CPU cache.
- Storage: persisted, slower than memory.
- File system = abstraction over blocks of bytes. Easy to use, costs some speed. tmpfs lives in memory, not on disk.
- Program = passive, on disk. Process = running instance.
- Kernel manages processes: schedules, switches, grants access to resources.
- Apps reach the kernel via system calls (fill in your own notes for topic 10).

## Review schedule

- Day 1: recall. Answer Practice 1 and 4 without looking.
- Day 3: explain-back and spot-the-mistake. Practice 2 and 5, then find the mistake in a friend's or your own sentence.
- Day 7: apply with fresh numbers. Redo Practice 3 with 3 cores and 7 processes.
- Day 14: mixed review of all practice questions, and redo one block from scratch without AI.

## Sources

1. General-Purpose Multicore Architectures. arXiv, 2024. https://arxiv.org/pdf/2408.12999. Supports: cache coherence rules (writes become visible to all cores, same order of writes), coherence tracked per cache block, false sharing.
2. tmpfs documentation. Linux kernel documentation (kernel.org), undated. https://docs.kernel.org/filesystems/tmpfs.html. Supports: tmpfs keeps files in virtual memory, nothing on disk, data lost on unmount.

## Changelog

- **Flagged:** "cash syncordizeds" ⇒ cache coherence (and not only a scheduling problem), tmpfs is not on disk, "NFTS" and "SDD" typos, "apply use it in good form" unclear, program is not always "compiled".
- **Added (Check boxes only):** false sharing, context switch, distro meaning, NIC meaning, abstraction can also speed things up, one Mermaid diagram.
- **Left alone:** every line of your notes is verbatim, only regrouped. Topic 10 is empty because you have not written notes there yet.
- **Not included on purpose:** your attempt (Stage 6 and 7) and any block code.