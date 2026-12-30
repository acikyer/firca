package service

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/acikyer/firca/host/internal/herdr"
)

type fakeTerminal struct {
	Address string
	Status  string
	Turn    int
	Space   string
	Folder  string
}

// fakeRunner scripts herdr-app and hc for service tests.
type fakeRunner struct {
	mu        sync.Mutex
	Reachable bool
	Terminals []fakeTerminal
	ReadText  string
	// Reads and Interrupts count hc read and hc interrupt calls.
	Reads      int
	ReadLines  []string
	Interrupts int
	Sent       []string
	Started    []bool
	Outcome    string
	// NoApp leaves the app out of the herdr-app listing, so a delivered pin records none.
	NoApp bool
	// BlockSend makes hc send wait for the context to end, like a hung terminal.
	BlockSend bool
	// AppLists counts herdr-app ls calls.
	AppLists int
	// Puts and Execs record hc put and hc exec calls; the Fail flags make them error.
	Puts, Execs       [][]string
	FailPut, FailExec bool
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{Reachable: true, Terminals: []fakeTerminal{{Address: "t5", Status: "idle", Turn: 10, Space: "sp1", Folder: `C:\Proje`}}}
}

func (f *fakeRunner) setTerminal(i int, mutate func(t *fakeTerminal)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	mutate(&f.Terminals[i])
}

func (f *fakeRunner) sent() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.Sent...)
}

func jsonString(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func (f *fakeRunner) HerdrApp(_ context.Context, args []string) herdr.Output {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.Reachable {
		return herdr.Output{Code: 1, Stderr: "closed"}
	}
	switch {
	case len(args) == 0:
		return herdr.Output{}
	case args[0] == "status":
		return herdr.Output{Stdout: `{"agent":"t5"}`}
	case args[0] == "ls":
		f.AppLists++
		var terms []any
		for _, t := range f.Terminals {
			term := map[string]any{"terminal": t.Address, "status": t.Status}
			if !f.NoApp {
				term["app"] = "omp"
			}
			terms = append(terms, term)
		}
		sp := map[string]any{"id": "sp1", "name": "Proje", "folder": `C:\Proje`, "tabs": []any{map[string]any{"terminals": terms}}}
		return herdr.Output{Stdout: jsonString(map[string]any{"spaces": []any{sp}})}
	}
	return herdr.Output{Stdout: `{"ok":true}`}
}

func (f *fakeRunner) HC(ctx context.Context, args []string) herdr.Output {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.Reachable {
		return herdr.Output{Code: 1, Stderr: "unavailable"}
	}
	switch args[0] {
	case "ls":
		var terms []any
		for _, t := range f.Terminals {
			terms = append(terms, map[string]any{"address": t.Address, "state": "live", "status": t.Status, "turn": t.Turn, "cwd": t.Folder})
		}
		return herdr.Output{Stdout: jsonString(map[string]any{"terminals": terms})}
	case "read":
		f.Reads++
		f.ReadLines = append(f.ReadLines, args[len(args)-1])
		return herdr.Output{Stdout: readLines(f.ReadText, args)}
	case "interrupt":
		f.Interrupts++
		outcome := f.Outcome
		if outcome == "" {
			outcome = "stopped"
		}
		return herdr.Output{Stdout: jsonString(map[string]any{"outcome": outcome})}
	case "put":
		if f.FailPut {
			return herdr.Output{Code: 1, Stderr: "unreachable"}
		}
		f.Puts = append(f.Puts, args)
		return herdr.Output{Stdout: jsonString(map[string]any{"path": "/uzak/" + filepath.Base(args[3])})}
	case "exec":
		if f.FailExec {
			return herdr.Output{Code: 1, Stderr: "unreachable"}
		}
		f.Execs = append(f.Execs, args)
		return herdr.Output{}
	case "send":
		if f.BlockSend {
			f.mu.Unlock()
			<-ctx.Done()
			f.mu.Lock()
			return herdr.Output{Code: 1, Stderr: ctx.Err().Error()}
		}
		f.Sent = append(f.Sent, args[2]+"\x00"+args[3])
		started := true
		if len(f.Started) > 0 {
			started, f.Started = f.Started[0], f.Started[1:]
		}
		status := "idle"
		if started {
			status = "working"
		}
		return herdr.Output{Stdout: jsonString(map[string]any{"started": started, "status": status, "turn": f.Terminals[0].Turn})}
	}
	return herdr.Output{Code: 1}
}

func splitSent(entry string) (target, text string) {
	target, text, _ = strings.Cut(entry, "\x00")
	return target, text
}

// readLines mimics hc read --lines N: only the last N lines are returned.
func readLines(text string, args []string) string {
	n, err := strconv.Atoi(args[len(args)-1])
	if err != nil {
		panic(err)
	}
	lines := strings.Split(text, "\n")
	if len(lines) > n {
		return strings.Join(lines[len(lines)-n:], "\n")
	}
	return text
}
