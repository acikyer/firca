package herdr

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/acikyer/firca/host/internal/protocol"
)

// Client issues Herdr operations through a Runner.
type Client struct {
	Runner Runner
	// Sleep waits between send attempts; tests replace it.
	Sleep func(ctx context.Context, d time.Duration)
}

// Terminal is one hc terminal record.
type Terminal struct {
	Address string
	Agent   *string
	Cwd     string
	Name    *string
	State   string
	Status  *string
	Turn    *int
	Where   string
}

// Terminals is the hc terminal list in the order hc reported it.
type Terminals struct {
	byAddress map[string]Terminal
	order     []string
}

func parseHC(out Output) *Terminals {
	if out.Code != 0 {
		return nil
	}
	items := asList(parseObject(out.Stdout)["terminals"])
	if items == nil {
		return nil
	}
	list := &Terminals{byAddress: map[string]Terminal{}}
	for _, it := range items {
		m := asObject(it)
		addr, _ := strOf(m, "address")
		if m == nil || addr == "" {
			continue
		}
		cwd, _ := strOf(m, "cwd")
		state, _ := strOf(m, "state")
		where, _ := strOf(m, "where")
		if _, seen := list.byAddress[addr]; !seen {
			list.order = append(list.order, addr)
		}
		list.byAddress[addr] = Terminal{
			Address: addr, Agent: optStr(m, "agent"), Cwd: cwd, Name: optStr(m, "name"),
			State: state, Status: optStr(m, "status"), Turn: optInt(m, "turn"), Where: where,
		}
	}
	return list
}

// Listing is the outcome of asking Herdr for its agents.
type Listing struct {
	Reachable bool
	Agents    []protocol.Agent
	Focused   *string
}

// ListAgents merges herdr-app and hc views; neither answering means Herdr is unreachable.
func (c *Client) ListAgents(ctx context.Context) Listing {
	var appLs, appStatus, hcLs Output
	var wg sync.WaitGroup
	for _, job := range []struct {
		out *Output
		run func() Output
	}{
		{&appLs, func() Output { return c.Runner.HerdrApp(ctx, []string{"ls"}) }},
		{&appStatus, func() Output { return c.Runner.HerdrApp(ctx, []string{"status"}) }},
		{&hcLs, func() Output { return c.Runner.HC(ctx, []string{"ls", "--json"}) }},
	} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			*job.out = job.run()
		}()
	}
	wg.Wait()
	hc := parseHC(hcLs)
	var focused *string
	if appStatus.Code == 0 {
		focused = optStr(parseObject(appStatus.Stdout), "agent")
	}
	if appLs.Code == 0 {
		if spaces := asList(parseObject(appLs.Stdout)["spaces"]); spaces != nil {
			return Listing{Reachable: true, Agents: agentsFromSpaces(spaces, hc, focused), Focused: focused}
		}
	}
	if hc != nil {
		return Listing{Reachable: true, Agents: agentsFromHC(hc, focused), Focused: focused}
	}
	return Listing{}
}

func isFocused(address string, focused *string) bool { return focused != nil && address == *focused }

func agentsFromSpaces(spaces []any, hc *Terminals, focused *string) []protocol.Agent {
	agents := []protocol.Agent{}
	for _, sp := range spaces {
		space := asObject(sp)
		if space == nil {
			continue
		}
		for _, tb := range asList(space["tabs"]) {
			for _, tr := range asList(asObject(tb)["terminals"]) {
				if a, ok := agentFromTerminal(asObject(tr), space, hc, focused); ok {
					agents = append(agents, a)
				}
			}
		}
	}
	return agents
}

func agentFromTerminal(term, space object, hc *Terminals, focused *string) (protocol.Agent, bool) {
	address, _ := strOf(term, "terminal")
	status, hasStatus := strOf(term, "status")
	if term == nil || address == "" || !hasStatus || status == "" {
		return protocol.Agent{}, false
	}
	var known *Terminal
	if hc != nil {
		if t, ok := hc.byAddress[address]; ok {
			known = &t
		}
	}
	if known != nil && known.State != "live" {
		return protocol.Agent{}, false
	}
	spaceID, _ := strOf(space, "id")
	spaceName, _ := strOf(space, "name")
	folder, _ := strOf(space, "folder")
	machine := optStr(space, "machine")
	app, name := optStr(term, "app"), optStr(term, "name")
	if known != nil {
		if app == nil {
			app = known.Agent
		}
		if name == nil {
			name = known.Name
		}
		if known.Cwd != "" {
			folder = known.Cwd
		}
	}
	return protocol.Agent{
		Address: address, App: app, Status: status, Name: name, Space: spaceID, SpaceName: spaceName,
		Folder: folder, Machine: machine, Focused: isFocused(address, focused),
		Local: machine == nil && !strings.Contains(address, "/"),
	}, true
}

func agentsFromHC(hc *Terminals, focused *string) []protocol.Agent {
	agents := []protocol.Agent{}
	for _, addr := range hc.order {
		t := hc.byAddress[addr]
		if t.State != "live" || t.Status == nil || *t.Status == "" {
			continue
		}
		var machine *string
		if i := strings.Index(addr, "/"); i > 0 {
			m := addr[:i]
			machine = &m
		}
		agents = append(agents, protocol.Agent{
			Address: addr, App: t.Agent, Status: *t.Status, Name: t.Name, SpaceName: t.Where, Folder: t.Cwd,
			Machine: machine, Focused: isFocused(addr, focused), Local: machine == nil,
		})
	}
	return agents
}

// Terminals returns the hc terminal list, or nil when hc cannot answer.
func (c *Client) Terminals(ctx context.Context) *Terminals {
	return parseHC(c.Runner.HC(ctx, []string{"ls", "--json"}))
}

// Get returns the terminal with the given address.
func (t *Terminals) Get(address string) (Terminal, bool) {
	term, ok := t.byAddress[address]
	return term, ok
}
