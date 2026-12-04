package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"finallyshell/internal/config"
	"finallyshell/internal/localterm"
	"finallyshell/locales"
)

// UAC completes on the first window's event loop, but its result belongs to
// the window that requested it, whether converting a new tab or adding a row.
func TestAdminLocalLaunchInSecondWindow(t *testing.T) {
	for _, useTab := range []bool{false, true} {
		t.Run(map[bool]string{false: "new-row", true: "new-tab"}[useTab], func(t *testing.T) {
			a, p, _, _ := adminApp(t)
			first := a.mainWin
			original := a.current()
			second := a.openMainWindow(first)
			a.in(second, a.NewTab)
			p.tt = p.show(t, second.kind)
			p.tt.Frame()
			var tab *Session
			if useTab {
				tab = second.sessions[0]
				if err := p.tt.Click(locales.LocalTerminalPrivileges()); err != nil {
					t.Fatal(err)
				}
				if err := p.tt.Click(locales.LocalOpenAdministrator()); err != nil {
					t.Fatal(err)
				}
			} else {
				a.in(second, func() { a.openAdminLocal(nil) })
			}
			p.until(t, "second window authorization", func() bool { return a.localAdmin.pending == nil })
			s := second.sessions[second.active]
			if !s.isLocal() || !s.localElevated || tab != nil && s != tab {
				t.Fatal("administrator terminal opened in the wrong row")
			}
			if a.mainWin != first || a.current() != original || len(first.sessions) != 1 {
				t.Fatal("authorization changed the first window")
			}
			untilScreen(t, p, s, "ready")
		})
	}
}

func TestAdminLocalClosedWindowDisposesLateResult(t *testing.T) {
	for _, useTab := range []bool{false, true} {
		t.Run(map[bool]string{false: "new-row", true: "new-tab"}[useTab], func(t *testing.T) {
			a, p, _, closed := adminApp(t)
			first := a.mainWin
			second := a.openMainWindow(first)
			a.in(second, a.NewTab)
			release := make(chan struct{})
			cmd, _ := config.SplitCommandLine(testShell, false)
			a.localAdmin.start = func(context.Context, []string, string) (localterm.Process, error) {
				<-release
				return testAdminProcess(cmd, func() { closed.Add(1) }), nil
			}
			a.in(second, func() {
				var tab *Session
				if useTab {
					tab = a.current()
				}
				a.openAdminLocal(tab)
			})
			a.closeWindow(second.kind)
			close(release)
			p.until(t, "closed window process disposal", func() bool { return closed.Load() == 1 })
			if a.localAdmin.pending != nil || len(a.wins) != 1 || len(first.sessions) != 1 || !a.current().isNewTab() {
				t.Fatal("closed window retained its request or opened a stray terminal")
			}
		})
	}
}

// Moving an administrator session while UAC is pending keeps the operation
// attached to it, including when moving closes the original auxiliary window.
func TestAdminLocalMoveDuringAuthorization(t *testing.T) {
	for _, operation := range []string{"reconnect", "split"} {
		t.Run(operation, func(t *testing.T) {
			a, p, firstTester, _ := adminApp(t)
			first := a.mainWin
			s := openAdmin(t, a, p)
			a.moveToWindow(s, nil)
			second := a.winOf(s)
			p.tt = p.show(t, second.kind)
			p.tt.Frame()
			old := s.term()
			release := make(chan struct{})
			start := a.localAdmin.start
			a.localAdmin.start = func(ctx context.Context, cmd []string, dir string) (localterm.Process, error) {
				<-release
				return start(ctx, cmd, dir)
			}
			a.in(second, func() {
				if operation == "reconnect" {
					a.reconnect(s)
				} else {
					a.splitPane(s, splitRight)
				}
			})
			a.moveToWindow(s, first)
			p.tt = firstTester
			close(release)
			p.until(t, "moved session authorization", func() bool { return a.localAdmin.pending == nil })
			if slices.Contains(a.wins, second) || a.winOf(s) != first || !s.localElevated || s.status != statusConnected {
				t.Fatal("moving closed the request or lost administrator state")
			}
			if operation == "reconnect" && s.term() == old || operation == "split" && s.panes.count() != 2 {
				t.Fatal("authorization did not update the moved session")
			}
			untilScreen(t, p, s, "ready")
		})
	}
}

func TestAdminLocalMovedPaneFailureNotifiesItsWindow(t *testing.T) {
	a, p, _, _ := adminApp(t)
	s := openAdmin(t, a, p)
	original := s.term()
	a.moveToWindow(s, nil)
	second := a.winOf(s)
	p.tt = p.show(t, second.kind)
	command, _ := config.SplitCommandLine(`sh -c 'echo failed; exit 1'`, false)
	failure := errors.New("administrator shell startup refused")
	a.localAdmin.start = func(context.Context, []string, string) (localterm.Process, error) {
		return &fakeAdminProcess{command: command, err: failure}, nil
	}
	a.in(second, func() { a.splitPane(s, splitRight) })
	p.until(t, "split request", func() bool { return a.localAdmin.pending == nil })
	p.until(t, "moved pane failure", func() bool { return s.panes.count() == 1 })
	if s.status != statusConnected || s.term() != original {
		t.Fatal("failed moved pane disabled the original terminal")
	}
	if len(a.wins[0].notices) != 0 || !p.tt.HasText(adminError(failure)) {
		t.Fatal("pane failure notification went to the wrong window")
	}
}
