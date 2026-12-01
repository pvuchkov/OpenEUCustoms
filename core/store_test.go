package core

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func TestWorkspaceRoundTrip(t *testing.T) {
	s := Store{filepath.Join(t.TempDir(), "nested", "local.db")}
	d, _ := Scenario("relocation")
	draft := Draft{ID: "one", Name: "Example draft", Declaration: d}
	if e := s.SaveDraft(draft); e != nil {
		t.Fatal(e)
	}
	draft.Name = "Revised"
	if e := s.SaveDraft(draft); e != nil {
		t.Fatal(e)
	}
	if e := s.SaveProfile(Profile{ID: "one", Party: Party{Name: "Example Trader Ltd."}}); e != nil {
		t.Fatal(e)
	}
	drafts, e := s.Drafts()
	if e != nil || len(drafts) != 1 || drafts[0].Name != "Revised" || drafts[0].Declaration.Items[0].Additional[0] != "C01" {
		t.Fatal(drafts, e)
	}
	profiles, e := s.Profiles()
	if e != nil || len(profiles) != 1 || profiles[0].Party.Name != "Example Trader Ltd." {
		t.Fatal(profiles, e)
	}
}
func TestSequence(t *testing.T) {
	s := Store{filepath.Join(t.TempDir(), "counter.db")}
	const workers = 8
	var wg sync.WaitGroup
	nums := make(chan uint64, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, e := s.Next("synthetic", workers)
			if e != nil {
				t.Error(e)
				return
			}
			nums <- n
		}()
	}
	wg.Wait()
	close(nums)
	seen := map[uint64]bool{}
	for n := range nums {
		seen[n] = true
	}
	if len(seen) != workers {
		t.Fatal(seen)
	}
	if _, e := s.Next("synthetic", workers); e == nil {
		t.Fatal("counter wrapped")
	}
}
func TestScenarios(t *testing.T) {
	for name, want := range map[string]string{"blank": "", "commercial": "000", "relocation": "C01"} {
		t.Run(name, func(t *testing.T) {
			m, e := Scenario(name)
			if e != nil || m.Dataset != "H1" || len(m.Items) != 1 {
				t.Fatal(m, e)
			}
			if want != "" && fmt.Sprint(m.Items[0].Additional) != "["+want+"]" {
				t.Fatal(m)
			}
			if len(Validate(m)) == 0 {
				t.Fatal("unfilled template passed")
			}
		})
	}
}
