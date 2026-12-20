// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/bolero-lang/boleroup/internal/install"
)

// work is an installation step run in the background. It returns the
// notice to show when it succeeds.
type work func(ctx context.Context, progress install.Progress) (string, error)

// job is the work in progress. At most one runs at a time.
type job struct {
	step        string
	done, total int64
	cancel      context.CancelFunc
	events      chan tea.Msg
}

type (
	jobStepMsg struct {
		step        string
		done, total int64
	}
	jobDoneMsg struct {
		notice string
		err    error
	}
)

func (m *model) start(step string, w work) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	events := make(chan tea.Msg, 16)
	m.job = &job{step: step, cancel: cancel, events: events}
	m.notice = ""
	go func() {
		defer close(events)
		defer cancel()
		var last time.Time
		notice, err := w(ctx, func(step string, done, total int64) {
			if done > 0 && done < total && time.Since(last) < 50*time.Millisecond {
				return
			}
			last = time.Now()
			events <- jobStepMsg{step, done, total}
		})
		events <- jobDoneMsg{notice, err}
	}()
	return tea.Batch(waitJob(events), m.spinner.Tick)
}

func waitJob(events <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-events
		if !ok {
			return nil
		}
		return msg
	}
}
