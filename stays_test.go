package stays

import (
	"reflect"
	"testing"
	"time"
)

// ---- helpers ---------------------------------------------------------------

func ev(ts, building, room, guest, typ string) Event {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		panic(err)
	}
	return Event{Time: t, Building: building, Room: room, Guest: guest, Type: typ}
}

// summary turns stays into "ID: TYPE TYPE ..." strings, easy to compare and read.
func summary(stays []Stay) []string {
	out := []string{}
	for _, s := range stays {
		line := s.ID + ":"
		for _, e := range s.Events {
			line += " " + e.Type
		}
		out = append(out, line)
	}
	return out
}

func check(t *testing.T, got []Stay, want []string) {
	t.Helper()
	if g := summary(got); !reflect.DeepEqual(g, want) {
		t.Errorf("\n got: %q\nwant: %q", g, want)
	}
}

// ---- Part 1: every room has exactly ONE stay -------------------------------

func TestPart1(t *testing.T) {
	events := []Event{
		ev("2024-03-05T20:10:00Z", "TOWER-B", "0412", "Ana Souza", "ROOM_SERVICE"),
		ev("2024-03-05T14:00:00Z", "TOWER-A", "0412", "Bruno Lima", "CHECK_IN"),
		ev("2024-03-06T10:00:00Z", "TOWER-B", "0412", "Ana Souza", "CHECK_OUT"),
		ev("2024-03-05T13:45:00Z", "TOWER-B", "0412", "Ana Souza", "CHECK_IN"),
		ev("2024-03-06T11:00:00Z", "TOWER-A", "0412", "Bruno Lima", "CHECK_OUT"),
		ev("2024-03-06T09:15:00Z", "TOWER-B", "0412", "Ana Souza", "MINIBAR"),
		ev("2024-03-05T22:00:00Z", "TOWER-A", "0412", "Bruno Lima", "ROOM_SERVICE"),
	}
	check(t, GroupStays(events), []string{
		"TOWER-B-0412#1: CHECK_IN ROOM_SERVICE MINIBAR CHECK_OUT",
		"TOWER-A-0412#1: CHECK_IN ROOM_SERVICE CHECK_OUT",
	})
}

// ---- Part 2: rooms are REUSED after checkout -------------------------------

func TestPart2(t *testing.T) {
	events := []Event{
		ev("2024-03-06T09:15:00Z", "TOWER-B", "0412", "Ana Souza", "MINIBAR"),
		ev("2024-03-05T14:00:00Z", "TOWER-A", "0412", "Bruno Lima", "CHECK_IN"),
		ev("2024-03-06T15:30:00Z", "TOWER-B", "0412", "Carla Dias", "CHECK_IN"),
		ev("2024-03-05T13:45:00Z", "TOWER-B", "0412", "Ana Souza", "CHECK_IN"),
		ev("2024-03-06T11:00:00Z", "TOWER-A", "0412", "Bruno Lima", "CHECK_OUT"),
		ev("2024-03-06T10:00:00Z", "TOWER-B", "0412", "Ana Souza", "CHECK_OUT"),
		ev("2024-03-07T08:00:00Z", "TOWER-B", "0412", "Carla Dias", "CHECK_OUT"),
		ev("2024-03-05T20:10:00Z", "TOWER-B", "0412", "Ana Souza", "ROOM_SERVICE"),
		ev("2024-03-06T21:00:00Z", "TOWER-B", "0412", "Carla Dias", "LAUNDRY"),
		ev("2024-03-05T22:00:00Z", "TOWER-A", "0412", "Bruno Lima", "ROOM_SERVICE"),
	}
	check(t, GroupStays(events), []string{
		"TOWER-B-0412#1: CHECK_IN ROOM_SERVICE MINIBAR CHECK_OUT",
		"TOWER-A-0412#1: CHECK_IN ROOM_SERVICE CHECK_OUT",
		"TOWER-B-0412#2: CHECK_IN LAUNDRY CHECK_OUT",
	})
}
