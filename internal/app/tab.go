package app

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	model "mymd/internal/document"
	"mymd/internal/editor"
	"mymd/internal/fsutil"
	"github.com/egoist/mygo/ui"
)

type outlineHeading struct {
	id    string
	level int
	text  string
}

// Tab represents one open Markdown document in the multi-tab strip.
type Tab struct {
	id          uint64
	path        string // empty for an unsaved untitled document
	ed          *editor.Editor
	diskText    string
	savedVer    uint64
	lineEnding  editor.LineEnding
	sourceMode  bool
	sourceText  string
	sourceDraft *ui.Signal[string]
	sourceDirty bool
	autosaveDue time.Time
	imgCache    map[string]editor.ImageResource
}

func newTab(id uint64, filePath, content string) *Tab {
	le := editor.DetectLineEnding(content)
	doc := editor.ImportMarkdown(content)
	if len(doc.Blocks) == 0 {
		doc.Blocks = []*model.Block{model.NewBlock("paragraph", "")}
	}
	ed := editor.FromOwnedDocument(doc)
	t := &Tab{
		id:         id,
		path:       filePath,
		ed:         ed,
		diskText:   content,
		savedVer:   ed.Version(),
		lineEnding: le,
		imgCache:   make(map[string]editor.ImageResource),
	}
	return t
}

func (t *Tab) title() string {
	if t.path != "" {
		return filepath.Base(t.path)
	}
	if t.ed != nil && t.ed.Doc != nil {
		for _, b := range t.ed.Doc.Blocks {
			if b.Kind == "heading" {
				if s := strings.TrimSpace(b.VisibleText()); s != "" {
					if r := []rune(s); len(r) > 28 {
						return string(r[:28]) + "…"
					}
					return s
				}
			}
		}
	}
	return "未命名.md"
}

func (t *Tab) stem() string {
	name := t.title()
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func (t *Tab) dirty() bool {
	if t.sourceMode {
		return t.sourceDirty || t.sourceText != t.diskText
	}
	if t.ed == nil {
		return false
	}
	if t.path == "" {
		// Untitled empty document is not dirty.
		if t.ed.Version() == t.savedVer {
			return false
		}
		return strings.TrimSpace(t.committedMarkdown()) != ""
	}
	return t.ed.Version() != t.savedVer
}

// committedMarkdown returns the serialized Markdown of the committed document
// without mutating active IME composition state (safe to call during UI render).
func (t *Tab) committedMarkdown() string {
	if t.sourceMode {
		return editor.NormalizeLineEndings(t.sourceText, t.lineEnding)
	}
	if t.ed == nil {
		return ""
	}
	return editor.ExportMarkdownWithLineEnding(t.ed.Committed(), t.lineEnding)
}

func (t *Tab) currentMarkdown() string {
	if t.sourceMode {
		return editor.NormalizeLineEndings(t.sourceText, t.lineEnding)
	}
	if t.ed == nil {
		return ""
	}
	t.ed.UnmarkText()
	return editor.ExportMarkdownWithLineEnding(t.ed.Committed(), t.lineEnding)
}

func (t *Tab) toggleSource() {
	if t.ed == nil {
		return
	}
	if !t.sourceMode {
		t.ed.UnmarkText()
		md := editor.ExportMarkdownWithLineEnding(t.ed.Committed(), "\n")
		t.sourceText = md
		t.sourceDraft = ui.NewSignal(md)
		t.sourceDirty = t.ed.Version() != t.savedVer
		t.sourceMode = true
		return
	}
	// Switching back from source mode to WYSIWYG.
	text := t.sourceText
	normalized := editor.NormalizeLineEndings(text, t.lineEnding)
	nextDoc := editor.ImportMarkdown(normalized)
	if len(nextDoc.Blocks) == 0 {
		nextDoc.Blocks = []*model.Block{model.NewBlock("paragraph", "")}
	}
	wasDirty := normalized != t.diskText
	t.ed.Engine.ReplaceDocument(nextDoc)
	if !wasDirty {
		t.savedVer = t.ed.Version()
	}
	t.sourceMode = false
	t.sourceDirty = false
	t.sourceDraft = nil
}

func (t *Tab) save() error {
	if t.path == "" {
		return os.ErrNotExist
	}
	return t.saveAs(t.path)
}

func (t *Tab) saveAs(target string) error {
	md := t.currentMarkdown()
	if err := fsutil.WriteFileAtomic(target, []byte(md), 0o644); err != nil {
		return err
	}
	t.path = target
	t.diskText = md
	if t.sourceMode {
		t.sourceDirty = false
	} else if t.ed != nil {
		t.savedVer = t.ed.Version()
	}
	t.autosaveDue = time.Time{}
	clear(t.imgCache)
	return nil
}

func (t *Tab) headings() []outlineHeading {
	if t.ed == nil || t.ed.Doc == nil {
		return nil
	}
	var out []outlineHeading
	for _, b := range t.ed.Doc.Blocks {
		if b.Kind == "heading" {
			text := strings.TrimSpace(b.VisibleText())
			if text == "" {
				continue
			}
			lvl := b.Level
			if lvl < 1 {
				lvl = 1
			}
			if lvl > 6 {
				lvl = 6
			}
			out = append(out, outlineHeading{id: b.ID, level: lvl, text: text})
		}
	}
	return out
}

func (t *Tab) loadImage(rawURL string) editor.ImageResource {
	if res, ok := t.imgCache[rawURL]; ok {
		return res
	}
	res := decodeLocalImage(t.path, rawURL)
	if t.imgCache == nil {
		t.imgCache = make(map[string]editor.ImageResource)
	}
	t.imgCache[rawURL] = res
	return res
}

func (t *Tab) close() {
	if t.ed != nil {
		t.ed.ClearImages()
	}
	clear(t.imgCache)
}
