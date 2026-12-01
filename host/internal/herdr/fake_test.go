package herdr

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"
)

type fakeAgent struct {
	Address, App, Status, Name, Space, SpaceName, Folder, Machine string
	Turn                                                          int
	// State is the hc state; empty means live.
	State string
	// NoApp leaves app out of the herdr-app listing so only hc knows it.
	NoApp bool
	// NoName leaves name out of the herdr-app listing so only hc knows it.
	NoName bool
	// Cwd is the hc working directory; empty means Folder.
	Cwd string
}

// fakeHerdr is a scriptable stand-in for both binaries.
type fakeHerdr struct {
	mu             sync.Mutex
	Reachable      bool
	AppOpen        bool
	Focused        string
	Agents         []fakeAgent
	SendError      *Output
	InterruptError *Output
	Started        []bool
	ReadText       string
	ReadArgs       []string
	Interrupt      string
	Sent           []string
	Interrupted    []string
	FocusCalls     [][]string
	FocusFails     map[string]bool
	HCCalls        int
}

func newFake() *fakeHerdr {
	return &fakeHerdr{Reachable: true, AppOpen: true, Focused: "t5", Agents: []fakeAgent{
		{Address: "t5", App: "omp", Status: "idle", Space: "sp1", SpaceName: "Yonetim", Folder: `C:\Proje\firca`, Turn: 10},
	}}
}

func (f *fakeHerdr) client() *Client {
	return &Client{Runner: f, Sleep: func(context.Context, time.Duration) {}}
}

func (f *fakeHerdr) HerdrApp(_ context.Context, args []string) Output {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.Reachable || !f.AppOpen {
		return Output{Code: 1, Stderr: "herdr-app closed"}
	}
	switch {
	case len(args) == 0:
		f.FocusCalls = append(f.FocusCalls, nil)
		return Output{}
	case args[0] == "status":
		return Output{Stdout: mustJSON(map[string]any{"agent": f.Focused})}
	case args[0] == "ls":
		return Output{Stdout: f.spacesJSON()}
	case args[0] == "do":
		f.FocusCalls = append(f.FocusCalls, args)
		if f.FocusFails[args[1]] {
			return Output{Code: 1, Stderr: "failed"}
		}
		return Output{Stdout: `{"ok":true}`}
	}
	return Output{Code: 1, Stderr: "unknown"}
}

func mustJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func (f *fakeHerdr) spacesJSON() string {
	spaces := map[string]map[string]any{}
	var order []string
	for _, a := range f.Agents {
		id := a.Space
		if id == "" {
			id = "sp1"
		}
		sp, ok := spaces[id]
		if !ok {
			sp = map[string]any{"id": id, "name": a.SpaceName, "folder": a.Folder, "terminals": []any{}}
			if a.Machine != "" {
				sp["machine"] = a.Machine
			}
			spaces[id] = sp
			order = append(order, id)
		}
		term := map[string]any{"terminal": a.Address, "status": a.Status}
		if !a.NoApp {
			term["app"] = a.App
		}
		if a.Name != "" && !a.NoName {
			term["name"] = a.Name
		}
		sp["terminals"] = append(sp["terminals"].([]any), term)
	}
	var list []any
	for _, id := range order {
		sp := spaces[id]
		sp["tabs"] = []any{map[string]any{"id": "tb1", "terminals": sp["terminals"]}}
		delete(sp, "terminals")
		list = append(list, sp)
	}
	return mustJSON(map[string]any{"spaces": list})
}

func (f *fakeHerdr) HC(_ context.Context, args []string) Output {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.HCCalls++
	if !f.Reachable {
		return Output{Code: 1, Stderr: "unavailable"}
	}
	switch args[0] {
	case "ls":
		var terms []any
		for _, a := range f.Agents {
			state, cwd := a.State, a.Cwd
			if state == "" {
				state = "live"
			}
			if cwd == "" {
				cwd = a.Folder
			}
			terms = append(terms, map[string]any{
				"address": a.Address, "agent": a.App, "cwd": cwd, "name": nilIfEmpty(a.Name),
				"state": state, "status": a.Status, "turn": a.Turn, "where": a.SpaceName + " / 1",
			})
		}
		return Output{Stdout: mustJSON(map[string]any{"terminals": terms})}
	case "read":
		f.ReadArgs = args
		return Output{Stdout: lastLines(f.ReadText, args)}
	case "interrupt":
		if f.InterruptError != nil {
			return *f.InterruptError
		}
		target := args[len(args)-1]
		for _, a := range f.Agents {
			if a.Address == target {
				f.Interrupted = append(f.Interrupted, target)
				outcome := f.Interrupt
				if outcome == "" {
					outcome = "stopped"
				}
				return Output{Stdout: mustJSON(map[string]any{"outcome": outcome})}
			}
		}
		return Output{Code: 3, Stderr: "not_found"}
	case "send":
		return f.send(args)
	}
	return Output{Code: 1, Stderr: "unknown"}
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (f *fakeHerdr) send(args []string) Output {
	if f.SendError != nil {
		return *f.SendError
	}
	target, text := args[2], args[3]
	f.Sent = append(f.Sent, target+"\x00"+text)
	started := true
	if len(f.Started) > 0 {
		started, f.Started = f.Started[0], f.Started[1:]
	}
	turn, status := 1, "idle"
	for _, a := range f.Agents {
		if a.Address == target {
			turn, status = a.Turn, a.Status
		}
	}
	if started {
		status = "working"
	}
	return Output{Stdout: mustJSON(map[string]any{"started": started, "status": status, "turn": turn})}
}

func (f *fakeHerdr) setAgent(i int, mutate func(a *fakeAgent)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	mutate(&f.Agents[i])
}

// lastLines mimics hc read --lines N: only the last N lines of the history are returned.
func lastLines(text string, args []string) string {
	for i, a := range args {
		if a != "--lines" || i+1 >= len(args) {
			continue
		}
		n, err := strconv.Atoi(args[i+1])
		if err != nil {
			panic(err)
		}
		lines := strings.Split(text, "\n")
		if len(lines) > n {
			return strings.Join(lines[len(lines)-n:], "\n")
		}
	}
	return text
}
