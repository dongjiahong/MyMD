package app

import (
	"fmt"
	"image"
	"path/filepath"
	"runtime"
	"strconv"

	"mymd/internal/editor"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	tabBarHeight = float32(38)
	sidebarWidth = float32(220)
)

// View renders the entire MyMD single-window multi-tab interface.
func (a *App) View() {
	c := ui.Current()
	a.mainCx = c

	ui.DynamicOn(func() bool {
		a.watchState()
		return a.isDark(c.Theme().Dark)
	}, func(dark bool) {
		pal := chromeColors(dark)
		docTh := documentTheme(dark)
		pg := pageStyle(dark)

		root := ui.Column().Key("mymd-root").
			Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(pal.windowBg))
		a.bindShortcuts(root, c)

		// Window-level drag & drop for opening .md files anywhere on the window.
		root.OnFileDrop(func(files []string) {
			a.handleDropFiles(a.activeTab(), files, -1)
		})

		root.Children(func() {
			a.tabBarView(c, pal)

			// Main body: collapsible 220px left sidebar + editor canvas, separated
			// by an aligned 1px hairline that meets the tab bar cleanly.
			body := ui.Row().Key("mymd-body").
				Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch), s.Background(pal.paperBg))
			body.Children(func() {
				ui.Show(func() bool {
					a.watchState()
					return a.sidebarOpen
				}, func() {
					a.sidebarView(pal)
				})

				a.editorPaneView(pal, docTh, pg)
			})

			a.toastView(pal)
			a.pdfExportModal(pal)
		})
	})
}

func (a *App) bindShortcuts(el ui.Element, c *ui.Context) {
	el.OnShortcut(ui.Cmd, ui.KeyT, func() { a.NewTab() })
	el.OnShortcut(ui.Cmd, ui.KeyN, func() { a.NewTab() })
	el.OnShortcut(ui.Cmd, ui.KeyO, func() { a.PromptOpenFile() })
	el.OnShortcut(ui.Cmd, ui.KeyS, func() { a.SaveActive() })
	el.OnShortcut(ui.Cmd|ui.Shift, ui.KeyS, func() { a.SaveActiveAs() })
	el.OnShortcut(ui.Cmd, ui.KeyW, func() { a.CloseTab(a.activeIdx) })
	el.OnShortcut(ui.Cmd, ui.KeyBackslash, func() { a.ToggleSidebar() })
	el.OnShortcut(ui.Cmd|ui.Shift, ui.KeyM, func() { a.ToggleSource() })
	el.OnShortcut(ui.Cmd|ui.Shift, ui.KeyE, func() { a.promptExportPDF() })
	el.OnShortcut(ui.Cmd|ui.Shift, ui.KeyD, func() { a.ToggleDarkMode(c.Theme().Dark) })
	el.OnShortcut(ui.Cmd, ui.KeyEqual, func() { a.adjustZoom(0.1) })
	el.OnShortcut(ui.Cmd, ui.KeyMinus, func() { a.adjustZoom(-0.1) })
	el.OnShortcut(ui.Cmd, ui.Key0, func() { a.resetZoom() })
	el.OnShortcut(ui.Ctrl, ui.KeyTab, func() { a.StepTab(1) })
	el.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyTab, func() { a.StepTab(-1) })

	digitKeys := []ui.Key{
		ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5,
		ui.Key6, ui.Key7, ui.Key8, ui.Key9,
	}
	for idx, k := range digitKeys {
		i := idx
		el.OnShortcut(ui.Cmd, k, func() {
			if i == 8 && len(a.tabs) > 9 {
				a.SelectTab(len(a.tabs) - 1)
				return
			}
			a.SelectTab(i)
		})
	}
}

func (a *App) tabBarView(c *ui.Context, pal chromePalette) {
	tb := c.TitleBar().Get()
	leftInset := tb.Left
	if runtime.GOOS == "darwin" && leftInset < 72 {
		leftInset = 76
	}
	rightInset := tb.Right
	if rightInset < 8 {
		rightInset = 10
	}

	bar := ui.Row().Key("mymd-tabbar").
		Style(
			s.Height(tabBarHeight),
			s.NoShrink(true),
			s.Padding(0, rightInset, 0, leftInset),
			s.Gap(4),
			s.Align(s.Center),
			s.Background(pal.barBg),
			s.BorderColor(pal.hairline),
			s.BorderWidth(0, 0, 1, 0),
		)
	bar.DragWindow()

	bar.Children(func() {
		a.iconButton("btn-sidebar", iconSidebar, "切换侧边栏 (⌘\\)", func() bool {
			a.watchState()
			return a.sidebarOpen
		}, pal, a.ToggleSidebar)

		// Horizontally scrollable multi-tab strip.
		strip := ui.ScrollView().Key("tab-strip").
			Style(s.Grow(1), s.MinWidth(0), s.Height(tabBarHeight)).
			ScrollbarAxes(false, false)
		strip.Children(func() {
			ui.Row().Style(s.Height(tabBarHeight), s.Align(s.Center), s.Gap(2), s.Padding(0, 4)).Children(func() {
				ui.DynamicOn(a.watchState, func(uint64) {
					for i, t := range a.tabs {
						a.tabItemView(i, t, i == a.activeIdx, pal)
					}
					a.iconButton("btn-new-tab", iconPlus, "新建标签页 (⌘T)", nil, pal, func() { a.NewTab() })
				})
			})
		})

		// Right-side compact utility actions.
		ui.Row().Style(s.NoShrink(true), s.Gap(2), s.Align(s.Center)).Children(func() {
			a.iconButton("btn-open", iconFolderOpen, "打开文件 (⌘O)", nil, pal, a.PromptOpenFile)
			a.iconButton("btn-source", iconCode, "源码模式 (⇧⌘M)", func() bool {
				a.watchState()
				t := a.activeTab()
				return t != nil && t.sourceMode
			}, pal, a.ToggleSource)
			a.iconButton("btn-pdf", iconFilePDF, "导出矢量 PDF (⇧⌘E)", nil, pal, a.promptExportPDF)
			themeIcon := iconMoon
			if pal.dark {
				themeIcon = iconSun
			}
			a.iconButton("btn-theme", themeIcon, "切换深浅外观 (⇧⌘D)", nil, pal, func() {
				a.ToggleDarkMode(c.Theme().Dark)
			})
		})
	})
}

func (a *App) tabItemView(idx int, t *Tab, active bool, pal chromePalette) {
	key := fmt.Sprintf("tab-%d", t.id)
	bg := s.Transparent
	textCol := pal.textMuted
	if active {
		bg = pal.tabActiveBg
		textCol = pal.text
	}

	item := ui.Row().Key(key).
		Style(
			s.Height(28),
			s.MinWidth(96),
			s.MaxWidth(200),
			s.Padding(0, 6, 0, 10),
			s.Gap(6),
			s.Align(s.Center),
			s.Radius(6),
			s.Background(bg),
			s.Cursor(s.CursorPointer),
		)
	if active {
		item.Style(s.BorderWidth(1), s.BorderColor(pal.hairline))
	} else {
		item.Style(s.Hover(s.Background(pal.tabHoverBg)))
	}
	hover := ui.NewSignal(false)
	item.OnHover(hover.Set)
	item.OnClick(func() { a.SelectTab(idx) })
	if t.path != "" {
		item.Tooltip(t.path)
	}

	item.Children(func() {
		if t.dirty() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.Background(pal.dirtyDot))
		}
		ui.Text(t.title()).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.SingleLine(true),
			s.FontSize(12.5),
			s.FontWeight(func() s.Weight {
				if active {
					return 500
				}
				return 400
			}()),
			s.TextColor(textCol),
		)

		closeBtn := ui.ButtonBase().Key(key+":close").
			Style(
				s.Width(18),
				s.Height(18),
				s.NoShrink(true),
				s.Radius(4),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(pal.rowHoverBg)),
				s.Opacity(func() float32 {
					if active || hover.Get() {
						return 1
					}
					return 0
				}),
			).Label("关闭标签页")
		closeBtn.OnClick(func() { a.CloseTab(idx) })
		closeBtn.Children(func() {
			ui.Icon(iconX).Style(s.FontSize(11), s.TextColor(pal.textMuted))
		})
	})
}

func (a *App) iconButton(key string, icon *ui.SVG, tip string, activeFn func() bool, pal chromePalette, onClick func()) {
	btn := ui.ButtonBase().Key(key).
		Style(
			s.Width(28),
			s.Height(28),
			s.NoShrink(true),
			s.Radius(6),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				if activeFn != nil && activeFn() {
					return pal.rowActiveBg
				}
				return s.Transparent
			}),
			s.Hover(s.Background(pal.rowHoverBg)),
		).Label(tip).Tooltip(tip)
	btn.OnClick(onClick)
	btn.Children(func() {
		ui.Icon(icon).Style(s.FontSize(14.5), s.TextColor(func() s.Color {
			if activeFn != nil && activeFn() {
				return pal.text
			}
			return pal.textMuted
		}))
	})
}

func (a *App) sidebarView(pal chromePalette) {
	panel := ui.Column().Key("mymd-sidebar").
		Style(
			s.Width(sidebarWidth),
			s.NoShrink(true),
			s.MinHeight(0),
			s.Background(pal.sidebarBg),
			s.BorderColor(pal.hairline),
			s.BorderWidth(0, 1, 0, 0),
		)
	panel.Children(func() {
		// Segmented switcher: 大纲 / 文件
		ui.Box().Style(s.Padding(10, 10, 8, 10)).Children(func() {
			ui.Row().Style(
				s.Height(28),
				s.Padding(2),
				s.Gap(2),
				s.Radius(7),
				s.Background(pal.segTrackBg),
			).Children(func() {
				a.segButton("seg-outline", "大纲", sidebarOutline, pal)
				a.segButton("seg-files", "文件", sidebarFiles, pal)
			})
		})

		scroll := ui.ScrollView().Key("sidebar-scroll").Style(s.Grow(1), s.MinHeight(0))
		scroll.Children(func() {
			ui.DynamicOn(a.watchState, func(uint64) {
				if a.sidebarTab == sidebarOutline {
					a.outlineListView(pal)
				} else {
					a.filesListView(pal)
				}
			})
		})
	})
}

func (a *App) segButton(key, label string, mode sidebarMode, pal chromePalette) {
	btn := ui.ButtonBase().Key(key).
		Style(
			s.Grow(1),
			s.Height(24),
			s.Radius(5),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Background(func() s.Color {
				a.watchState()
				if a.sidebarTab == mode {
					return pal.segThumbBg
				}
				return s.Transparent
			}),
		)
	btn.OnClick(func() {
		if a.sidebarTab != mode {
			a.sidebarTab = mode
			a.notifyChanged()
		}
	})
	btn.Children(func() {
		ui.Text(label).Style(
			s.FontSize(12),
			s.FontWeight(500),
			s.TextColor(func() s.Color {
				a.watchState()
				if a.sidebarTab == mode {
					return pal.text
				}
				return pal.textMuted
			}),
		)
	})
}

func (a *App) outlineListView(pal chromePalette) {
	t := a.activeTab()
	ui.Column().Style(s.Padding(4, 8, 16, 8), s.Gap(2)).Children(func() {
		if t == nil {
			return
		}
		headings := t.headings()
		if len(headings) == 0 {
			ui.Box().Style(s.Padding(16, 8)).Children(func() {
				ui.Text("暂无标题大纲").Style(s.FontSize(12), s.TextColor(pal.textFaint))
			})
			return
		}
		minLvl := 6
		for _, h := range headings {
			if h.level < minLvl {
				minLvl = h.level
			}
		}
		for i, h := range headings {
			hd := h
			indent := float32(hd.level-minLvl)*12 + 8
			row := ui.ButtonBase().Key("outline-"+strconv.Itoa(i)+"-"+hd.id).
				Style(
					s.Height(28),
					s.Padding(0, 8, 0, indent),
					s.Radius(6),
					s.Align(s.Center),
					s.Justify(s.Start),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(pal.rowHoverBg)),
				)
			row.OnClick(func() {
				if t.sourceMode {
					t.toggleSource()
					a.notifyChanged()
				}
				if t.ed != nil {
					t.ed.LocateBlock(hd.id, 0, true)
				}
			})
			row.Children(func() {
				weight := s.Weight(400)
				col := pal.textMuted
				if hd.level <= 2 {
					weight = 500
					col = pal.text
				}
				ui.Text(hd.text).Style(
					s.FontSize(12.5),
					s.FontWeight(weight),
					s.SingleLine(true),
					s.MinWidth(0),
					s.TextColor(col),
				)
			})
		}
	})
}

func (a *App) filesListView(pal chromePalette) {
	curPath := ""
	if t := a.activeTab(); t != nil {
		curPath = t.path
	}
	ui.Column().Style(s.Padding(4, 8, 16, 8), s.Gap(2)).Children(func() {
		if a.sibDir != "" && len(a.siblings) > 0 {
			ui.Box().Style(s.Padding(6, 8, 4, 8)).Children(func() {
				ui.Text(filepath.Base(a.sibDir)).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(pal.textFaint), s.SingleLine(true))
			})
			for i, p := range a.siblings {
				full := p
				active := curPath != "" && filepath.Clean(curPath) == filepath.Clean(full)
				a.fileRowView("sib-"+strconv.Itoa(i), full, active, pal)
			}
		}

		if len(a.recent) > 0 {
			ui.Box().Style(s.Padding(12, 8, 4, 8)).Children(func() {
				ui.Text("最近打开").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(pal.textFaint))
			})
			for i, p := range a.recent {
				full := p
				active := curPath != "" && filepath.Clean(curPath) == filepath.Clean(full)
				a.fileRowView("rec-"+strconv.Itoa(i), full, active, pal)
			}
		}

		if len(a.siblings) == 0 && len(a.recent) == 0 {
			ui.Box().Style(s.Padding(16, 8)).Children(func() {
				ui.Text("使用 ⌘O 打开任意 .md 文件").Style(s.FontSize(12), s.TextColor(pal.textFaint))
			})
		}
	})
}

func (a *App) fileRowView(key, fullPath string, active bool, pal chromePalette) {
	bg := s.Transparent
	col := pal.textMuted
	if active {
		bg = pal.rowActiveBg
		col = pal.text
	}
	row := ui.ButtonBase().Key(key).
		Style(
			s.Height(28),
			s.Padding(0, 8),
			s.Gap(7),
			s.Radius(6),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Background(bg),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(pal.rowHoverBg)),
		).Tooltip(fullPath)
	row.OnClick(func() {
		_, _ = a.OpenFile(fullPath)
	})
	row.Children(func() {
		ui.Icon(iconFileText).Style(s.FontSize(13), s.NoShrink(true), s.TextColor(pal.textFaint))
		ui.Text(filepath.Base(fullPath)).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.SingleLine(true),
			s.FontSize(12.5),
			s.TextColor(col),
		)
	})
}

func (a *App) editorPaneView(pal chromePalette, docTh *ui.Theme, pg editor.Page) {
	pane := ui.Column().Key("editor-pane").
		Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(pal.paperBg))
	paneSize := pane.Size()

	pane.Children(func() {
		type activeKey struct {
			id     uint64
			source bool
			zoom   float32
		}
		ui.DynamicOn(func() activeKey {
			a.watchState()
			t := a.activeTab()
			if t == nil {
				return activeKey{}
			}
			return activeKey{id: t.id, source: t.sourceMode, zoom: a.zoom}
		}, func(k activeKey) {
			t := a.activeTab()
			if t == nil || t.id != k.id {
				return
			}
			if t.sourceMode {
				a.sourceEditorView(t, pal, pg)
				return
			}
			w := paneSize.Peek().Width
			if w <= 0 {
				w = 860
			}
			editor.View(t.ed, editor.Options{
				Width:         w,
				Theme:         docTh,
				Page:          pg,
				Zoom:          a.zoom,
				ShowWordBadge: true,
				AutoSpace:     false,
				LoadImage: func(u string) editor.ImageResource {
					return t.loadImage(u)
				},
				LoadRawImage: func(u string) image.Image {
					return decodeRawLocalImage(t.path, u)
				},
				Attach: func() {
					a.handleAttachImage(t)
				},
				DropFiles: func(paths []string, at int) {
					a.handleDropFiles(t, paths, at)
				},
				PasteImage: func(png []byte) {
					a.handlePasteImage(t, png)
				},
				OpenLink: a.handleOpenLink,
				OnZoom: func(z float32) {
					a.zoom = z
					a.savePrefs()
					a.notifyChanged()
				},
				OnDocumentChange: func() {
					a.scheduleAutosave(t)
					a.notifyChanged()
				},
			})
		})
	})
}

func (a *App) sourceEditorView(t *Tab, pal chromePalette, pg editor.Page) {
	if t.sourceDraft == nil {
		t.sourceDraft = ui.NewSignal(t.sourceText)
	}
	draft := t.sourceDraft
	ui.Watch(draft.Get, func(val, _ string) {
		if val != t.sourceText {
			t.sourceText = val
			t.sourceDirty = true
			a.scheduleAutosave(t)
			a.notifyChanged()
		}
	})

	scroll := ui.ScrollView().Key(fmt.Sprintf("source-scroll-%d", t.id)).
		Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(pal.paperBg))
	scroll.Children(func() {
		ta := ui.TextAreaBase(draft).Key(fmt.Sprintf("source-ta-%d", t.id)).
			Style(
				s.Grow(1),
				s.MinHeight(500),
				s.Padding(28, 48, 80, 48),
				s.Font("monospace"),
				s.FontSize(14*a.zoom),
				s.LineHeight(1.65),
				s.TextColor(pg.CodeText),
				s.Background(s.Transparent),
				s.BorderWidth(0),
			).FocusRing(false).Label("Markdown 源码")
		ta.Focus()
	})
}

func (a *App) toastView(pal chromePalette) {
	ui.DynamicOn(func() string {
		a.watchState()
		return a.toastMsg
	}, func(msg string) {
		if msg == "" {
			return
		}
		ui.Box().Key("mymd-toast").
			Style(
				s.Position(s.Absolute),
				s.Right(18),
				s.Bottom(18),
				s.Padding(8, 14),
				s.Radius(8),
				s.Background(pal.toastBg),
				s.BorderWidth(1),
				s.BorderColor(pal.toastBorder),
			).
			Children(func() {
				ui.Text(msg).Style(s.FontSize(12.5), s.TextColor(pal.toastText))
			})
	})
}
