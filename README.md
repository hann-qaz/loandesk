# Loan Desk

Use Go 1.26 or newer. Run these commands from the project root.

```sh
go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 8 -members 5
for i in 1 2 3 4 5 6; do go run -race ./exercises/a$i; done
go test -race -count=10 ./...
go vet ./...
gofmt -l .
```

## Default output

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

## Exercises

1. Each goroutine writes to its own index in fees. The main goroutine reads the slice only after Wait returns.
2. A single sender sends the IDs in order. With two workers, the second worker can finish before the first one.
3. The buffer already holds 42 and 7. A third send blocks the only goroutine before it reaches the receive.
   ```text
   fatal error: all goroutines are asleep - deadlock!
   ```
4. Stopping at zero prints only 42 and 7. Zero is a real ID, so we lose it and all later IDs unless we check ok.
5. When both cases are ready, select can pick the send even after cancellation. Draining lets main wait until the producer closes its channel.
6. Both workers can read 10 and both write 11, losing one increment. Getting 20000 once does not make the other runs safe.

The unsafe counter printed 16486, 10708 and 20000 in three runs. The race detector reported

```text
==================
WARNING: DATA RACE
Read at 0x00c0000121c8 by goroutine 7:
```

## Design

1. The producer closes jobs. Each coordinator waits for its group and closes results or the simulation channel. If one worker closed results, another could still send and panic.
2. A worker blocked on a plain send cannot see cancellation. If the reader leaves, the coordinator waits forever.
3. Cancellation stops the run early. The number of results already sent depends on scheduling, so the count may be incomplete.
4. The mutex protects the loans map. Checking and recording a loan under the same lock prevents two members from seeing the same book as free.
5. Setting the loan days of ID 7 to zero frees one more book. I expected eight successful loans out of 36 attempts. Runs with 1 and 8 workers gave the same changed lines below. More workers can process books at once, and the order of results can change. The member who gets each book can also vary between runs.

```text
Sequential 8
Channel 8
Mutex 8
Borrowed 8, rejected 28
Available after returns 8
```

There were still 12 records, 3 members and no available books immediately after borrowing.
