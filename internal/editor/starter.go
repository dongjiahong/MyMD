package editor

// The starter: while a document is blank, a restrained 2-column command grid
// sits quietly below the caret so a new page feels intentional without visual
// clutter. Typing anything dismisses it immediately.

import (
	"mymd/internal/document"
	"mymd/internal/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type starterSpec struct {
	kind string
	hint string
}

// starterSpecs are the curated core Markdown blocks shown on a blank page,
// ordered in 2-column pairs.
var starterSpecs = []starterSpec{
	{kind: "code", hint: "```"},
	{kind: "table", hint: "| |"},
	{kind: "task", hint: "- [ ]"},
	{kind: "math", hint: "$$"},
	{kind: "mermaid-flow", hint: "mermaid"},
	{kind: "image", hint: "![]"},
}

type starterEntry struct {
	item insertion
	hint string
}

// Blank reports whether nothing is written but the title: the document is
// an optional level 1 heading and at most one empty paragraph.
func (e *Editor) Blank() bool {
	blocks := e.Doc.Blocks
	if e.Doc.HasPageTitle() {
		blocks = blocks[1:]
	}
	switch len(blocks) {
	case 0:
		return true
	case 1:
		b := blocks[0]
		return b.Kind == "paragraph" && b.Text() == "" && len(b.Children) == 0
	}
	return false
}

// starterEntries are the starter's blocks the host supports.
func (e *Editor) starterEntries() []starterEntry {
	var out []starterEntry
	for _, spec := range starterSpecs {
		if spec.kind == "image" && e.attach == nil {
			continue
		}
		for _, it := range insertions {
			if it.kind == spec.kind {
				out = append(out, starterEntry{item: it, hint: spec.hint})
				break
			}
		}
	}
	return out
}

// start begins the body with item: in the empty paragraph below the title,
// made first when there is none, as one step of the history.
func (e *Editor) start(item insertion) {
	e.insertItemAfter(func() {
		blocks := e.Engine.Doc.Blocks
		last := blocks[len(blocks)-1]
		if len(blocks) == 1 && e.Engine.Doc.HasPageTitle() {
			last = document.NewBlock("paragraph", "")
			e.Engine.InsertAt(len(blocks), last)
		}
		e.Engine.FocusBlock(last.ID)
	}, item)
}

// starter draws a refined, monochrome 2-column command grid below the blank
// document, in the surface's coordinates.
func (e *Editor) starter() {
	if !e.Blank() || e.mark != nil || e.slashOpen {
		return
	}

	entries := e.starterEntries()
	if len(entries) == 0 {
		return
	}

	top := e.contentEnd + 28
	width := min(e.bodyWidth(), float32(520))

	ui.Column().Key("starter").Style(
		s.Position(s.Absolute),
		s.Left(e.padding),
		s.Top(top),
		s.Width(width),
		s.Gap(16),
	).Children(func() {
		// Subtle 1px editorial hairline separating the writing area from quick commands.
		ui.Box().Style(s.Height(1), s.Background(e.page.Rule))

		// Quiet section header.
		ui.Text(i18n.T("快速插入")).Style(
			s.FontSize(11.5),
			s.FontWeight(500),
			s.TextColor(e.page.Placeholder),
		)

		// Borderless 2-column command grid with monochrome icons and faint Markdown syntax hints.
		ui.Column().Style(s.Gap(4)).Children(func() {
			for i := 0; i < len(entries); i += 2 {
				ui.Row().Key(i).Style(s.Gap(16)).Children(func() {
					e.starterRow(entries[i])
					if i+1 < len(entries) {
						e.starterRow(entries[i+1])
					} else {
						ui.Box().Style(s.Grow(1), s.MinWidth(0))
					}
				})
			}
		})

		// Minimal single-line keyboard/drag legend.
		hint := i18n.T("/ 插入命令  ·  ⌘O 打开文件")
		if e.dropFiles != nil {
			hint += i18n.T("  ·  拖入图片或 .md")
		}
		ui.Text(hint).Style(
			s.FontSize(12),
			s.TextColor(e.page.Placeholder),
			s.Padding(4, 0, 0, 0),
		)
	})
}

func (e *Editor) starterRow(en starterEntry) {
	it := en.item
	row := ui.ButtonBase().Key("starter:"+it.kind).Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(36),
		s.Padding(0, 10, 0, 10),
		s.Radius(8),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(e.page.Hover)),
	).Label(i18n.T("插入") + it.label())
	row.Children(func() {
		ui.Row().Style(s.Grow(1), s.Gap(10), s.Align(s.Center), s.MinWidth(0)).Children(func() {
			ui.Icon(it.icon).Style(s.FontSize(15), s.TextColor(e.page.Caption), s.NoShrink(true))
			ui.Text(it.label()).Style(
				s.FontSize(13.5),
				s.TextColor(s.Palette.Text),
				s.Grow(1),
				s.MinWidth(0),
				s.NoWrap(true),
			)
			if en.hint != "" {
				ui.Text(en.hint).Style(
					s.FontSize(11.5),
					s.TextColor(e.page.Placeholder),
					s.NoWrap(true),
					s.NoShrink(true),
				)
			}
		})
	})
	row.OnClick(func() {
		e.start(it)
	})
}
