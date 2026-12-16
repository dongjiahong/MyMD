package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	model "mymd/internal/document"
	"mymd/internal/fsutil"
	"mymd/internal/i18n"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

const Version = "0.1.0"

// Config holds runtime directory settings for MyMD.
type Config struct {
	ConfigDir string
}

// DefaultConfig returns the standard macOS/desktop config folder for MyMD.
func DefaultConfig() (Config, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return Config{}, err
	}
	return Config{ConfigDir: filepath.Join(cfgDir, "MyMD")}, nil
}

type sidebarMode uint8

const (
	sidebarOutline sidebarMode = iota
	sidebarFiles
)

type persistedPrefs struct {
	Recent      []string `json:"recent,omitempty"`
	SidebarOpen bool     `json:"sidebar_open"`
	DarkMode    *bool    `json:"dark_mode,omitempty"`
	Zoom        float32  `json:"zoom,omitempty"`
}

// App is the lightweight multi-tab Markdown editor state.
type App struct {
	cfg    Config
	win    *mygo.Window
	mainCx *ui.Context

	tabs      []*Tab
	activeIdx int
	nextTabID uint64

	sidebarOpen bool
	sidebarTab  sidebarMode
	darkMode    *bool // nil = follow system theme
	zoom        float32

	recent   []string
	siblings []string
	sibDir   string

	pdfJob   *pdfJob
	quitting bool

	toastMsg  string
	toastSeq  uint64
	rev       *ui.Signal[uint64]
	autosaveC func()
}

// New creates an App instance with one empty untitled tab ready to write.
func New(cfg Config) (*App, error) {
	i18n.SetLanguage("zh-Hans")
	a := &App{
		cfg:         cfg,
		sidebarOpen: true,
		sidebarTab:  sidebarOutline,
		zoom:        1.0,
		rev:         ui.NewSignal(uint64(1)),
	}
	a.loadPrefs()
	a.NewTab()
	return a, nil
}

func (a *App) watchState() uint64 {
	return a.rev.Get()
}

func (a *App) notifyChanged() {
	a.rev.Set(a.rev.Peek() + 1)
}

func (a *App) activeTab() *Tab {
	if a.activeIdx < 0 || a.activeIdx >= len(a.tabs) {
		return nil
	}
	return a.tabs[a.activeIdx]
}

// Tabs returns the currently open tabs (used by UI and tests).
func (a *App) Tabs() []*Tab { return a.tabs }

// ActiveTab returns the currently active tab.
func (a *App) ActiveTab() *Tab { return a.activeTab() }

// ActiveIndex returns the active tab index.
func (a *App) ActiveIndex() int { return a.activeIdx }

// NewTab opens a fresh empty Markdown tab and focuses it.
func (a *App) NewTab() *Tab {
	a.nextTabID++
	t := newTab(a.nextTabID, "", "")
	a.tabs = append(a.tabs, t)
	a.activeIdx = len(a.tabs) - 1
	a.refreshSiblings()
	a.notifyChanged()
	if t.ed != nil {
		t.ed.Focus()
	}
	return t
}

// OpenFile opens a local Markdown file in a new tab (or switches to it if already open).
func (a *App) OpenFile(filePath string) (*Tab, error) {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		abs = filepath.Clean(filePath)
	}
	for i, t := range a.tabs {
		if t.path != "" && filepath.Clean(t.path) == abs {
			a.SelectTab(i)
			return t, nil
		}
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		a.toast("打开文件失败：%v", err)
		return nil, err
	}
	content := string(data)
	// Reuse the single clean untitled tab if it's the only tab and completely empty.
	if len(a.tabs) == 1 && a.tabs[0].path == "" && !a.tabs[0].dirty() && strings.TrimSpace(a.tabs[0].committedMarkdown()) == "" {
		a.tabs[0].close()
		a.nextTabID++
		t := newTab(a.nextTabID, abs, content)
		a.tabs[0] = t
		a.activeIdx = 0
		a.addRecent(abs)
		a.refreshSiblings()
		a.notifyChanged()
		if a.win != nil {
			_ = mygo.App.AddRecentDocument(abs)
		}
		return t, nil
	}
	a.nextTabID++
	t := newTab(a.nextTabID, abs, content)
	a.tabs = append(a.tabs, t)
	a.activeIdx = len(a.tabs) - 1
	a.addRecent(abs)
	a.refreshSiblings()
	a.notifyChanged()
	if a.win != nil {
		_ = mygo.App.AddRecentDocument(abs)
	}
	return t, nil
}

// SelectTab switches to tab index i.
func (a *App) SelectTab(i int) {
	if i < 0 || i >= len(a.tabs) || i == a.activeIdx {
		return
	}
	a.activeIdx = i
	a.refreshSiblings()
	a.notifyChanged()
}

// StepTab switches to the next (+1) or previous (-1) tab cyclically.
func (a *App) StepTab(delta int) {
	if len(a.tabs) <= 1 {
		return
	}
	n := len(a.tabs)
	a.SelectTab((a.activeIdx + delta%n + n) % n)
}

// CloseTab closes tab at index i. If dirty and GUI window is active, asks to save first.
func (a *App) CloseTab(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	t := a.tabs[i]
	if t.dirty() && a.win != nil {
		a.confirmCloseTab(i)
		return
	}
	a.closeTabNow(i)
}

func (a *App) closeTabNow(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	a.tabs[i].close()
	a.tabs = slices.Delete(a.tabs, i, i+1)
	if len(a.tabs) == 0 {
		a.NewTab()
		return
	}
	if a.activeIdx >= len(a.tabs) {
		a.activeIdx = len(a.tabs) - 1
	} else if i < a.activeIdx {
		a.activeIdx--
	}
	a.refreshSiblings()
	a.notifyChanged()
}

func (a *App) confirmCloseTab(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	t := a.tabs[i]
	title := t.title()
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             a.win,
			Type:               mygo.MessageWarning,
			Title:              "未保存的更改",
			Message:            fmt.Sprintf("是否保存对「%s」的更改？", title),
			Detail:             "如果不保存，最近的修改将会丢失。",
			Buttons:            []string{"保存", "不保存", "取消"},
			DefaultButton:      0,
			CancelButton:       2,
			DestructiveButtons: []int{1},
		})
		if err != nil || res.Button == 2 {
			return
		}
		a.win.Update(func() {
			idx := slices.Index(a.tabs, t)
			if idx < 0 {
				return
			}
			if res.Button == 1 {
				a.closeTabNow(idx)
				return
			}
			if t.path != "" {
				if err := t.save(); err != nil {
					a.toast("保存失败：%v", err)
					return
				}
				a.closeTabNow(idx)
				return
			}
			a.promptSaveAsAndThen(t, func() {
				if curIdx := slices.Index(a.tabs, t); curIdx >= 0 {
					a.closeTabNow(curIdx)
				}
			})
		})
	}()
}

// SaveActive saves the active tab (prompting Save As if untitled).
func (a *App) SaveActive() {
	t := a.activeTab()
	if t == nil {
		return
	}
	if t.path == "" {
		a.promptSaveAsAndThen(t, nil)
		return
	}
	if err := t.save(); err != nil {
		a.toast("保存失败：%v", err)
		return
	}
	a.toast("已保存 %s", t.title())
	a.notifyChanged()
}

// SaveActiveAs always opens a Save As dialog for the active tab.
func (a *App) SaveActiveAs() {
	t := a.activeTab()
	if t == nil {
		return
	}
	a.promptSaveAsAndThen(t, nil)
}

func (a *App) promptSaveAsAndThen(t *Tab, then func()) {
	if a.win == nil {
		return
	}
	def := t.title()
	if !strings.HasSuffix(strings.ToLower(def), ".md") {
		def += ".md"
	}
	if t.path != "" {
		def = t.path
	}
	go func() {
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.win,
			Title:       "保存 Markdown 文件",
			DefaultPath: def,
			Filters: []mygo.FileFilter{
				{Name: "Markdown", Extensions: []string{"md", "markdown", "mdx"}},
			},
		})
		if err != nil || dest == "" {
			return
		}
		if filepath.Ext(dest) == "" {
			dest += ".md"
		}
		a.win.Update(func() {
			if err := t.saveAs(dest); err != nil {
				a.toast("保存失败：%v", err)
				return
			}
			a.addRecent(dest)
			a.refreshSiblings()
			a.toast("已保存 %s", filepath.Base(dest))
			a.notifyChanged()
			if then != nil {
				then()
			}
		})
	}()
}

// PromptOpenFile opens the native file picker to open one or more Markdown files.
func (a *App) PromptOpenFile() {
	if a.win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   a.win,
			Title:    "打开 Markdown 文件",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "Markdown", Extensions: []string{"md", "markdown", "mdx", "txt"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.win.Update(func() {
			for _, p := range paths {
				_, _ = a.OpenFile(p)
			}
		})
	}()
}

// ToggleSource switches the active tab between WYSIWYG and Markdown source mode.
func (a *App) ToggleSource() {
	t := a.activeTab()
	if t == nil {
		return
	}
	t.toggleSource()
	a.notifyChanged()
}

// ToggleSidebar shows or hides the left sidebar.
func (a *App) ToggleSidebar() {
	a.sidebarOpen = !a.sidebarOpen
	a.savePrefs()
	a.notifyChanged()
}

// ToggleDarkMode cycles light/dark appearance explicitly.
func (a *App) ToggleDarkMode(systemDark bool) {
	next := !a.isDark(systemDark)
	a.darkMode = &next
	a.savePrefs()
	a.notifyChanged()
}

func (a *App) isDark(systemDark bool) bool {
	if a.darkMode != nil {
		return *a.darkMode
	}
	return systemDark
}

func (a *App) adjustZoom(delta float32) {
	next := a.zoom + delta
	if next < 0.6 {
		next = 0.6
	}
	if next > 2.0 {
		next = 2.0
	}
	a.zoom = next
	a.savePrefs()
	a.notifyChanged()
}

func (a *App) resetZoom() {
	a.zoom = 1.0
	a.savePrefs()
	a.notifyChanged()
}

func (a *App) scheduleAutosave(t *Tab) {
	if t == nil || t.path == "" || a.mainCx == nil {
		return
	}
	if !t.sourceMode && t.ed != nil && t.ed.Composing() {
		return
	}
	if a.autosaveC != nil {
		a.autosaveC()
		a.autosaveC = nil
	}
	t.autosaveDue = time.Now().Add(1500 * time.Millisecond)
	a.autosaveC = a.mainCx.After(1500*time.Millisecond, func() {
		a.autosaveC = nil
		if t.path != "" && t.dirty() && (t.sourceMode || t.ed == nil || !t.ed.Composing()) {
			if err := t.save(); err == nil {
				a.notifyChanged()
			}
		}
	})
}

func (a *App) toast(format string, args ...any) {
	a.toastMsg = fmt.Sprintf(format, args...)
	a.toastSeq++
	seq := a.toastSeq
	a.notifyChanged()
	if a.mainCx != nil {
		a.mainCx.After(2600*time.Millisecond, func() {
			if a.toastSeq == seq {
				a.toastMsg = ""
				a.notifyChanged()
			}
		})
	}
}

func (a *App) handleDropFiles(tab *Tab, paths []string, at int) {
	for _, p := range paths {
		if isMarkdownExt(p) {
			_, _ = a.OpenFile(p)
			continue
		}
		if isImageExt(p) && tab != nil && tab.ed != nil {
			url, err := saveImageAsset(tab.path, p, nil)
			if err != nil {
				a.toast("插入图片失败：%v", err)
				continue
			}
			a.insertImageBlock(tab, url, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))
		}
	}
}

func (a *App) handlePasteImage(tab *Tab, pngData []byte) {
	if tab == nil || tab.ed == nil || len(pngData) == 0 {
		return
	}
	url, err := saveImageAsset(tab.path, "", pngData)
	if err != nil {
		a.toast("粘贴图片失败：%v", err)
		return
	}
	a.insertImageBlock(tab, url, "image")
}

func (a *App) insertImageBlock(tab *Tab, url, alt string) {
	img := model.NewBlock("image", alt)
	img.URL = url
	tab.ed.Engine.Insert(img)
	tab.ed.Focus()
	a.scheduleAutosave(tab)
	a.notifyChanged()
}

func (a *App) handleAttachImage(tab *Tab) {
	if a.win == nil || tab == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   a.win,
			Title:    "插入图片",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "图片", Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "svg"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.win.Update(func() {
			a.handleDropFiles(tab, paths, -1)
		})
	}()
}

func (a *App) handleOpenLink(raw string) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return
	}
	low := strings.ToLower(u)
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "mailto:") {
		_ = mygo.Shell.OpenExternal(u)
		return
	}
	// Resolve relative .md links against the current tab's directory.
	if tab := a.activeTab(); tab != nil && tab.path != "" {
		target := filepath.Clean(filepath.Join(filepath.Dir(tab.path), filepath.FromSlash(u)))
		if isMarkdownExt(target) {
			if _, err := os.Stat(target); err == nil {
				_, _ = a.OpenFile(target)
				return
			}
		}
		_ = mygo.Shell.OpenPath(target)
	}
}

func (a *App) refreshSiblings() {
	t := a.activeTab()
	if t == nil || t.path == "" {
		a.sibDir = ""
		a.siblings = nil
		return
	}
	dir := filepath.Dir(t.path)
	a.sibDir = dir
	entries, err := os.ReadDir(dir)
	if err != nil {
		a.siblings = nil
		return
	}
	var list []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if isMarkdownExt(e.Name()) {
			list = append(list, filepath.Join(dir, e.Name()))
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(filepath.Base(list[i])) < strings.ToLower(filepath.Base(list[j]))
	})
	a.siblings = list
}

func (a *App) addRecent(p string) {
	p = filepath.Clean(p)
	out := make([]string, 0, 12)
	out = append(out, p)
	for _, r := range a.recent {
		if filepath.Clean(r) != p && len(out) < 12 {
			out = append(out, r)
		}
	}
	a.recent = out
	a.savePrefs()
}

func (a *App) prefsPath() string {
	if a.cfg.ConfigDir == "" {
		return ""
	}
	return filepath.Join(a.cfg.ConfigDir, "prefs.json")
}

func (a *App) loadPrefs() {
	p := a.prefsPath()
	if p == "" {
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var st persistedPrefs
	if err := json.Unmarshal(data, &st); err != nil {
		return
	}
	a.recent = st.Recent
	a.sidebarOpen = st.SidebarOpen
	a.darkMode = st.DarkMode
	if st.Zoom >= 0.6 && st.Zoom <= 2.0 {
		a.zoom = st.Zoom
	}
}

func (a *App) savePrefs() {
	p := a.prefsPath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	st := persistedPrefs{
		Recent:      a.recent,
		SidebarOpen: a.sidebarOpen,
		DarkMode:    a.darkMode,
		Zoom:        a.zoom,
	}
	if data, err := json.MarshalIndent(st, "", "  "); err == nil {
		_ = fsutil.WriteFileAtomic(p, data, 0o644)
	}
}

func parseCLIFileArgs(args []string, wd string) []string {
	var files []string
	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		p := arg
		if !filepath.IsAbs(p) && wd != "" {
			p = filepath.Join(wd, p)
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			files = append(files, p)
		}
	}
	return files
}

// Run starts the native macOS desktop window and event loop.
func (a *App) Run() error {
	if a.cfg.ConfigDir != "" {
		mygo.App.SetPath(mygo.PathUserData, a.cfg.ConfigDir)
		mygo.App.SetPath(mygo.PathLogs, a.cfg.ConfigDir)
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}

	var pending []string
	wd, _ := os.Getwd()
	pending = append(pending, parseCLIFileArgs(os.Args[1:], wd)...)

	openPath := func(file string) {
		if _, err := a.OpenFile(file); err == nil && a.win != nil {
			a.win.Show()
			a.win.Focus()
		}
	}

	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitting = true
		for _, t := range a.tabs {
			if t.path != "" && t.dirty() {
				_ = t.save()
			}
		}
	})
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})
	if runtime.GOOS == "darwin" {
		mygo.App.OnActivate(func(hasVisibleWindows bool) {
			if !hasVisibleWindows && a.win != nil {
				a.win.Show()
				a.win.Focus()
			}
		})
	}
	mygo.App.OnOpenFile(func(file string) {
		if a.win == nil {
			pending = append(pending, file)
			return
		}
		a.win.Update(func() { openPath(file) })
	})
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		files := parseCLIFileArgs(args, workingDir)
		if a.win == nil {
			pending = append(pending, files...)
			return
		}
		a.win.Update(func() {
			for _, f := range files {
				openPath(f)
			}
			if a.win != nil {
				a.win.Show()
				a.win.Focus()
			}
		})
	})

	mygo.App.WhenReady(func() {
		mygo.App.SetMenu(a.buildMenu())
		opts := mygo.WindowOptions{
			Title:                "MyMD",
			Width:                1120,
			Height:               760,
			MinWidth:             640,
			MinHeight:            420,
			StateKey:             "main",
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 14, Y: 13},
			Content:              ui.View(a.View),
		}
		a.win = mygo.NewWindow(opts)
		a.win.OnClose(func(ev *mygo.CloseEvent) {
			for _, t := range a.tabs {
				if t.path != "" && t.dirty() {
					_ = t.save()
				}
			}
			if runtime.GOOS == "darwin" && !a.quitting {
				ev.PreventDefault()
				a.win.Hide()
			}
		})
		if len(pending) > 0 {
			files := pending
			pending = nil
			a.win.Update(func() {
				for _, f := range files {
					openPath(f)
				}
			})
		}
	})
	return mygo.App.Run()
}

func (a *App) buildMenu() *mygo.Menu {
	fileItems := []*mygo.MenuItem{
		{Label: "新建标签页", Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.NewTab() })
			}
		}},
		{Label: "打开文件…", Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.PromptOpenFile() })
			}
		}},
		mygo.Separator(),
		{Label: "保存", Accelerator: "CmdOrCtrl+S", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.SaveActive() })
			}
		}},
		{Label: "另存为…", Accelerator: "CmdOrCtrl+Shift+S", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.SaveActiveAs() })
			}
		}},
		mygo.Separator(),
		{Label: "导出矢量 PDF…", Accelerator: "CmdOrCtrl+Shift+E", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.promptExportPDF() })
			}
		}},
		mygo.Separator(),
		{Label: "关闭标签页", Accelerator: "CmdOrCtrl+W", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.CloseTab(a.activeIdx) })
			}
		}},
	}
	if runtime.GOOS != "darwin" {
		fileItems = append(fileItems, mygo.Separator(), &mygo.MenuItem{Role: mygo.RoleQuit})
	}

	viewItems := []*mygo.MenuItem{
		{Label: "切换侧边栏", Accelerator: "CmdOrCtrl+\\", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.ToggleSidebar() })
			}
		}},
		{Label: "切换源码模式", Accelerator: "CmdOrCtrl+Shift+M", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() { a.ToggleSource() })
			}
		}},
		mygo.Separator(),
		{Label: "切换深浅外观", Accelerator: "CmdOrCtrl+Shift+D", Click: func(*mygo.MenuItem, *mygo.Window) {
			if a.win != nil {
				a.win.Update(func() {
					sysDark := a.mainCx != nil && a.mainCx.Theme().Dark
					a.ToggleDarkMode(sysDark)
				})
			}
		}},
		mygo.Separator(),
		{Role: mygo.RoleToggleFullScreen},
	}

	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Role: mygo.RoleFileMenu, Submenu: fileItems},
		{Role: mygo.RoleEditMenu},
		{
			Role: mygo.RoleFormatMenu,
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleBold},
				{Role: mygo.RoleItalic},
				{Role: mygo.RoleUnderline},
				{Role: mygo.RoleStrikethrough},
			},
		},
		{Role: mygo.RoleViewMenu, Submenu: viewItems},
		{
			Role: mygo.RoleWindow,
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleMinimize},
				{Role: mygo.RoleZoom},
				mygo.Separator(),
				{Role: mygo.RoleFront},
			},
		},
	})
}
