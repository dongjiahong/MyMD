package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMultiTabOpenSwitchClose(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "alpha.md")
	f2 := filepath.Join(dir, "beta.md")
	if err := os.WriteFile(f1, []byte("# Alpha\n\nHello **world**.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("# Beta\n\nSecond document.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a, err := New(Config{ConfigDir: filepath.Join(dir, "cfg")})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Tabs()) != 1 {
		t.Fatalf("expected 1 initial untitled tab, got %d", len(a.Tabs()))
	}

	// Opening f1 reuses the clean empty untitled tab.
	t1, err := a.OpenFile(f1)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Tabs()) != 1 || a.ActiveTab() != t1 {
		t.Fatalf("expected clean untitled tab to be reused; tabs=%d", len(a.Tabs()))
	}

	// Opening f2 adds a second tab and activates it.
	t2, err := a.OpenFile(f2)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Tabs()) != 2 || a.ActiveTab() != t2 || a.ActiveIndex() != 1 {
		t.Fatalf("expected 2 tabs with index 1 active; got len=%d idx=%d", len(a.Tabs()), a.ActiveIndex())
	}

	// Re-opening f1 focuses existing tab 0 instead of duplicating.
	got, err := a.OpenFile(f1)
	if err != nil {
		t.Fatal(err)
	}
	if got != t1 || len(a.Tabs()) != 2 || a.ActiveIndex() != 0 {
		t.Fatalf("expected existing tab 0 focused; len=%d idx=%d", len(a.Tabs()), a.ActiveIndex())
	}

	// StepTab cycles between tabs.
	a.StepTab(1)
	if a.ActiveIndex() != 1 {
		t.Fatalf("StepTab(1) expected idx 1, got %d", a.ActiveIndex())
	}
	a.StepTab(1)
	if a.ActiveIndex() != 0 {
		t.Fatalf("StepTab(1) wrap expected idx 0, got %d", a.ActiveIndex())
	}

	// Closing both tabs leaves one fresh untitled tab.
	a.CloseTab(1)
	if len(a.Tabs()) != 1 {
		t.Fatalf("expected 1 tab after close, got %d", len(a.Tabs()))
	}
	a.CloseTab(0)
	if len(a.Tabs()) != 1 || a.ActiveTab().path != "" {
		t.Fatalf("expected fresh untitled tab after closing last tab")
	}
}

func TestSourceModeAndSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.md")
	initial := "# 标题一\n\n## 数学公式\n\n$$E = mc^2$$\n\n```mermaid\ngraph LR\n  A --> B\n```\n"
	if err := os.WriteFile(file, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	a, err := New(Config{ConfigDir: filepath.Join(dir, "cfg")})
	if err != nil {
		t.Fatal(err)
	}
	tab, err := a.OpenFile(file)
	if err != nil {
		t.Fatal(err)
	}

	// Verify outline extraction.
	headings := tab.headings()
	if len(headings) != 2 || headings[0].text != "标题一" || headings[1].text != "数学公式" {
		t.Fatalf("unexpected headings: %+v", headings)
	}

	// Toggle to source mode, edit, save, and toggle back.
	a.ToggleSource()
	if !tab.sourceMode {
		t.Fatal("expected sourceMode=true")
	}
	tab.sourceText = tab.sourceText + "\n追加一行正文。\n"
	tab.sourceDirty = true
	if err := tab.save(); err != nil {
		t.Fatal(err)
	}

	saved, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), "追加一行正文。") {
		t.Fatalf("saved file missing edited content: %q", string(saved))
	}

	a.ToggleSource()
	if tab.sourceMode {
		t.Fatal("expected sourceMode=false after toggling back")
	}
	if !strings.Contains(tab.currentMarkdown(), "追加一行正文。") {
		t.Fatalf("WYSIWYG document missing edited content after switching back")
	}
}

func TestVectorPDFExport(t *testing.T) {
	dir := t.TempDir()
	mdFile := filepath.Join(dir, "demo.md")
	pdfFile := filepath.Join(dir, "demo.pdf")
	content := "# MyMD 导出测试\n\n正文内容包含行内公式 $a^2 + b^2 = c^2$。\n\n```go\npackage main\nfunc main() {}\n```\n"
	if err := os.WriteFile(mdFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	a, err := New(Config{ConfigDir: filepath.Join(dir, "cfg")})
	if err != nil {
		t.Fatal(err)
	}
	tab, err := a.OpenFile(mdFile)
	if err != nil {
		t.Fatal(err)
	}

	pages, err := ExportPDFSync(tab, pdfFile)
	if err != nil {
		t.Fatalf("ExportPDFSync failed: %v", err)
	}
	if pages < 1 {
		t.Fatalf("expected >=1 PDF page, got %d", pages)
	}
	data, err := os.ReadFile(pdfFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatalf("output is not a valid PDF header")
	}
}

func TestHeadlessViewRender(t *testing.T) {
	dir := t.TempDir()
	a, err := New(Config{ConfigDir: filepath.Join(dir, "cfg")})
	if err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(func() { a.View() }, 1000, 700)
	defer tester.Close()
	tester.Frame()
}
