package app

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"time"

	"mymd/internal/editor"
	"mymd/internal/pdf"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	pdfPaperWidth  = 794
	pdfPaperHeight = 1123
	pdfPaperMargin = 60
)

type pdfJob struct {
	tab       *Tab
	title     string
	destPath  string
	ed        *editor.Editor
	opts      editor.Options
	tops      []float32
	file      *os.File
	writer    *pdf.Writer
	page      int
	open      bool
	busy      bool
	cancelled bool
}

func (a *App) promptExportPDF() {
	tab := a.activeTab()
	if tab == nil || a.pdfJob != nil {
		return
	}
	defaultName := tab.stem() + ".pdf"
	defaultPath := defaultName
	if tab.path != "" {
		defaultPath = filepath.Join(filepath.Dir(tab.path), defaultName)
	}
	if a.win == nil {
		return
	}
	go func() {
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.win,
			Title:       "导出矢量 PDF",
			DefaultPath: defaultPath,
			Filters: []mygo.FileFilter{
				{Name: "PDF 文档", Extensions: []string{"pdf"}},
			},
		})
		if err != nil || dest == "" {
			return
		}
		if filepath.Ext(dest) == "" {
			dest += ".pdf"
		}
		a.win.Update(func() {
			a.startExportPDF(tab, dest)
		})
	}()
}

// ExportPDFTo exports the active tab (or given tab) to destPath synchronously
// when running headless, or asynchronously with progress modal when in GUI.
func (a *App) startExportPDF(tab *Tab, destPath string) error {
	if tab == nil || a.pdfJob != nil {
		return nil
	}
	if tab.sourceMode {
		// Sync source edits into a fresh document snapshot for PDF export.
		md := tab.currentMarkdown()
		doc := editor.ImportMarkdown(md)
		return a.beginPDFJob(tab, editor.FromOwnedDocument(doc), destPath)
	}
	tab.ed.UnmarkText()
	return a.beginPDFJob(tab, editor.FromDocument(tab.ed.Committed()), destPath)
}

func (a *App) beginPDFJob(tab *Tab, ed *editor.Editor, destPath string) error {
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.toast("导出 PDF 失败：%v", err)
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mymd-export-*.pdf")
	if err != nil {
		a.toast("导出 PDF 失败：%v", err)
		return err
	}
	w := pdf.NewWriter(tmp, tab.stem())
	editor.RegisterMathPDFFonts(w)
	a.pdfJob = &pdfJob{
		tab:      tab,
		title:    tab.title(),
		destPath: destPath,
		ed:       ed,
		file:     tmp,
		writer:   w,
		open:     true,
	}
	a.notifyChanged()
	return nil
}

// ExportPDFSync exports tab to destPath synchronously (used in tests and CLI).
func ExportPDFSync(tab *Tab, destPath string) (int, error) {
	if tab == nil {
		return 0, fmt.Errorf("no document")
	}
	md := tab.currentMarkdown()
	ed := editor.FromOwnedDocument(editor.ImportMarkdown(md))
	f, err := os.Create(destPath)
	if err != nil {
		return 0, err
	}
	w := pdf.NewWriter(f, tab.stem())
	editor.RegisterMathPDFFonts(w)
	opts := editor.Options{
		Width:        pdfPaperWidth,
		Theme:        documentTheme(false),
		Page:         pageStyle(false),
		LoadImage:    func(u string) editor.ImageResource { return decodeLocalImage(tab.path, u) },
		LoadRawImage: func(u string) image.Image { return decodeRawLocalImage(tab.path, u) },
	}
	var tops []float32
	ui.Render(func() {
		tops = ed.Paginate(opts, pdfPaperHeight-2*pdfPaperMargin)
	}, 1, 1, 1)
	w.ReservePages(len(tops))
	w.SetOutlines(ed.ExportOutlines(tops, pdfPaperHeight, pdfPaperMargin, pdf.A4Height))
	body := float32(pdfPaperHeight - 2*pdfPaperMargin)
	for i, top := range tops {
		bottom := top + body
		if i+1 < len(tops) {
			bottom = tops[i+1]
		}
		vp := w.NewVectorPage(pdf.A4Width, pdf.A4Height)
		ed.ExportVectorPage(vp, opts, top, bottom, i, len(tops), tops, pdfPaperWidth, pdfPaperHeight, pdfPaperMargin)
		if err := w.FinishVectorPage(vp); err != nil {
			_ = f.Close()
			_ = os.Remove(destPath)
			return 0, err
		}
	}
	if err := w.Close(); err != nil {
		_ = f.Close()
		_ = os.Remove(destPath)
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	return len(tops), nil
}

func (a *App) cancelPDF() {
	job := a.pdfJob
	if job == nil {
		return
	}
	job.open = false
	job.cancelled = true
	if !job.busy {
		a.discardPDF(job)
	}
	a.notifyChanged()
}

func (a *App) discardPDF(job *pdfJob) {
	if job.file != nil {
		_ = job.file.Close()
		_ = os.Remove(job.file.Name())
	}
	if a.pdfJob == job {
		a.pdfJob = nil
	}
}

func (a *App) advancePDF(c *ui.Context, job *pdfJob) {
	if a.pdfJob != job || !job.open || job.busy {
		return
	}
	if job.tops == nil {
		job.opts = editor.Options{
			Width:        pdfPaperWidth,
			Theme:        documentTheme(false),
			Page:         pageStyle(false),
			LoadImage:    func(u string) editor.ImageResource { return decodeLocalImage(job.tab.path, u) },
			LoadRawImage: func(u string) image.Image { return decodeRawLocalImage(job.tab.path, u) },
		}
		ui.Render(func() {
			job.tops = job.ed.Paginate(job.opts, pdfPaperHeight-2*pdfPaperMargin)
		}, 1, 1, 1)
		job.writer.ReservePages(len(job.tops))
		job.writer.SetOutlines(job.ed.ExportOutlines(job.tops, pdfPaperHeight, pdfPaperMargin, pdf.A4Height))
		a.notifyChanged()
		c.After(time.Millisecond, func() { a.advancePDF(c, job) })
		return
	}
	if job.page >= len(job.tops) {
		a.finishPDF(job)
		return
	}
	top := job.tops[job.page]
	body := float32(pdfPaperHeight - 2*pdfPaperMargin)
	bottom := top + body
	if job.page+1 < len(job.tops) {
		bottom = job.tops[job.page+1]
	}
	vp := job.writer.NewVectorPage(pdf.A4Width, pdf.A4Height)
	job.ed.ExportVectorPage(vp, job.opts, top, bottom, job.page, len(job.tops), job.tops, pdfPaperWidth, pdfPaperHeight, pdfPaperMargin)

	job.busy = true
	done := func(err error) {
		job.busy = false
		if job.cancelled {
			a.discardPDF(job)
			a.notifyChanged()
			return
		}
		if err != nil {
			a.discardPDF(job)
			a.toast("导出 PDF 失败：%v", err)
			return
		}
		job.page++
		a.notifyChanged()
		c.After(time.Millisecond, func() { a.advancePDF(c, job) })
	}
	if a.win == nil {
		done(job.writer.FinishVectorPage(vp))
	} else {
		go func() {
			err := job.writer.FinishVectorPage(vp)
			a.win.Update(func() { done(err) })
		}()
	}
}

func (a *App) finishPDF(job *pdfJob) {
	err := job.writer.Close()
	if err == nil {
		err = job.file.Sync()
	}
	tmpPath := job.file.Name()
	if closeErr := job.file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmpPath)
		a.pdfJob = nil
		a.toast("导出 PDF 失败：%v", err)
		return
	}
	if err := os.Rename(tmpPath, job.destPath); err != nil {
		_ = os.Remove(tmpPath)
		a.pdfJob = nil
		a.toast("导出 PDF 失败：%v", err)
		return
	}
	pages := len(job.tops)
	dest := job.destPath
	a.pdfJob = nil
	a.toast("已导出 %s（%d 页）", filepath.Base(dest), pages)
	if a.win != nil {
		mygo.Shell.ShowItemInFolder(dest)
	}
}

func (a *App) pdfExportModal(pal chromePalette) {
	c := ui.Current()
	ui.DynamicOn(func() *pdfJob {
		a.watchState()
		if a.pdfJob != nil && a.pdfJob.open {
			return a.pdfJob
		}
		return nil
	}, func(job *pdfJob) {
		if job == nil {
			return
		}
		ui.Box().Key("pdf-modal-backdrop").
			Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Background(pal.modalScrim), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() {
				ui.Column().Key("pdf-modal-card").
					Style(
						s.Width(300),
						s.Padding(20),
						s.Gap(12),
						s.Radius(10),
						s.Background(pal.modalBg),
						s.BorderWidth(1),
						s.BorderColor(pal.modalBorder),
					).
					Children(func() {
						ui.Text("正在导出矢量 PDF").Style(s.FontSize(15), s.FontWeight(600), s.TextColor(pal.text))
						ui.Text(job.title).Style(s.FontSize(12.5), s.SingleLine(true), s.MinWidth(0), s.TextColor(pal.textMuted))
						ui.Text(func() string {
							a.watchState()
							if job.tops == nil {
								return "正在排版分页…"
							}
							return fmt.Sprintf("已完成 %d / %d 页", job.page, len(job.tops))
						}).Style(s.FontSize(12.5), s.TextColor(pal.textMuted))
						ui.Row().Style(s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
							btn := ui.ButtonBase().Key("pdf-cancel").
								Style(
									s.Height(28),
									s.Padding(0, 12),
									s.Radius(6),
									s.BorderWidth(1),
									s.BorderColor(pal.hairline),
									s.Align(s.Center),
									s.Justify(s.Center),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(pal.rowHoverBg)),
								)
							btn.OnClick(a.cancelPDF)
							btn.Children(func() {
								ui.Text("取消").Style(s.FontSize(12.5), s.TextColor(pal.text))
							})
						})
					})
			})
		ui.OnCleanup(c.After(time.Millisecond, func() { a.advancePDF(c, job) }))
	})
}
