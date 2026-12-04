package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"finallyshell/internal/config"
	"finallyshell/locales"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

func revealGridHeader(t *testing.T, tt *ui.Tester, number int) {
	t.Helper()
	r := groupRect(t, tt, locales.GridCell(number))
	tt.Move(r.X+r.W-8, r.Y+6)
	tt.Frame()
}

func openGridSubmenu(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no submenu %q; texts %q", label, tt.Texts())
	}
	tt.Move(center(r))
	tt.Advance(400 * time.Millisecond)
}

func TestSessionGridSavedHostFolders(t *testing.T) {
	a, p, tt := dragApp(t, true, "web-1", "db-1")
	p.SetLocale("zh-Hans")
	prod := a.hosts.AddFolder("生产环境", "")
	inside := a.hosts.AddFolder("数据库", prod.ID)
	a.hosts.AddFolder("空文件夹", "")
	broken := a.hosts.AddFolder("归档", "missing-folder")
	cycle := a.hosts.AddFolder("Cycle", "")
	cycle.Parent = cycle.ID
	h := &config.Host{ID: config.NewHostID(), Name: "postgres", Addr: "127.0.0.1", Port: 1, User: "u", Folder: inside.ID, Auth: config.AuthPassword, NoMonitor: true}
	a.hosts.Add(h)
	a.passwords[h.ID] = "secret"
	a.hosts.Add(&config.Host{ID: config.NewHostID(), Name: "removed", Folder: prod.ID, DeletedAt: time.Now()})
	a.hosts.Add(&config.Host{ID: config.NewHostID(), Name: "orphan-host", Addr: "127.0.0.1", Folder: "gone"})
	a.setGridLayout(1, 2)
	tt.Frame()
	revealGridHeader(t, tt, 1)
	if err := tt.Click(locales.GridReplace() + " " + paneNumber(1)); err != nil {
		t.Fatal(err)
	}
	openGridSubmenu(t, tt, locales.GridNewConnection())
	if !tt.HasText(prod.Name) || !tt.HasText("空文件夹") || !tt.HasText(broken.Name) || !tt.HasText(cycle.Name) || !tt.HasText("orphan-host · @127.0.0.1") {
		t.Fatalf("missing root folders or unfiled host: %q", tt.Texts())
	}
	if tt.HasText(inside.Name) || tt.HasText(h.Title()+" · "+h.Target()) {
		t.Fatal("nested connections were flattened into the root menu")
	}
	openGridSubmenu(t, tt, "空文件夹")
	if !tt.HasText(locales.GridNoSavedHosts()) {
		t.Fatal("empty folder has no explanation")
	}
	openGridSubmenu(t, tt, prod.Name)
	if !tt.HasText(inside.Name) || tt.HasText("removed · @") {
		t.Fatal("nested folder missing or deleted host shown")
	}
	openGridSubmenu(t, tt, inside.Name)
	if !a.grid.headerMenu[0] {
		t.Fatal("floating title disappeared while navigating its menu")
	}
	saveShot(t, tt, "session-grid-folder-menu-zh-Hans.png")
	if err := tt.Click(h.Title() + " · " + h.Target()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.grid.cells[0] == nil || a.grid.cells[0].Host != h || a.current() != a.grid.cells[0] {
		t.Fatal("nested host did not open in the chosen cell")
	}
}

func TestSessionGridFloatingTitlesKeepTerminalSizeAndFocus(t *testing.T) {
	a, p, tt := localApp(t, testShell)
	a.openLocal(nil)
	first := a.current()
	first.setName("first")
	untilScreen(t, p, first, "ready")
	a.openLocal(nil)
	second := a.current()
	second.setName("second")
	untilScreen(t, p, second, "ready")
	a.setGridLayout(1, 2)
	tt.Move(700, 500)
	tt.Frame()
	cols, rows := first.term().Size()
	if a.grid.titles {
		t.Fatal("titles should start collapsed")
	}
	if _, visible := tt.AccessByRole(ui.RoleButton, locales.GridZoom()); visible {
		t.Fatal("a hidden title still reserves controls")
	}
	revealGridHeader(t, tt, 2)
	if _, visible := tt.AccessByRole(ui.RoleButton, locales.GridZoom()); !visible {
		t.Fatal("hover did not reveal the floating title")
	}
	if c, r := first.term().Size(); c != cols || r != rows {
		t.Fatal("hovering a title resized the terminal")
	}
	r := groupRect(t, tt, locales.GridCell(2))
	tt.ClickAt(r.X+60, r.Y+14)
	tt.Type("via-title")
	tt.Key(0, ui.KeyEnter)
	untilScreen(t, p, first, "via-title")
	if strings.Contains(second.term().Text(), "via-title") || a.current() != first {
		t.Fatal("title selection and terminal keyboard focus disagree")
	}
	tt.Move(700, 500)
	tt.Frame()
	if _, visible := tt.AccessByRole(ui.RoleButton, locales.GridZoom()); visible {
		t.Fatal("title stayed after the pointer left")
	}
	if err := tt.Click(locales.GridTitle() + " …"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.GridPinTitles()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	_, pinnedRows := first.term().Size()
	if !a.grid.titles || pinnedRows >= rows {
		t.Fatal("pinning did not switch to an explicit title row")
	}
	if err := tt.Click(locales.GridTitle() + " …"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.GridPinTitles()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if c, r := first.term().Size(); a.grid.titles || c != cols || r != rows || !strings.Contains(first.term().Text(), "via-title") {
		t.Fatal("unpinning lost the terminal size or output")
	}
}

func TestSessionGridLayoutAndOwnership(t *testing.T) {
	a, _, tt := dragApp(t, true, "web-1", "db-1", "cache-1", "logs-1", "extra")
	original := slices.Clone(a.sessions)
	a.setGridLayout(2, 2)
	if !slices.Equal(a.grid.cells, original[:4]) {
		t.Fatalf("initial cells %v", a.grid.cells)
	}
	a.setGridLayout(2, 3)
	if !slices.Equal(a.grid.cells[:4], original[:4]) || a.grid.cells[4] != nil || a.grid.cells[5] != nil {
		t.Fatal("expanding replaces sessions or fills new cells")
	}
	a.putGridSession(5, original[1])
	if a.grid.cells[1] != nil || a.grid.cells[5] != original[1] {
		t.Fatal("moving a member did not swap with the empty cell")
	}
	a.putGridSession(0, original[2])
	if a.grid.cells[0] != original[2] || a.grid.cells[2] != original[0] {
		t.Fatal("existing members did not swap")
	}
	a.putGridSession(0, original[4])
	if a.grid.index(original[2]) != -1 || a.grid.cells[0] != original[4] || !a.isOpen(original[2]) {
		t.Fatal("replacement did not preserve the old session")
	}
	a.setGridLayout(1, 2)
	if !slices.Equal(a.sessions, original) || original[1].status != statusConnected || original[0].status != statusConnected {
		t.Fatal("shrinking owns or closes a session")
	}
	a.removeGridCell(0)
	if !a.isOpen(original[4]) || original[4].status != statusConnected || a.grid.cells[0] != nil {
		t.Fatal("removing a view closes its session")
	}
	for _, shape := range [][2]int{{1, 2}, {2, 1}, {2, 2}, {2, 3}, {3, 2}, {2, 4}, {4, 2}} {
		a.setGridLayout(shape[0], shape[1])
		tt.Frame()
		for i := range a.grid.cells {
			r := groupRect(t, tt, locales.GridCell(i+1))
			if r.W < 1 || r.H < 1 {
				t.Fatalf("%v cell %d has no area: %v", shape, i, r)
			}
		}
	}
}

func TestSessionGridListPeekDragAndReturn(t *testing.T) {
	a, _, tt := dragApp(t, true, "web-1", "db-1", "cache-1")
	web, db, cache := a.sessions[0], a.sessions[1], a.sessions[2]
	a.setGridLayout(1, 2)
	tt.Frame()
	tt.ClickAt(rowCenter(t, tt, "cache-1"))
	tt.Frame()
	if !a.grid.peek || a.current() != cache || !slices.Equal(a.grid.cells, []*Session{web, db}) {
		t.Fatal("an outside session should be viewed alone, retaining the grid")
	}
	clickButton(t, tt, locales.GridReturn())
	tt.Frame()
	if a.grid.peek || a.current() != web {
		t.Fatal("return did not restore the selected cell")
	}
	tt.ClickAt(rowCenter(t, tt, "db-1"))
	tt.Frame()
	if a.grid.focus != 1 || a.current() != db || a.connSession() != db {
		t.Fatal("list selection and panel target disagree")
	}
	x, y := center(groupRect(t, tt, locales.GridCell(1)))
	dragRowTo(t, tt, "db-1", x, y)
	if !slices.Equal(a.grid.cells, []*Session{db, web}) || a.current() != db {
		t.Fatal("dragging an existing member did not swap")
	}
	x, y = center(groupRect(t, tt, locales.GridCell(2)))
	dragRowTo(t, tt, "cache-1", x, y)
	if !slices.Equal(a.grid.cells, []*Session{db, cache}) || !a.isOpen(web) {
		t.Fatal("drag replacement did not preserve the old session")
	}
	a.NewTab()
	tt.Frame()
	if !a.grid.peek || !tt.HasText(locales.GridReturn()) {
		t.Fatal("new tab should retain a return path")
	}
	clickButton(t, tt, locales.GridReturn())
	tt.Frame()
	if a.current() != cache || a.grid.peek {
		t.Fatal("return from the new tab lost the grid selection")
	}
	// A header can drag its session, just like its list row.
	r := groupRect(t, tt, locales.GridCell(1))
	tt.Move(r.X+r.W-8, r.Y+6)
	tt.Frame()
	x0, y0 := r.X+50, r.Y+16
	x, y = center(groupRect(t, tt, locales.GridCell(2)))
	tt.Press(x0, y0)
	tt.Move(x0+10, y0)
	tt.Frame()
	tt.Move(x, y)
	tt.Frame()
	tt.Release(x, y)
	for range 3 {
		tt.Frame()
	}
	if !slices.Equal(a.grid.cells, []*Session{cache, db}) {
		t.Fatal("header drag did not swap its session")
	}
	// Closing an invisible grid member during a peek must not change
	// the unrelated session the user is currently viewing.
	a.active = slices.Index(a.sessions, web)
	tt.Frame()
	a.closeSession(db)
	tt.Frame()
	if a.current() != web || !a.grid.peek {
		t.Fatal("closing a hidden member stole the single-view selection")
	}
}

func TestSessionGridActualTerminalFocusAndCommands(t *testing.T) {
	a, p, tt, closed := adminApp(t)
	a.openLocal(nil)
	regular := a.current()
	regular.setName("regular")
	untilScreen(t, p, regular, "ready")
	admin := openAdmin(t, a, p)
	admin.setName("admin")
	a.setGridLayout(1, 2)
	tt.Frame()
	// The inactive session asks for focus; it must not take the keyboard.
	regular.panes.refocus = true
	tt.ClickAt(center(groupRect(t, tt, locales.GridCell(1))))
	tt.Type("only-admin")
	tt.Key(0, ui.KeyEnter)
	untilScreen(t, p, admin, "only-admin")
	if strings.Contains(regular.term().Text(), "only-admin") || a.current() != admin {
		t.Fatal("inactive cell took keyboard input")
	}
	tt.ClickAt(center(groupRect(t, tt, locales.GridCell(2))))
	tt.Type("only-regular")
	tt.Key(0, ui.KeyEnter)
	untilScreen(t, p, regular, "only-regular")
	if strings.Contains(admin.term().Text(), "only-regular") || a.current() != regular || a.connSession() != regular {
		t.Fatal("click focus and keyboard/panel target disagree")
	}
	typeInBar(t, tt, "bar-regular")
	untilScreen(t, p, regular, "bar-regular")
	if strings.Contains(admin.term().Text(), "bar-regular") {
		t.Fatal("shared command bar sent to the wrong session")
	}
	// Within-session panes remain independent; the focus key crosses the
	// session boundary only after reaching the edge of the pane tree.
	a.focusGridCell(0, true)
	first := admin.pane()
	a.splitPane(admin, splitRight)
	untilPanes(t, p, admin, 2)
	second := admin.pane()
	press(tt, a, scFocusPaneLeft)
	if admin.pane() != first || a.current() != admin {
		t.Fatal("within-session focus was lost")
	}
	press(tt, a, scFocusPaneRight)
	if admin.pane() != second || a.current() != admin {
		t.Fatal("within-session focus should precede grid movement")
	}
	press(tt, a, scFocusPaneRight)
	if a.current() != regular || a.grid.focus != 1 {
		t.Fatal("focus did not cross to the neighboring session")
	}
	a.setGridLayout(2, 4)
	a.setGridLayout(2, 1)
	if admin.pane() != second || !admin.localElevated || closed.Load() != 0 {
		t.Fatal("changing layouts rebuilt panes or closed an administrator process")
	}
	a.removeGridCell(0)
	if admin.term() == nil || closed.Load() != 0 || !a.isOpen(admin) {
		t.Fatal("removing administrator view closed the connection")
	}
	if !strings.Contains(regular.term().Text(), "only-regular") || !strings.Contains(first.term.Text(), "only-admin") {
		t.Fatal("layout changes discarded terminal output")
	}
}

func TestSessionGridWindowMoveAndClose(t *testing.T) {
	a, p, tt := dragApp(t, true, "web-1", "db-1", "cache-1")
	first := a.mainWin
	web, db := a.sessions[0], a.sessions[1]
	a.setGridLayout(1, 2)
	second := a.openMainWindow(first)
	a.in(second, func() {
		demoSession(a, "other-1", "10.0.1.1")
		a.active = 0
		a.setGridLayout(1, 2)
		a.putGridSession(1, db)
	})
	if first.grid.cells[1] != nil || second.grid.cells[1] != db || a.winOf(db) != second || db.status != statusConnected {
		t.Fatal("cross-window move broke ownership or left a stale grid reference")
	}
	a.in(second, func() {
		a.closeSession(db)
		if a.grid.cells[1] != nil || a.isOpen(db) {
			t.Fatal("closing a session left a stale view")
		}
	})
	p.tt = tt
	tt.Frame()
	if first.grid.cells[0] != web || a.current() != web {
		t.Fatal("another window changed the first window's grid")
	}
}

func TestSessionGridIndependentSSHAndFiles(t *testing.T) {
	home := followHome(t)
	a, p, first, tt, srv := paneHost(t, home, false)
	first.setName("ssh-a")
	a.openSession(first.Host)
	second := a.current()
	second.setName("ssh-b")
	p.until(t, "the second connection's files", func() bool {
		if second.hostKeyQ != nil {
			second.hostKeyQ.Answer <- true
			second.hostKeyQ = nil
		}
		return second.status == statusConnected && second.files.cwd == home && !second.files.loading
	})
	if srv.Logins() != 2 || first.term() == second.term() {
		t.Fatal("grid members must be independent SSH sessions")
	}
	first.pane().shell.dir, second.pane().shell.dir = home+"/a", home+"/b"
	a.setGridLayout(1, 2)
	tt.Frame()
	typeInBar(t, tt, "second-ssh")
	untilInput(t, p, srv, "", "second-ssh\r")
	tt.ClickAt(center(groupRect(t, tt, locales.GridCell(2))))
	p.until(t, "the first session's file panel", func() bool { return first.files.cwd == home+"/a" && !first.files.loading })
	if a.current() != first || a.connSession() != first {
		t.Fatal("SSH file panel target did not follow the selected cell")
	}
	typeInBar(t, tt, "first-ssh")
	untilInput(t, p, srv, "first-ssh\r", "second-ssh\r")
	if second.files.cwd != home+"/b" {
		t.Fatal("another session's file navigation state was overwritten")
	}
}

func TestSessionGridLateCredentialStoreReturn(t *testing.T) {
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprintf("replace=%v", replace), func(t *testing.T) {
			a, p, _ := dragApp(t, true, "web-1", "db-1")
			web, db := a.sessions[0], a.sessions[1]
			a.setGridLayout(1, 2)
			h := &config.Host{ID: config.NewHostID(), Name: "late-secret", Addr: "127.0.0.1", Port: 1, User: "u", Auth: config.AuthPassword, NoMonitor: true}
			a.hosts.Add(h)
			p.put(hostSecretKey(h.ID, secretPassword), "secret")
			gate := make(chan struct{})
			p.gate = gate
			released := false
			t.Cleanup(func() {
				if !released {
					close(gate)
				}
			})
			a.openGridHost(1, h)
			tab := a.grid.cells[1]
			p.until(t, "the credential store call", func() bool { return p.atGate() > 0 })
			if replace {
				a.putGridSession(1, db)
			}
			a.focusGridCell(0, true)
			close(gate)
			released = true
			p.until(t, "the credential return", func() bool { return !a.unread(loginNeed(h, h)) })
			if replace {
				if a.isOpen(tab) || tab.Host != nil || a.grid.cells[1] != db {
					t.Fatal("late credentials created a connection after replacement")
				}
			} else if tab.Host != h || a.grid.cells[1] != tab {
				t.Fatal("late credentials did not fill their original destination")
			}
			if a.current() != web || a.grid.focus != 0 || a.grid.peek {
				t.Fatal("late connection stole the user's later selection")
			}
		})
	}
}

func TestSessionGridPendingCredentialsDoNotCreateStrays(t *testing.T) {
	a, p, _ := dragApp(t, true, "web-1", "db-1")
	a.setGridLayout(1, 2)
	h := &config.Host{ID: config.NewHostID(), Name: "password-needed", Addr: "127.0.0.1", User: "test", Auth: config.AuthPassword}
	a.hosts.Add(h)
	a.openGridHost(1, h)
	tab := a.grid.cells[1]
	p.until(t, "the grid's credential prompt", func() bool { return a.pwOpen })
	if !a.pwOpen || !tab.isNewTab() || a.pwThen == nil {
		t.Fatal("expected a pending credential prompt")
	}
	then := a.pwThen
	a.removeGridCell(1)
	then()
	if !tab.isNewTab() || tab.term() != nil {
		t.Fatal("late credentials connected a removed placeholder")
	}
	if a.pwCancel != nil {
		a.pwCancel()
	}
	if a.isOpen(tab) {
		t.Fatal("cancel left a placeholder session")
	}
}

func TestSessionGridScreenshotsAndControls(t *testing.T) {
	a, p := testApp(t)
	p.SetLocale("zh-Hans")
	names := []string{"web-1", "db-1", "cache-1", "日志监控", "本地终端", "管理员终端", "backup", "staging"}
	for i, name := range names {
		s := demoSession(a, name, fmt.Sprintf("10.0.0.%d", i+11))
		if i == 4 || i == 5 {
			s.Host, s.local, s.localElevated = nil, true, i == 5
			s.setName(name)
		}
		done := make(chan struct{})
		opts := a.terminalOptions(s.Host)
		opts.Conn = idleConn{done}
		term, err := terminal.New(opts)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { term.Close(); close(done) })
		s.setTerm(term)
		term.Feed([]byte(fmt.Sprintf("\x1b[1;32m%s\x1b[0m  独立会话\r\n$ uptime\r\n 10:32:41 up 18 days, load: 0.12, 0.09, 0.06\r\n$ ", name)))
	}
	a.active = 0
	tt := ui.NewTester(a.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.SetScale(1.5)
	tt.SetDark(true)
	p.tt = tt
	tt.Frame()
	// The ordinary session's command-bar entry opens a real grid.
	if err := tt.Click(locales.GridTitle()); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.GridFour()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.grid.enabled() || len(a.grid.cells) != 4 {
		t.Fatal("grid entry failed")
	}
	for _, n := range []int{4, 6, 8} {
		a.setGridLayout(2, n/2)
		for i := range n {
			a.putGridSession(i, a.sessions[i])
		}
		a.focusGridCell(0, true)
		tt.Frame()
		saveShot(t, tt, fmt.Sprintf("session-grid-%d-zh-Hans.png", n))
	}
	revealGridHeader(t, tt, 6)
	saveShot(t, tt, "session-grid-8-hover-zh-Hans.png")
	a.grid.titles = true
	tt.Frame()
	saveShot(t, tt, "session-grid-8-titles-zh-Hans.png")
	a.grid.titles = false
	tt.Move(500, 850)
	tt.Frame()
	clickButton(t, tt, locales.GridFocusMode())
	tt.Frame()
	if !a.grid.concentrated || tt.HasText(locales.SessionsTitle(8)) {
		t.Fatal("focus mode did not hide the surrounding panels")
	}
	saveShot(t, tt, "session-grid-8-focus-zh-Hans.png")
	// Test the real divider gesture and double-click reset.
	r1, r2 := groupRect(t, tt, locales.GridCell(1)), groupRect(t, tt, locales.GridCell(2))
	x, y := (r1.X+r1.W+r2.X)/2, r1.Y+r1.H/2
	tt.Press(x, y)
	tt.Move(x+40, y)
	tt.Frame()
	tt.Release(x+40, y)
	tt.Frame()
	if a.grid.colSize[0] == 25 {
		t.Fatal("divider did not move")
	}
	r1, r2 = groupRect(t, tt, locales.GridCell(1)), groupRect(t, tt, locales.GridCell(2))
	x = (r1.X + r1.W + r2.X) / 2
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	tt.Frame()
	if a.grid.colSize[0] != 25 {
		t.Fatalf("double-click reset: %v", a.grid.colSize)
	}
	r := groupRect(t, tt, locales.GridCell(1))
	tt.Move(r.X+r.W-8, r.Y+6)
	tt.Frame()
	clickButton(t, tt, locales.GridZoom())
	tt.Frame()
	if !a.grid.zoomed {
		t.Fatal("zoom button failed")
	}
	r = groupRect(t, tt, locales.GridCell(1))
	tt.Move(r.X+r.W-8, r.Y+6)
	tt.Frame()
	clickButton(t, tt, locales.GridRestore())
	tt.Frame()
	if a.grid.zoomed {
		t.Fatal("restore button failed")
	}
	clickButton(t, tt, locales.GridShowPanels())
	tt.Frame()
	if a.grid.concentrated || !tt.HasText(locales.SessionsTitle(8)) {
		t.Fatal("restoring panels failed")
	}
	// Dense layouts retain usable controls in a smaller window too.
	small := ui.NewTester(a.View, 1000, 700)
	small.SetLocale("zh-Hans")
	small.SetDark(true)
	p.tt = small
	small.Frame()
	for i := range 8 {
		r := groupRect(t, small, locales.GridCell(i+1))
		if r.W < 100 || r.H < 100 {
			t.Fatalf("small-window cell %d is unusable: %v", i, r)
		}
	}
	if err := small.Click(locales.GridTitle() + " …"); err != nil {
		t.Fatal(err)
	}
	if err := small.ChooseMenuItem(locales.GridExit()); err != nil {
		t.Fatal(err)
	}
	small.Frame()
	if a.grid.enabled() || len(a.sessions) != 8 || a.current() == nil || a.current().term() == nil {
		t.Fatal("exiting the grid closed sessions")
	}
}
