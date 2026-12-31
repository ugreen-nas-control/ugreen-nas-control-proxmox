package control

import (
	"context"
	"time"
)

// Group runs one controller per fan header. Each keeps and hands back its own header.
type Group struct {
	members []Member
}

// Member is one controller and the role of its fan (cpu or case).
type Member struct {
	Role string
	C    *Controller
}

// NewGroup builds a group of the members, in the order of the headers.
func NewGroup(members ...Member) *Group { return &Group{members: members} }

// Run runs all controllers until ctx ends; every one hands its header back before Run returns.
func (g *Group) Run(ctx context.Context, get func() Settings, tick time.Duration) {
	done := make(chan struct{})
	for _, m := range g.members {
		go func() {
			defer func() { done <- struct{}{} }()
			m.C.Run(ctx, get, tick)
		}()
	}
	for range g.members {
		<-done
	}
}

// Status is the status of the first case fan (of the first fan without one), with what concerns all: a stall of any fan,
// the returns to automatic mode of all, the first error, and every fan in Fans.
func (g *Group) Status() Status {
	var all []Status
	first := -1
	for _, m := range g.members {
		st := m.C.Status()
		st.Role = m.Role
		if first < 0 && m.Role != "cpu" {
			first = len(all)
		}
		all = append(all, st)
	}
	if len(all) == 0 {
		return Status{}
	}
	out := all[max(first, 0)]
	out.AutoReturns = 0
	for _, st := range all {
		out.AutoReturns += st.AutoReturns
		out.Active = out.Active || st.Active
		if st.Stalled && !out.Stalled {
			out.Stalled, out.Reason = true, st.Reason
		}
		if out.Error == "" {
			out.Error = st.Error
		}
	}
	out.Fans = all
	return out
}
