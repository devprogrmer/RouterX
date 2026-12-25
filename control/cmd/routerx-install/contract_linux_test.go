package main

import (
	"encoding/json"
	"strconv"
	"testing"
)

// Simulate a lost acknowledgement at every position of the second wave.
// Only the serialized journal survives, including the pending member.
func FuzzFleetContract(f *testing.F) {
	f.Add(uint8(0), uint8(0))
	f.Add(uint8(31), uint8(31))
	f.Fuzz(func(t *testing.T, width, position uint8) {
		count := 1 + int(width)%32
		lost := 1 + int(position)%count
		wave := make([]fleetMember, count)
		for i := range wave {
			wave[i].Host = strconv.Itoa(i + 1)
		}
		plan := fleetPlan{Waves: [][]fleetMember{{{Host: "0"}}, wave}}
		state := fleetState{Phase: "ready", Wave: 1, Done: 1}
		var journal []byte
		save := func(string, int) error {
			var err error
			journal, err = json.Marshal(state)
			return err
		}
		next := 1
		send := func(m fleetMember, verb string) error {
			switch verb {
			case "before", "after":
				return nil
			case "apply":
				if m.Host != strconv.Itoa(next) || !state.Pending {
					t.Fatal("out of order or unrecorded application")
				}
				next++
				if next == lost+1 {
					return errFleet
				}
			case "restore":
				next--
				if m.Host != strconv.Itoa(next) {
					t.Fatal("restore order")
				}
			default:
				t.Fatal("unexpected operation")
			}
			return nil
		}
		if reconcileWave(plan, &state, "advance", 2, save, send) == nil {
			t.Fatal("lost acknowledgement committed")
		}
		state = fleetState{}
		if err := json.Unmarshal(journal, &state); err != nil || state.Phase != "paused" ||
			state.Done != lost || !state.Pending {
			t.Fatal("pending member lost on restart", err)
		}
		if err := reconcileWave(plan, &state, "rollback", 2, save, send); err != nil ||
			next != 0 || state.Done != 0 || state.Pending || state.Phase != "reverted" {
			t.Fatal("rollback did not restore the full prefix", err)
		}
	})
}
