# loandesk

Concurrency in Go — The Loan Desk (`github.com/anonimakk34-hash/loandesk`).

## How to Run

### Part A — Exercises

```bash
go run -race ./exercises/a1
go run -race ./exercises/a2
go run -race ./exercises/a3
go run -race ./exercises/a4
go run -race ./exercises/a5
go run -race ./exercises/a6
```

### Part B — Command

```bash
go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 4 -members 3
go run ./cmd/loandesk -workers 1
go run ./cmd/loandesk -workers 8
go run ./cmd/loandesk -members 5
go run ./cmd/loandesk -workers 0
```

### Tests and Verification

```bash
gofmt -l .
go vet ./...
go test -race -count=10 ./...
```

> **Windows note:** Running with `-race` requires a 64-bit `gcc` on `PATH` (for example, `C:\msys64\ucrt64\bin`).

---

## Output of `go run ./cmd/loandesk`

```text
Loaded 12 books from books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
```

---

## Part A — README Questions

### A1 — Fees in parallel
The `fees` slice is allocated once before launching any goroutines and is never resized. Each goroutine writes only to its own unique index `fees[i]`, so no two goroutines touch the same element, and `wg.Wait()` completes before `main` reads the slice.

### A2 — Hand-off on an unbuffered channel
In A2(b), a single goroutine sends the six IDs sequentially on an unbuffered channel, so each send must rendezvous with `main`'s receive before the next ID can be sent, preserving exact order. In a two-worker pool, two goroutines pull books and send results concurrently on one channel, so whichever worker finishes first delivers its result first and arrival order depends on scheduling.

### A3 — Trace a buffered channel
When `ids <- 0` is moved above `fmt.Println("receive", <-ids)`, the program deadlocks with:

```text
fatal error: all goroutines are asleep - deadlock!
```

Both slots of the 2-element buffer are already filled (`42` and `7`), so the third send blocks waiting for space. Because `main` is the only goroutine, nothing can receive from `ids` to free a slot.

### A4 — Zero can be a real message
Stopping when `id == 0` prints only `42` and `7`, dropping `0`, `18`, `23`, and `51`. Because `0` is a valid book ID in the catalog, the loop must inspect the second return value `ok` to tell a real `0` apart from a closed, drained channel.

### A5 — Stop a producer
When both `<-done` and `ch <- n` are ready in a `select`, Go chooses between them at random rather than giving priority to `<-done`, so the producer can still send another number after `close(done)`. Draining `ch` with `for range ch` discards any remaining value and waits until `defer close(ch)` confirms the producer goroutine has exited.

### A6 — Lost updates
First three lines of the race report from the unsafe counter (`go run -race ./exercises/a6`):

```text
WARNING: DATA RACE
Read at 0x00c00000c108 by goroutine 9:
  main.main.func1()
```

Even when an unprotected run happens to print `20000`, it still has a data race because `n++` performs separate read, increment, and write steps without synchronization. Starting from `n = 2`, one losing interleaving is: Worker A reads `2`, Worker B reads `2`, Worker A writes `3`, and Worker B writes `3`, ending at `3` instead of `4`.

---

## Part C — Design Questions

### 1. Who closes `jobs`, `results`, and the outcomes channel? Why can a worker not close `results`?
- **`jobs`** is closed by `feed` (the sole producer) via `defer close(jobs)`, including on early cancellation.
- **`results`** is closed by the coordinator goroutine inside `Run` after `wg.Wait()` confirms `feed` and all workers have exited.
- **The outcomes channel (`ch` in `Simulate`)** is closed by the coordinator goroutine inside `Simulate` after `wg.Wait()` confirms all member goroutines have exited.

A worker cannot close `results` because multiple workers send on it concurrently. If one worker closed `results` while another worker was still sending (or also attempted to close it), the program would panic (`send on closed channel` or `close of closed channel`).

### 2. What would happen if only the producer checked `done` and the workers sent with a plain `results <- r`?
Closing `done` would stop `feed` and close `jobs`, which releases workers waiting to receive from `jobs`, but any worker already blocked on `results <- r` with no reader would block forever. Because that worker never returns, `wg.Wait()` in the coordinator never finishes, `results` never closes, and those goroutines leak.

### 3. Why does the command never print the count of the cancelled run?
A cancelled run stops partway through the catalog and may still deliver an in-flight value after `close(done)`. That produces a partial, timing-dependent count that does not represent the catalog and can vary across runs and worker counts.

### 4. What exactly does the mutex in `Registry` protect? Why must the check and the update happen under one lock?
`Registry.mu` protects the `loans` map across every read and write (`Borrow`, `Return`, `Holder`, and `Available`). (`books` is populated in `NewRegistry` and never modified afterward.) Keeping the existence/availability check and the map update inside a single lock prevents a check-then-act race: if the lock were released between checking `r.loans[id]` and writing `r.loans[id] = member`, two members could both observe the book as available and both succeed in borrowing it, overwriting the first loan.

### 5. Changing ID 7 from `30` loan days to `0`

**Prediction (default `-members 3`):** Setting ID 7's `loan_days` to `0` raises available books from `7` to `8` out of `12`. Across 3 members trying 12 books each (`36` attempts), `8` succeed and `36 - 8 = 28` are rejected.

**Observed output (`-workers 1` and `-workers 8` produced identical output):**

```text
Loaded 12 books from books.csv
Records 12
Sequential 8
Channel 8
Mutex 8
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 8, rejected 28
Available after simulation 0
Available after returns 8
```

**Lines that change:**
- `Sequential 7` -> `Sequential 8`
- `Channel 7` -> `Channel 8`
- `Mutex 7` -> `Mutex 8`
- `Borrowed 7, rejected 29` -> `Borrowed 8, rejected 28`
- `Available after returns 7` -> `Available after returns 8`

**Lines unchanged:** `Loaded 12 books from books.csv`, `Records 12`, `Every ID seen once: true`, `Cancelled run stopped`, `Members 3 tried 12 books each`, and `Available after simulation 0`.

**What changes inside the program even though the output does not:**
- In `Run`, 8 worker goroutines pull from `jobs` and send on `results` concurrently instead of 1, changing goroutine scheduling, the arrival order of `Result` values into `Collect`, and which workers are active when the cancelled run closes `done`.
- In `WithMutex`, 1 worker scans indices `0..11` sequentially with no lock contention, whereas 8 workers stride by `8` (workers `0..3` check 2 books each; workers `4..7` check 1 book each) and contend on `mu` when incrementing `n`.
- Setting ID 7 to `0` removes it from `EarlierLoan` in `Registry`, so all 3 members now race to borrow ID 7 instead of getting `ErrOnLoan` against `EarlierLoan`.
