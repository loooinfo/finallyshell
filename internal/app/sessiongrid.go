package app

import (
	"slices"
	"strconv"
	"strings"

	"finallyshell/internal/config"
	"finallyshell/internal/icons"
	"finallyshell/internal/widgets"
	"finallyshell/locales"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A grid is a window's arrangement of existing sessions, never their owner.
// Removing a view, changing its layout or returning to a single view cannot
// disconnect a session. A session has one visible cell and one owning window.
type sessionGrid struct {
	rows, cols       int
	slots            []*Session // all pages; cells is a slice of the current page
	cells            []*Session
	page             int
	focus            int
	selected         *Session
	refocus          bool // give the keyboard to the selected cell when it is drawn
	peek             bool // temporarily viewing a session alone; cells are retained
	zoomed           bool
	concentrated     bool
	titles           bool          // reserve title rows only when explicitly pinned
	commandScope     gridSendScope // command bar only; never the Commands tab's send target
	emptyBar         cmdBar
	rowSize, colSize [3]float32
	headerHover      [8]bool
	headerMenu       [8]bool
	headerDrag       *Session
	headerBox        [8]ui.Element
	headerTrack      [8]func(ui.Point)
}

func (g *sessionGrid) enabled() bool { return len(g.cells) > 1 }
func (g *sessionGrid) shown() bool   { return g.enabled() && !g.peek }

// focusMode tells whether the grid shows the terminal alone: the
// concentrated view, without the sidebars and the bottom panel.
func (g *sessionGrid) focusMode() bool { return g.enabled() && g.concentrated }

func (a *App) gridVisible() bool {
	return a.grid.shown() && a.terminalShown()
}

func (g *sessionGrid) index(s *Session) int {
	if s == nil {
		return -1
	}
	return slices.Index(g.cells, s)
}

func (g *sessionGrid) slot(s *Session) int {
	if s == nil {
		return -1
	}
	return slices.Index(g.slots, s)
}

func (g *sessionGrid) pageCount() int {
	if !g.enabled() {
		return 0
	}
	return len(g.slots) / len(g.cells)
}

func (g *sessionGrid) showPage(page int) {
	g.page = page
	size := g.rows * g.cols
	g.cells = g.slots[page*size : (page+1)*size]
	g.peek, g.zoomed = false, false
	g.headerHover, g.headerMenu, g.headerDrag = [8]bool{}, [8]bool{}, nil
}

// Empty cells retain their positions, but do not leave empty trailing pages.
func (g *sessionGrid) trimPages() {
	size := len(g.cells)
	end := len(g.slots)
	for end > size && g.slots[end-1] == nil {
		end--
	}
	g.slots = g.slots[:((end+size-1)/size)*size]
	page := min(g.page, g.pageCount()-1)
	if page != g.page {
		g.showPage(page)
	}
}

func (a *App) changeGridPage(page int) {
	g := &a.grid
	if page < 0 || page >= g.pageCount() || page == g.page && !g.peek {
		return
	}
	g.showPage(page)
	a.moving = nil
	index := min(g.focus, len(g.cells)-1)
	if g.cells[index] == nil {
		for i, s := range g.cells {
			if s != nil {
				index = i
				break
			}
		}
	}
	a.focusGridCell(index, true)
}

func (g *sessionGrid) equalize() {
	for i := range g.rowSize {
		g.rowSize[i], g.colSize[i] = 50, 50
		if i < g.rows-1 {
			g.rowSize[i] = 100 / float32(g.rows-i)
		}
		if i < g.cols-1 {
			g.colSize[i] = 100 / float32(g.cols-i)
		}
	}
}

func (a *App) setGridLayout(rows, cols int) {
	if rows < 1 || cols < 1 || rows > 4 || cols > 4 || rows*cols < 2 || rows*cols > 8 {
		return
	}
	g := &a.grid
	first := !g.enabled()
	previous := g.slots
	if first {
		for _, s := range a.sessions {
			if s.isNewTab() || s.isPanelTab() {
				continue
			}
			previous = append(previous, s)
		}
		// Match the connection manager's case-insensitive name ordering.
		// Equal names retain their session-list order.
		slices.SortStableFunc(previous, func(x, y *Session) int {
			return strings.Compare(strings.ToLower(x.label()), strings.ToLower(y.label()))
		})
	}
	for len(previous) > 0 && previous[len(previous)-1] == nil {
		previous = previous[:len(previous)-1]
	}
	size := rows * cols
	slots := make([]*Session, max(1, (len(previous)+size-1)/size)*size)
	copy(slots, previous)
	g.rows, g.cols, g.slots = rows, cols, slots
	page := 0
	if !first {
		page = min(g.page, len(slots)/size-1)
		if slot := g.slot(a.current()); slot >= 0 {
			page = slot / size
		}
	}
	g.showPage(page)
	a.moving = nil
	g.equalize()
	index := g.index(a.current())
	if index < 0 {
		index = min(g.focus, len(g.cells)-1)
		if first || g.cells[index] == nil {
			for i, s := range g.cells {
				if s != nil {
					index = i
					break
				}
			}
		}
	}
	a.focusGridCell(index, true)
}

// Selection is still the window's active session. Rendering a cell never
// temporarily changes it, so files, monitoring, shortcuts and sends agree.
func (a *App) syncGridSelection() {
	g := &a.grid
	if !g.enabled() {
		return
	}
	cur := a.current()
	if cur == g.selected {
		return
	}
	g.selected = cur
	if slot := g.slot(cur); slot >= 0 {
		page, index := slot/len(g.cells), slot%len(g.cells)
		if page != g.page {
			g.showPage(page)
			a.moving = nil
		}
		if index != g.focus {
			g.zoomed = false
		}
		g.focus, g.peek = index, false
		if !cur.isNewTab() {
			a.followShellDir(cur)
		}
	} else {
		g.peek = cur != nil
		g.zoomed = false
	}
}

func (a *App) focusGridCell(index int, keyboard bool) {
	g := &a.grid
	if index < 0 || index >= len(g.cells) {
		return
	}
	if index != g.focus {
		g.zoomed = false
	}
	g.focus, g.peek = index, false
	s := g.cells[index]
	g.selected = s
	g.refocus = keyboard
	a.active = slices.Index(a.sessions, s)
	if s != nil {
		s.panelMax = false
		if !s.isNewTab() {
			a.followShellDir(s)
		}
	}
	a.changed()
}

// Placing a session already in the grid swaps its old cell with the target.
// Replacing an unshown session just returns the previous one to the list.
func (a *App) putGridSession(index int, s *Session) {
	g := &a.grid
	if !g.enabled() || index < 0 || index >= len(g.cells) || s == nil || s.isNewTab() || s.isPanelTab() {
		return
	}
	owner := a.winOf(s)
	if owner == nil {
		return
	}
	if owner != a.mainWin {
		a.moveToWindow(s, a.mainWin)
	}
	replaced := g.cells[index]
	if old := g.slot(s); old >= 0 {
		g.slots[old], g.cells[index] = g.cells[index], s
	} else {
		g.cells[index] = s
	}
	a.focusGridCell(index, true)
	a.discardGridPlaceholder(replaced)
	g.trimPages()
}

// A pending credential prompt has no live connection to retain. Do not
// leave an abandoned new-tab row when its destination disappears.
func (a *App) discardGridPlaceholder(s *Session) {
	if s == nil || !s.isNewTab() || a.grid.slot(s) >= 0 {
		return
	}
	if a.isOpen(s) {
		a.closeSession(s)
	}
}

func (a *App) removeGridCell(index int) {
	if index < 0 || index >= len(a.grid.cells) {
		return
	}
	a.removeGridSlot(a.grid.page*len(a.grid.cells) + index)
}

func (a *App) removeGridSlot(slot int) {
	g := &a.grid
	if slot < 0 || slot >= len(g.slots) {
		return
	}
	index, page := slot%len(g.cells), slot/len(g.cells)
	s := g.slots[slot]
	g.slots[slot] = nil
	if page == g.page {
		g.headerHover[index], g.headerMenu[index] = false, false
	}
	if g.headerDrag == s {
		g.headerDrag = nil
	}
	defer a.discardGridPlaceholder(s)
	if s != nil && a.moving != nil && s.panes.has(a.moving) {
		a.moving = nil
	}
	oldPage, peek := g.page, g.peek
	g.trimPages()
	g.peek = peek
	if (page == oldPage && index == g.focus || oldPage != g.page) && !g.peek {
		g.zoomed = false
		for step := 1; step < len(g.cells); step++ {
			next := (index + step) % len(g.cells)
			if g.cells[next] != nil {
				a.focusGridCell(next, true)
				return
			}
		}
		a.focusGridCell(index, true)
	}
	a.changed()
}

func (a *App) forgetGridSession(s *Session) {
	if slot := a.grid.slot(s); slot >= 0 {
		a.removeGridSlot(slot)
	}
}

func (a *App) zoomGridCell(index int) {
	if index < 0 || index >= len(a.grid.cells) || a.grid.cells[index] == nil {
		return
	}
	a.grid.headerMenu = [8]bool{}
	zoom := !a.grid.zoomed || a.grid.focus != index
	a.focusGridCell(index, true)
	a.grid.zoomed = zoom
}

func (a *App) moveGridFocus(d paneDir) {
	g := &a.grid
	row, col := g.focus/g.cols, g.focus%g.cols
	switch d {
	case paneLeft:
		col--
	case paneRight:
		col++
	case paneUp:
		row--
	case paneDown:
		row++
	}
	if row >= 0 && row < g.rows && col >= 0 && col < g.cols {
		a.focusGridCell(row*g.cols+col, true)
	}
}

// The existing pane keys navigate within a session first, then cross into
// the neighboring session cell at its edge.
func (a *App) moveTerminalFocus(s *Session, d paneDir) {
	if s != nil && s.split() && s.panes.neighbor(s.pane(), d) != nil {
		a.movePaneFocus(s, d)
	} else if a.gridVisible() {
		a.moveGridFocus(d)
	}
}

// Credentials use the existing dialogs. The destination is an explicit new
// tab, so a late answer cannot replace another cell or create a stray session.
func (a *App) openGridHost(index int, h *config.Host) {
	if index < 0 || index >= len(a.grid.cells) || !a.gridHostAvailable(h) {
		return
	}
	w := a.mainWin
	tab := newSession(nil)
	replaced := a.grid.cells[index]
	a.sessions = append(a.sessions, tab)
	a.grid.cells[index] = tab
	a.focusGridCell(index, true)
	a.discardGridPlaceholder(replaced)
	var open func()
	open = func() {
		if a.winOf(tab) != w || w.grid.slot(tab) < 0 || !tab.isNewTab() {
			return
		}
		a.in(w, func() {
			if !a.gridHostAvailable(h) {
				a.closeSession(tab)
				return
			}
			if a.readChainSecrets(h, open) {
				return
			}
			if need := a.missingSecret(h); need != nil {
				if a.deferPasswordPrompt(tab, open) {
					return
				}
				a.askSecret(need, open)
				a.pwTab, a.pwGridHost = tab, h
				a.pwCancel = func() {
					if a.isOpen(tab) && tab.isNewTab() {
						a.closeSession(tab)
					}
				}
				return
			}
			selected := a.current()
			a.fillTab(tab, h, a.passwords[h.ID])
			if selected != tab {
				a.active = slices.Index(a.sessions, selected)
			}
			a.syncGridSelection()
		})
	}
	open()
}

func (a *App) gridHostAvailable(h *config.Host) bool {
	return h != nil && !h.Deleted() && a.hosts.Host(h.ID) == h
}

func (a *App) gridLayoutItems(m *ui.Menu) {
	for _, layout := range []struct {
		rows, cols int
		label      func() string
	}{
		{1, 2, locales.GridHorizontal}, {2, 1, locales.GridVertical}, {2, 2, locales.GridFour}, {2, 3, locales.GridSix}, {2, 4, locales.GridEight},
	} {
		m.Item(layout.label()).Checked(a.grid.rows == layout.rows && a.grid.cols == layout.cols && !a.grid.peek).OnClick(a.on(func() { a.setGridLayout(layout.rows, layout.cols) }))
	}
	if a.grid.pageCount() > 1 {
		m.Separator()
		m.Item(locales.GridPreviousPage()).Disabled(a.grid.page == 0).OnClick(a.on(func() { a.changeGridPage(a.grid.page - 1) }))
		m.Item(locales.GridNextPage()).Disabled(a.grid.page == a.grid.pageCount()-1).OnClick(a.on(func() { a.changeGridPage(a.grid.page + 1) }))
	}
	m.Separator()
	m.Item(locales.GridExit()).Disabled(!a.grid.enabled()).OnClick(a.on(a.exitSessionGrid))
}
func (a *App) gridLayoutMenu(m *ui.Menu) { m.Submenu(locales.GridTitle(), a.gridLayoutItems) }
func (a *App) gridSessionMenu(m *ui.Menu, s *Session) {
	a.gridLayoutMenu(m)
	if !a.grid.enabled() {
		return
	}
	m.Submenu(locales.GridAdd(), func(m *ui.Menu) {
		for index := range a.grid.cells {
			m.Item(locales.GridCell(index + 1)).ID(paneNumber(index)).OnClick(a.on(func() { a.putGridSession(index, s) }))
		}
	})
	if slot := a.grid.slot(s); slot >= 0 {
		m.Item(locales.GridRemove()).OnClick(a.on(func() { a.removeGridSlot(slot) }))
	}
}
func (a *App) gridButton() {
	b := ui.Button("").Label(locales.GridTitle()).Tooltip(locales.GridTitle()).Style(style.NoShrink(true))
	b.Children(func() { ui.Icon(icons.Get("layout-grid")).Style(style.FontSize(13)) })
	b.PopoverMenuButton(a.gridLayoutItems, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Side: ui.SideTop, Align: style.End}})
}
func (a *App) gridSessionLocation(slot int) (label, hint string) {
	index := slot % len(a.grid.cells)
	if a.grid.pageCount() > 1 {
		page := slot/len(a.grid.cells) + 1
		return locales.GridPageCellBadge(page, index+1), locales.GridInPageCell(page, index+1)
	}
	return locales.GridCellBadge(index + 1), locales.GridInCell(index + 1)
}
func (a *App) gridSessionBadge(slot int, active func() bool) {
	fg := func() style.Color {
		if active() {
			return style.Palette.AccentText
		}
		return style.Palette.Accent
	}
	bg := func() style.Color {
		if active() {
			return style.Palette.AccentText.Alpha(0.22)
		}
		return style.Palette.Accent.Alpha(0.12)
	}
	label, hint := a.gridSessionLocation(slot)
	ui.Text(label).Style(style.SingleLine(true), style.FontWeight(style.Bold), style.FontSize(10.5), style.Padding(1, 5), style.Radius(5), style.Background(bg), style.BorderWidth(1), style.BorderColor(func() style.Color { return fg().Alpha(0.25) }), style.TextColor(fg), style.NoShrink(true)).Label(hint).Tooltip(hint)
}
func (a *App) gridArea() {
	g := &a.grid
	a.follow(func() {
		if g.shown() && a.moving != nil {
			visible := false
			for i, s := range g.cells {
				if s != nil && s.panes.has(a.moving) && (!g.zoomed || i == g.focus) {
					visible = true
				}
			}
			if !visible {
				a.moving = nil
				a.changed()
			}
		}
	})
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
		a.gridToolbar()
		ui.Show(a.live(func() bool { return g.peek }), func() {
			a.showing(a.current, func(s *Session) {
				if s == nil || s.isNewTab() {
					a.startPage(s)
				} else {
					a.sessionTerminal(s, true)
				}
			})
		}, func() {
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
				type arrangement struct{ rows, cols, page, zoom int }
				ui.DynamicOn(a.live(func() arrangement {
					zoom := -1
					if g.zoomed && g.cells[g.focus] != nil {
						zoom = g.focus
					}
					return arrangement{g.rows, g.cols, g.page, zoom}
				}), func(at arrangement) {
					if at.zoom >= 0 {
						a.sessionGridCell(at.zoom)
					} else {
						a.sessionGridRows(0)
					}
				})
			})
			ui.Show(a.live(a.commandBarOn), func() { a.showing(a.current, a.commandBar) })
		})
	})
}
func (a *App) gridToolbar() {
	g := &a.grid
	row := ui.Row().Style(style.Gap(6), style.Padding(4, 6), style.Align(style.Center), style.Background(style.Palette.Surface), style.NoShrink(true))
	compact := func() bool { return row.Size().Get().Width < 780 }
	button := func(label func() string, icon func() string) ui.Element {
		b := ui.Button(func() string {
			if compact() {
				return ""
			}
			return label()
		}).Label(label).Tooltip(label).Style(style.NoShrink(true))
		b.Children(func() {
			ui.Show(compact, func() { ui.Icon(func() *ui.SVG { return icons.Get(icon()) }).Style(style.FontSize(15)) })
		})
		return b
	}
	row.Children(func() {
		b := ui.Button(locales.GridTitle()).Style(style.NoShrink(true))
		b.PopoverMenuButton(a.gridLayoutItems, ui.PopoverMenuButtonOptions{})
		ui.Text(a.live(func() string { return strconv.Itoa(g.rows) + " × " + strconv.Itoa(g.cols) })).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(11), style.NoShrink(true))
		ui.Show(a.live(func() bool { return g.pageCount() > 1 }), func() {
			button(locales.GridPreviousPage, func() string { return "chevron-left" }).Disabled(a.live(func() bool { return g.page == 0 })).OnClick(a.on(func() { a.changeGridPage(g.page - 1) }))
			ui.Text(a.live(func() string { return locales.GridPage(g.page+1, g.pageCount()) })).Style(style.SingleLine(true), style.TextColor(style.Palette.TextMuted), style.FontSize(11), style.NoShrink(true))
			button(locales.GridNextPage, func() string { return "chevron-right" }).Disabled(a.live(func() bool { return g.page == g.pageCount()-1 })).OnClick(a.on(func() { a.changeGridPage(g.page + 1) }))
		})
		ui.Show(a.live(func() bool { return g.peek }), func() {
			ui.Button(locales.GridReturn()).Style(style.NoShrink(true)).OnClick(a.on(func() { a.focusGridCell(g.focus, true) }))
		}, func() {
			a.gridIcon("rotate-cw", locales.GridRotate(), func() { a.setGridLayout(g.cols, g.rows) })
			a.gridIcon("columns-2", locales.GridEqualize(), g.equalize)
		})
		ui.Text(a.live(func() string {
			label := locales.GridHint()
			if s := a.current(); s != nil && !s.isNewTab() {
				label = locales.GridCommandTarget(s.label())
				if g.shown() {
					label = locales.GridCell(g.focus+1) + " · " + label
				}
			}
			if g.shown() && g.commandScope != gridSendCurrent {
				label = a.gridCommandScopeLabel()
			}
			return label
		})).Style(style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0), style.FontSize(11), style.TextColor(style.Palette.TextMuted)).Tooltip(locales.GridHint())
		ui.Show(a.live(func() bool { s := a.current(); return s != nil && s.localElevated }), func() { adminBadge(func() bool { return false }) })
		button(a.live(func() string {
			if g.concentrated {
				return locales.GridShowPanels()
			}
			return locales.GridFocusMode()
		}), a.live(func() string {
			if g.concentrated {
				return "minimize-2"
			}
			return "maximize-2"
		})).OnClick(a.on(func() { g.concentrated = !g.concentrated }))
		more := ui.Button("").Label(locales.GridSettings()).Tooltip(locales.GridSettings()).Style(style.NoShrink(true))
		more.Children(func() { ui.Icon(icons.Get("settings")).Style(style.FontSize(15)) })
		more.PopoverMenuButton(func(m *ui.Menu) {
			if g.shown() {
				m.Submenu(locales.GridCell(g.focus+1), func(m *ui.Menu) { a.gridCellMenu(m, g.focus) })
			}
			m.Item(locales.GridPinTitles()).Checked(g.titles).OnClick(a.on(func() { g.titles = !g.titles }))
			m.Separator()
			s := a.current()
			m.Item(locales.GridSingle()).Disabled(s == nil || s.isNewTab()).OnClick(a.on(func() { g.peek = true }))
			m.Item(locales.GridExit()).OnClick(a.on(a.exitSessionGrid))
		}, ui.PopoverMenuButtonOptions{})
	})
}
func (a *App) exitSessionGrid() {
	cells := a.grid.slots
	a.grid = sessionGrid{}
	for _, s := range cells {
		a.discardGridPlaceholder(s)
	}
	a.changed()
}
func (a *App) gridIcon(icon, label string, action func()) {
	b := ui.Button("").Label(label).Tooltip(label).Style(style.Padding(3, 5), style.NoShrink(true))
	b.Children(func() { ui.Icon(icons.Get(icon)).Style(style.FontSize(13)) })
	b.OnClick(a.on(action))
}
func (a *App) sessionGridRows(row int) {
	if row == a.grid.rows-1 {
		a.sessionGridCols(row, 0)
		return
	}
	a.gridSplit(&a.grid.rowSize[row], true, a.grid.rows-row, func() { a.sessionGridCols(row, 0) }, func() { a.sessionGridRows(row + 1) })
}
func (a *App) sessionGridCols(row, col int) {
	if col == a.grid.cols-1 {
		a.sessionGridCell(row*a.grid.cols + col)
		return
	}
	a.gridSplit(&a.grid.colSize[col], false, a.grid.cols-col, func() { a.sessionGridCell(row*a.grid.cols + col) }, func() { a.sessionGridCols(row, col+1) })
}
func (a *App) gridSplit(pct *float32, vertical bool, remaining int, first, second func()) {
	a.split(splitDivider{shown: func() float32 { return *pct }, set: func(v float32) { *pct = v }, reset: 100 / float32(remaining), kept: true, limits: func() splitLimits {
		minimum := float32(180)
		if vertical {
			minimum = 120
		}
		return splitLimits{first: minimum, second: minimum * float32(remaining-1), vertical: vertical, percent: true}
	}}, first, second)
}
func (a *App) gridChooseMenu(m *ui.Menu, index int) {
	m.MaxWidth(360)
	m.Submenu(locales.GridExisting(), func(m *ui.Menu) {
		n := 0
		for _, s := range a.sessions {
			if s.isNewTab() || s.isPanelTab() {
				continue
			}
			n++
			name := s.label() + " · " + s.target()
			slot := a.grid.slot(s)
			label := name
			if slot >= 0 {
				badge, _ := a.gridSessionLocation(slot)
				label = badge + " · " + name
			}
			m.Item(label).ID(paneNumber(int(s.ID))).Checked(a.grid.cells[index] == s).OnClick(a.on(func() { a.putGridSession(index, s) }))
		}
		if n == 0 {
			m.Item(locales.GridNoSessions()).Disabled(true)
		}
	})
	m.Submenu(locales.GridNewConnection(), func(m *ui.Menu) { a.gridHostMenu(m, index, "") })
}
func (a *App) gridHostMenu(m *ui.Menu, index int, parent string) {
	folders, hosts := a.hosts.Subfolders(parent), a.hosts.HostsIn(parent)
	for _, f := range folders {
		m.Submenu(f.Name, func(m *ui.Menu) { a.gridHostMenu(m, index, f.ID) }).ID("grid-folder-" + f.ID)
	}
	for _, h := range hosts {
		m.Item(h.Title() + " · " + h.Target()).ID("grid-host-" + h.ID).OnClick(a.on(func() { a.openGridHost(index, h) }))
	}
	if len(folders)+len(hosts) == 0 {
		m.Item(locales.GridNoSavedHosts()).Disabled(true)
	}
}
func (a *App) gridCellMenu(m *ui.Menu, index int) {
	a.gridChooseMenu(m, index)
	m.Separator()
	s := a.grid.cells[index]
	zoom := locales.GridZoom()
	if a.grid.zoomed && a.grid.focus == index {
		zoom = locales.GridRestore()
	}
	m.Item(zoom).Disabled(s == nil || s.isNewTab()).OnClick(a.on(func() { a.zoomGridCell(index) }))
	m.Item(locales.GridRemove()).Disabled(s == nil).OnClick(a.on(func() { a.removeGridCell(index) }))
}

const (
	gridHeaderHeight = 28
	gridCornerWidth  = 54
	gridCornerHeight = 22
	gridCornerInset  = 6
)

func (a *App) sessionGridCell(index int) {
	a.showing(func() *Session { return at(a.grid.cells, index) }, func(s *Session) { a.gridCellView(index, s) })
}
func (a *App) gridCellView(index int, s *Session) {
	g := &a.grid
	box := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Background(a.live(func() style.Color { return a.termColors().Background }))).Label(locales.GridCell(index + 1)).Role(ui.RoleGroup)
	if s == nil || s.term() == nil {
		box.TabStop(false).FocusRing(false)
	}
	a.follow(func() {
		if g.focus == index && g.refocus {
			g.refocus = false
			if s != nil && s.term() != nil {
				s.panes.refocus = true
				a.changed()
			} else {
				box.Focus()
			}
		}
	})
	box.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			a.focusGridCell(index, false)
		}
	})
	over := ui.NewSignal(false)
	box.OnDragOver(func(_ sessionDrag, on bool) { over.Set(on) }).OnDrop(func(d sessionDrag, _ ui.Point) {
		over.Set(false)
		if d.s != nil && !d.s.isNewTab() {
			a.putGridSession(index, d.s)
			a.changed()
		}
	})
	hover := a.bound(&g.headerHover[index])
	track := func(x, y float32) {
		corner := x < 24 || x > box.Bounds().W-24
		on := y < gridHeaderHeight && (hover.Peek() || y < 12 && corner)
		hover.Set(on)
	}
	g.headerBox[index] = box
	g.headerTrack[index] = func(at ui.Point) {
		x, y, _ := box.WindowToLocal(at.X, at.Y)
		track(x, y)
	}
	ui.OnCleanup(func() {
		if g.headerBox[index] == box {
			g.headerTrack[index] = nil
			g.headerBox[index] = ui.Element{}
		}
	})
	box.OnHover(func(on bool) {
		if !on {
			hover.Set(false)
			g.headerHover[index] = false
		}
	}).OnPointerMove(track)
	fixed := a.live(func() bool { return g.titles || s == nil || s.isNewTab() })
	compact := func() bool { return box.Size().Get().Width < 240 }
	menu := a.bound(&g.headerMenu[index])
	show := a.live(func() bool {
		if s != nil && a.current() == s && s.pane() != nil && s.pane().find.open && !fixed() && !menu.Get() {
			return false
		}
		return hover.Get() || menu.Get() || s != nil && g.headerDrag == s
	})
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if g.focus == index || over.Peek() {
			p.Border(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, style.Palette.Accent, 2, 0)
		}
	})
	a.repaint(box)
	ui.Watch(over.Get, func(bool, bool) { box.Repaint() })
	box.Children(func() {
		ui.Show(fixed, func() { a.gridCellHeader(index, s, false, compact, menu) })
		ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			if s == nil {
				ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
					ui.Text(locales.GridEmpty()).Style(style.TextColor(a.live(func() style.Color { return a.termColors().Foreground.Alpha(0.65) })), style.FontSize(13))
					ui.Text(locales.GridEmptyNote()).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.FontSize(10), style.TextColor(a.live(func() style.Color { return a.termColors().Foreground.Alpha(0.5) })))
					b := ui.Button(locales.GridChoose()).Label(locales.GridChoose() + " " + paneNumber(index+1))
					b.PopoverMenuButton(func(m *ui.Menu) { a.gridChooseMenu(m, index) }, ui.PopoverMenuButtonOptions{})
				})
			} else {
				ui.Show(a.live(s.isNewTab), func() {
					ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center)).Children(func() { widgets.Muted(locales.GridPending()) })
				}, func() { a.sessionTerminal(s, false) })
			}
		})
		ui.Show(func() bool { return !fixed() && show() }, func() { a.gridCellHeader(index, s, true, compact, menu) })
		a.gridCellCorner(index)
	})
}
func (a *App) gridCellCorner(index int) {
	fg := a.live(func() style.Color {
		if a.grid.focus == index {
			return style.Palette.AccentText
		}
		return a.termColors().Foreground.Alpha(0.8)
	})
	bg := a.live(func() style.Color {
		if a.grid.focus == index {
			return style.Palette.Accent
		}
		return a.termColors().Background.Alpha(0.9)
	})
	border := a.live(func() style.Color {
		if a.grid.focus == index {
			return style.Palette.Accent
		}
		return a.termColors().Foreground.Alpha(0.3)
	})
	ui.Text(locales.GridCellBadge(index+1)).Label(locales.GridCellCorner(index+1)).Style(style.SingleLine(true), style.FontWeight(style.Bold), style.FontSize(10.5), style.TextAlign(style.Center), style.Padding(2, 6), style.Width(gridCornerWidth), style.Height(gridCornerHeight), style.Radius(5), style.Background(bg), style.BorderWidth(1), style.BorderColor(border), style.TextColor(fg), style.Position(style.Absolute), style.Top(gridCornerInset), style.Right(gridCornerInset), style.ZIndex(3)).PassThrough(true)
}
func (a *App) gridCellHeader(index int, s *Session, floating bool, compact func() bool, menu *ui.Signal[bool]) {
	g := &a.grid
	row := ui.Row().OnClick(a.on(func() { a.focusGridCell(index, true) })).Style(style.Gap(4), style.Padding(2, 6), style.Height(gridHeaderHeight), style.Align(style.Center), style.Background(style.Palette.Surface), style.NoShrink(true))
	if floating {
		row.Style(style.Position(style.Absolute), style.Top(1), style.Left(1), style.Right(gridCornerWidth+gridCornerInset*2), style.ZIndex(1))
	} else {
		row.Style(style.PaddingRight(gridCornerWidth + gridCornerInset*2))
	}
	row.Children(func() {
		ui.Show(func() bool { return !compact() }, func() {
			ui.Text(paneNumber(index+1)).Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
		})
		if s != nil {
			name := ui.Text(a.live(func() string {
				if s.isNewTab() {
					return locales.GridPending()
				}
				return s.label()
			})).Style(style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0), style.FontSize(12))
			name.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
					a.focusGridCell(index, true)
				}
			})
			if !s.isNewTab() {
				name.Tooltip(a.live(s.target)).Drag(sessionDrag{s}).OnDragging(a.onWith(func(on bool) {
					if on {
						g.headerDrag = s
					} else if g.headerDrag == s {
						g.headerDrag = nil
					}
				})).OnDragMissed(func(at ui.Point) { a.dropOutside(a.mainWin, s, at, a.mainW, a.mainH); a.changed() })
				sessionMark(a, s, a.live(func() bool { return g.focus == index }))
			}
			if s.localElevated {
				adminBadge(func() bool { return false })
			}
			ui.Show(func() bool { return !compact() }, func() {
				ui.DynamicOn(a.live(func() bool { return g.zoomed }), func(zoomed bool) {
					label, icon := locales.GridZoom(), "maximize-2"
					if zoomed {
						label, icon = locales.GridRestore(), "minimize-2"
					}
					a.gridIcon(icon, label, func() { a.zoomGridCell(index) })
				})
			})
		} else {
			widgets.Muted(locales.GridCell(index+1)).Style(style.FontSize(11), style.Grow(1))
		}
		choose := ui.Button("▾").Label(locales.GridReplace()+" "+paneNumber(index+1)).Tooltip(locales.GridReplace()).Style(style.Padding(3, 5), style.NoShrink(true))
		choose.PopoverMenuButton(func(m *ui.Menu) {
			if ui.Untrack(compact) {
				a.gridCellMenu(m, index)
			} else {
				a.gridChooseMenu(m, index)
			}
		}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: style.End}, Open: menu})
		if s != nil {
			ui.Show(func() bool { return !compact() }, func() {
				a.gridIcon("x", locales.GridRemove()+" "+paneNumber(index+1), func() { a.removeGridCell(index) })
			})
		}
	})
}
