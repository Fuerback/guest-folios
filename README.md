# Group Guest Stays: live coding exercise

Thanks for taking the time! This is a live session. Think out loud, ask questions whenever
something is unclear, and don't worry about finishing everything. How you approach the
problem matters as much as the final code.

## Setup (please do this before the call)

You need **Go 1.21 or newer** (`go version`).

```bash
cd <this folder>
go test ./...
```

You should see `TestPart1` and `TestPart2` **fail**. That's expected, because the function is
still empty. If you see that, you're ready.

## Ground rules

- Use your own editor and share your screen during the session.
- You may use the Go standard library and its docs (pkg.go.dev).
- **AI assistants (Copilot, Cursor, ChatGPT, etc.): Permitted but do not ask the AI to solve the problem for you**
- You only need to change `stays.go`.

---

## The problem

A hotel's billing system exported every event from all of its buildings into one list, and
the list got **shuffled**. Implement `GroupStays` in `stays.go` to rebuild each guest
**stay**, with its events in the order they happened.

The input is already parsed for you: a `[]Event` (see `stays.go`). Every timestamp is UTC.

### Rules

- A room is identified by `Building` + `Room`. Room `0412` exists in several buildings,
  and those are different rooms.
- `Guest` is informational only. Do not use it to identify a stay.
- A stay starts with `CHECK_IN` and ends with `CHECK_OUT`. Everything in between
  (`MINIBAR`, `LAUNDRY`, …) belongs to that stay.
- No two events for the same room have the same timestamp.

### Output

A `[]Stay`, ordered by check-in time (earliest first). Each stay has:

- `ID`: `"<Building>-<Room>#<n>"`, where `n` is this room's n-th stay (1, 2, …).
- `Events`: all the events of the stay, in time order (`CHECK_IN` first, `CHECK_OUT` last).

---

### Part 1: one stay per room

Each room has **exactly one** stay, so every ID ends in `#1`.

Run it with: `go test -run Part1 ./...`

Example (shown in time order here, but the input is shuffled):

```
TOWER-A 0412  CHECK_IN, ROOM_SERVICE, CHECK_OUT
TOWER-B 0412  CHECK_IN, ROOM_SERVICE, MINIBAR, CHECK_OUT
```

The expected result (TOWER-B checked in first) is:

```
TOWER-B-0412#1: CHECK_IN ROOM_SERVICE MINIBAR CHECK_OUT
TOWER-A-0412#1: CHECK_IN ROOM_SERVICE CHECK_OUT
```

### Part 2: rooms are reused

**Only start this once Part 1 passes.**

After a `CHECK_OUT`, the same room can get a new guest. A room never hosts two stays at the
same time, but it can host many stays over time. Each one is a separate `Stay` with its own
number: `TOWER-B-0412#1`, `TOWER-B-0412#2`, …

Run everything with: `go test ./...`

Expected result for `TestPart2`:

```
TOWER-B-0412#1: CHECK_IN ROOM_SERVICE MINIBAR CHECK_OUT
TOWER-A-0412#1: CHECK_IN ROOM_SERVICE CHECK_OUT
TOWER-B-0412#2: CHECK_IN LAUNDRY CHECK_OUT
```
