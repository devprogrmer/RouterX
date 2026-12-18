package main

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

// Simulate loss of the controller after each durable transition, including
// the gap between a successful target update and the next local fsync.
func TestFleetRecovery(t *testing.T) {
	plan := fleetPlan{Epoch: 1, Waves: [][]fleetMember{
		{{Host:"canary"}}, {{Host:"west"},{Host:"east"}},
	}}
	for _, direction := range []string{"resume","rollback"} {
		t.Run(direction,func(t *testing.T){
			for stop := 1; stop <= 12; stop++ {
				remaining := stop
				state := fleetState{Epoch:1, Phase:"ready",Wave:1,Done:1}
				live := map[string]bool{"canary":true}
				changes := map[string]int{}
				var order []string
				var disk []byte
				crash := errors.New("power loss")
				checkpoint := func() error {
					remaining--
					if remaining == 0 { return crash }
					return nil
				}
				save := func(event string, i int) error {
					var err error
					disk,err = json.Marshal(state)
					if err != nil { t.Fatal(err) }
					return checkpoint()
				}
				send := func(m fleetMember, op string) error {
					switch op {
					case "before","after":
						if live[m.Host] != (op=="after"){t.Fatal("unexpected installed state",m.Host)}
					case "apply","restore":
						if live[m.Host] != (op=="apply") {
							live[m.Host]=op=="apply"
							changes[m.Host]++
							order=append(order,m.Host)
						}
						if err:=checkpoint();err!=nil{return err}
					default:
						t.Fatal("unknown operation")
					}
					return nil
				}
				action := "advance"
				if direction == "rollback" {
					state.Phase,state.Wave,state.Done="complete",2,3
					live["west"],live["east"]=true,true
					action="rollback"
				}
				if err:=reconcileWave(plan,&state,action,2,save,send); err!=nil {
					if err:=json.Unmarshal(disk,&state);err!=nil{t.Fatal(err)}
					if state.Phase!="complete" && state.Phase!="reverted" {
						if err:=reconcileWave(plan,&state,direction,2,save,send);err!=nil{t.Fatal(err)}
					}
				}
				want, phase := []string{"west","east"},"complete"
				if direction=="rollback"{want,phase=[]string{"east","west","canary"},"reverted"}
				if !reflect.DeepEqual(order,want) || state.Phase!=phase || state.Pending {
					t.Fatalf("interruption %d left %v %s",stop,order,state.Phase)
				}
				for _, count := range changes { if count!=1 { t.Fatal("duplicate ownership change") } }
			}
		})
	}
}

func TestFleetHealthPause(t *testing.T) {
	plan := fleetPlan{Epoch:1,Waves:[][]fleetMember{{{Host:"canary"}},{{Host:"next"}}}}
	state := fleetState{Epoch:1, Phase:"ready",Wave:1,Done:1}
	save := func(string,int)error{return nil}
	calls:=0
	send := func(m fleetMember, op string) error {
		calls++
		if m.Host!="canary" || op!="after"{t.Fatal("expanded despite failed canary")}
		return errFleet
	}
	for _,action:=range []string{"advance","advance","resume"}{
		if reconcileWave(plan,&state,action,2,save,send)==nil || state.Phase!="paused"{t.Fatal("ignored health pause")}
	}
	if calls!=2 || state.Done!=1 {t.Fatal("replayed advance or lost progress")}
}
