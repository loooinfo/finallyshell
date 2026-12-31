package app

import (
	"context"
	"errors"
	"os"
	"slices"

	"finallyshell/internal/icons"
	"finallyshell/internal/localterm"
	"finallyshell/internal/widgets"
	"finallyshell/locales"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type localAdminState struct {
	initialized, supported, elevated bool
	err                              error
	start                            localterm.Starter
	pending                          *adminLaunch
}

type adminLaunch struct {
	s      *Session
	win    *mainWin
	cancel context.CancelFunc
}

func (a *App) initLocalAdmin() {
	if a.localAdmin.initialized {
		return
	}
	a.localAdmin.initialized = true
	a.localAdmin.supported = localterm.Available()
	a.localAdmin.elevated, a.localAdmin.err = localterm.Elevated()
	a.localAdmin.start = localterm.Start
}

func (a *App) ordinaryLocalDisabled() bool {
	a.initLocalAdmin()
	return a.localAdmin.supported && (a.localAdmin.elevated || a.localAdmin.err != nil)
}

// ordinaryLocalUnavailable explains the exact reason the standard entry is
// blocked. The UI and direct-launch guard share it.
func (a *App) ordinaryLocalUnavailable() string {
	if !a.ordinaryLocalDisabled() {
		return ""
	}
	if a.localAdmin.err != nil {
		return locales.LocalPrivilegeCheckFailed()
	}
	return locales.LocalRegularUnavailable()
}

// localLaunchButton keeps the existing one-click ordinary launch. Only Windows
// gets the adjacent arrow on the start page.
func (a *App) localLaunchButton(tab *Session) {
	a.initLocalAdmin()
	reason := a.live(a.ordinaryLocalUnavailable)
	ui.Row().Style(style.Gap(0), style.Align(style.Stretch), style.NoShrink(true)).Children(func() {
		b := localButton().Disabled(a.live(a.ordinaryLocalDisabled)).Description(reason).OnClick(a.on(func() { a.openLocal(tab) }))
		b.Tooltip(reason)
		if a.localAdmin.supported {
			a.localPrivilegeMenu(tab, reason)
		}
	})
}
func (a *App) localPrivilegeMenu(tab *Session, reason func() string) {
	m := ui.MenuBase(ui.NewSignal(false))
	m.Trigger.Label(locales.LocalTerminalPrivileges).Tooltip(locales.LocalTerminalPrivileges).Style(style.Width(20), style.Height(24), style.Padding(0), style.Radius(5), style.NoShrink(true))
	m.Trigger.Children(func() {
		ui.Icon(icons.Get("chevron-down")).Style(style.FontSize(15), style.TextColor(style.Palette.TextMuted))
	})
	m.Popup(func(panel ui.Element) {
		panel.Style(style.MinWidth(space(45)), style.Padding(space(1)), style.Radius(7), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}))
		item := func(label func() string, icon string, explanation func() string, launch func()) {
			ui.Column().Tooltip(explanation).KeepFocus().Children(func() {
				row := m.Item().Label(label).Description(explanation).Disabled(a.live(func() bool { return explanation() != "" })).Style(style.Align(style.Center), style.Gap(space(2)), style.Padding(space(1.5), space(2)), style.Radius(5), style.NoShrink(true))
				row.OnClick(a.on(launch)).Children(func() {
					ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
						ui.Icon(icons.Get(icon)).Style(style.FontSize(space(4)))
						ui.Text(label).Style(style.SingleLine(true))
					})
				})
			})
		}
		item(locales.LocalRegular, "terminal", reason, func() { a.openLocal(tab) })
		why := a.live(func() string {
			if a.localAdmin.err != nil {
				return locales.LocalPrivilegeCheckFailed()
			}
			if a.localAdmin.pending != nil {
				return locales.LocalAdminWaiting()
			}
			return ""
		})
		item(locales.LocalOpenAdministrator, "shield", why, func() { a.openAdminLocal(tab) })
	}, ui.Placement{Align: style.End})
}

func (a *App) cancelAdminLaunch(s *Session, all bool) {
	if l := a.localAdmin.pending; l != nil && (all || l.s == s) {
		a.localAdmin.pending = nil
		l.cancel()
	}
}

// launchAdmin snapshots settings on the UI thread, waits for UAC off it, and
// hands results back in the session's current window, or the window that
// requested a new row, only while this exact request and its window are live.
func (a *App) launchAdmin(s *Session, count int, done func([]localterm.Process, error)) {
	a.initLocalAdmin()
	if !a.localAdmin.supported {
		a.notify(locales.LocalAdminUnavailable())
		return
	}
	if a.localAdmin.err != nil {
		a.notify(adminError(a.localAdmin.err))
		return
	}
	if a.localAdmin.pending != nil {
		a.notify(locales.LocalAdminWaiting())
		return
	}
	cmd, err := a.settings.LocalShellCommand()
	if err != nil {
		a.notify(adminError(err))
		return
	}
	dir, err := os.UserHomeDir()
	if err != nil {
		a.notify(adminError(err))
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	l := &adminLaunch{s: s, win: a.mainWin, cancel: cancel}
	a.localAdmin.pending = l
	start := a.localAdmin.start
	go func() {
		var processes []localterm.Process
		var stops []func() bool
		var err error
		for range count {
			var proc localterm.Process
			proc, err = start(ctx, cmd, dir)
			if err != nil {
				break
			}
			if proc == nil {
				err = errors.New("no administrator terminal process")
				break
			}
			processes = append(processes, proc)
			stops = append(stops, context.AfterFunc(ctx, func() { proc.Close() }))
		}
		a.post(func() {
			w := l.win
			if s != nil {
				w = a.winOf(s)
			}
			valid := a.localAdmin.pending == l && ctx.Err() == nil && slices.Contains(a.wins, w)
			for _, stop := range stops {
				if !stop() {
					valid = false
				}
			}
			if !valid || err != nil {
				for _, proc := range processes {
					proc.Close()
				}
			}
			if !valid {
				if a.localAdmin.pending == l {
					a.localAdmin.pending = nil
				}
				cancel()
				return
			}
			a.localAdmin.pending = nil
			defer cancel()
			a.in(w, func() { done(processes, err) })
		})
	}()
}

func adminError(err error) string {
	if errors.Is(err, localterm.ErrCanceled) || errors.Is(err, context.Canceled) {
		return locales.LocalAdminCanceled()
	}
	return locales.LocalAdminFailed(err.Error())
}

func (a *App) openAdminLocal(tab *Session) {
	a.launchAdmin(tab, 1, func(procs []localterm.Process, err error) {
		if err != nil {
			a.notify(adminError(err))
			return
		}
		if tab != nil && (!a.isOpen(tab) || !tab.isNewTab()) {
			procs[0].Close()
			return
		}
		s := tab
		if s == nil {
			s = newSession(nil)
		}
		p := newPane()
		term, err := a.adminTerminal(s, p, procs[0])
		if err != nil {
			procs[0].Close()
			a.notify(adminError(err))
			return
		}
		if tab == nil {
			a.sessions = append(a.sessions, s)
			if !a.settings.NoAutoSelectTab || a.current() == nil {
				a.active = len(a.sessions) - 1
			}
		}
		s.local, s.localElevated = true, true
		s.panes.reset(p)
		p.term = term
		s.panes.opened(p)
		s.panes.refocus = true
		s.status, s.err = statusConnected, nil
	})
}

func (a *App) adminTerminal(s *Session, p *pane, proc localterm.Process) (*terminal.Terminal, error) {
	opts := a.terminalOptions(nil)
	opts.OnKey = func(mods ui.Modifiers, key ui.Key) bool { return a.terminalKey(s, mods, key) }
	a.paneOptions(p, &opts)
	proc.Activate()
	opts.Command = proc.CommandLine()
	var term *terminal.Terminal
	opts.OnTitle = func(title string) {
		a.post(func() {
			if p.term == term {
				p.title = title
			}
		})
	}
	opts.OnExit = func(int) {
		proc.Close()
		a.post(func() {
			a.inWindowOf(s, func() {
				if p.term != term {
					return
				}
				if err := proc.Err(); err != nil {
					if s.split() {
						a.paneExited(s, p)
						a.notify(adminError(err))
					} else {
						s.status, s.err = statusFailed, &localStartError{program: locales.LocalAdministrator(), err: err}
					}
					return
				}
				a.paneExited(s, p)
			})
		})
	}
	returnTerm, err := terminal.New(opts)
	term = returnTerm
	if err != nil {
		proc.Close()
	} else {
		// Give a terminal no view shows the window's current colors.
		term.UseTheme(a.termColors())
	}
	return term, err
}

// Reconnection prepares every pane before replacing any existing terminal.
// Canceling a later UAC request leaves the previous layout and displays intact.
func (a *App) reconnectAdminLocal(s *Session) {
	panes := slices.Clone(s.panes.panes())
	if len(panes) == 0 {
		panes = []*pane{newPane()}
	}
	a.launchAdmin(s, len(panes), func(procs []localterm.Process, err error) {
		if err != nil {
			a.notify(adminError(err))
			return
		}
		if !a.isOpen(s) || !s.localElevated {
			for _, proc := range procs {
				proc.Close()
			}
			return
		}
		current := s.panes.panes()
		if len(current) != 0 && !slices.Equal(current, panes) {
			for _, proc := range procs {
				proc.Close()
			}
			return
		}
		terms := make([]*terminal.Terminal, len(panes))
		for i, p := range panes {
			terms[i], err = a.adminTerminal(s, p, procs[i])
			if err != nil {
				for _, t := range terms {
					if t != nil {
						t.Close()
					}
				}
				for _, proc := range procs {
					proc.Close()
				}
				a.notify(adminError(err))
				return
			}
		}
		s.disconnect()
		if s.panes.root == nil {
			s.panes.reset(panes[0])
		}
		for i, p := range panes {
			p.term, p.title = terms[i], ""
			s.panes.opened(p)
		}
		s.status, s.err = statusConnected, nil
		s.panes.refocus = true
	})
}

func (a *App) splitAdminLocal(s *Session, at, p *pane, dir splitDir) {
	previous := at.term
	a.launchAdmin(s, 1, func(procs []localterm.Process, err error) {
		if err != nil {
			a.notify(adminError(err))
			return
		}
		if !a.isOpen(s) || !canSplit(s) || !s.panes.has(at) || at.term != previous {
			procs[0].Close()
			return
		}
		term, err := a.adminTerminal(s, p, procs[0])
		a.paneOpened(s, at, p, dir, nil, shellSpec{}, term, nil, err)
	})
}

func adminBadge(active func() bool) {
	fg := func() style.Color {
		if active() {
			return style.Palette.AccentText
		}
		return style.Palette.Warning
	}
	bg := func() style.Color {
		if active() {
			return style.Palette.AccentText.Alpha(0.22)
		}
		return style.Palette.Warning.Alpha(0.12)
	}
	ui.Row().Style(style.Gap(3), style.Align(style.Center), style.Padding(1, 5), style.Radius(5), style.Background(bg), style.NoShrink(true)).Label(locales.LocalAdministrator()).Children(func() {
		ui.Icon(icons.Get("shield")).Style(style.FontSize(12), style.TextColor(fg))
		ui.Text(locales.LocalAdministrator()).Style(style.FontSize(10.5), style.TextColor(fg), style.SingleLine(true))
	})
}
func (a *App) localAdminHeader(s *Session) {
	if !s.localElevated {
		return
	}
	ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Padding(6, 10), style.Background(style.Palette.Surface)).Children(func() {
		ui.Icon(icons.Get("square-terminal")).Style(style.FontSize(14), style.TextColor(style.Palette.TextMuted))
		ui.Text(a.live(s.label)).Style(style.SingleLine(true), style.MinWidth(0), style.Shrink(1), style.TextColor(style.Palette.Text))
		adminBadge(func() bool { return false })
		ui.Spacer()
		widgets.Muted(a.live(s.statusText)).Style(style.FontSize(11))
	})
}
