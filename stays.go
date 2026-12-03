package stays

import "time"

// Event is one line of the billing export. It is already parsed for you.
type Event struct {
	Time     time.Time // always UTC
	Building string
	Room     string
	Guest    string // informational only — do NOT use it to identify a stay
	Type     string // CHECK_IN, CHECK_OUT, or a charge type ("MINIBAR", "LAUNDRY", ...)
}

// Stay is one guest stay in one room.
type Stay struct {
	ID     string  // "<Building>-<Room>#<n>", n = this room's n-th stay (1-based)
	Events []Event // all events of the stay, CHECK_IN first, CHECK_OUT last, in time order
}

// GroupStays turns the shuffled events into stays, ordered by check-in time
// (earliest first). See README.md for the rules.
func GroupStays(events []Event) []Stay {
	// TODO: your code here
	return nil
}
