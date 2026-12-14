package app

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mymd/internal/editor"
	"mymd/internal/imagecodec"
	"github.com/egoist/mygo/ui"
)

func isMarkdownExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdx", ".mdown", ".mkd", ".txt":
		return true
	}
	return false
}

func isImageExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp":
		return true
	}
	return false
}

func resolveLocalImagePath(docPath, rawURL string) (string, bool) {
	raw := strings.TrimSpace(rawURL)
	if raw == "" {
		return "", false
	}
	low := strings.ToLower(raw)
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "data:") {
		return "", false
	}
	if strings.HasPrefix(low, "file://") {
		if u, err := url.Parse(raw); err == nil && u.Path != "" {
			return filepath.Clean(u.Path), true
		}
	}
	if unescaped, err := url.PathUnescape(raw); err == nil {
		raw = unescaped
	}
	if filepath.IsAbs(raw) {
		return filepath.Clean(raw), true
	}
	if docPath == "" {
		return "", false
	}
	return filepath.Clean(filepath.Join(filepath.Dir(docPath), filepath.FromSlash(raw))), true
}

func decodeLocalImage(docPath, rawURL string) editor.ImageResource {
	full, ok := resolveLocalImagePath(docPath, rawURL)
	if !ok {
		low := strings.ToLower(strings.TrimSpace(rawURL))
		if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
			return editor.ImageResource{Problem: editor.ImageRemote}
		}
		return editor.ImageResource{Problem: editor.ImageInvalid}
	}
	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return editor.ImageResource{Problem: editor.ImageMissing, Local: true}
		}
		return editor.ImageResource{Problem: editor.ImageUnreadable, Local: true}
	}
	if strings.EqualFold(filepath.Ext(full), ".svg") {
		svg, err := ui.ParseSVG(data)
		if err != nil {
			return editor.ImageResource{Problem: editor.ImageUnsupported, Local: true}
		}
		return editor.SVGImageResource(svg, true)
	}
	img, _, err := decodeImageBytes(data)
	if err != nil {
		return editor.ImageResource{Problem: editor.ImageUnsupported, Local: true}
	}
	b := img.Bounds()
	return editor.ImageResource{
		Bitmap:   ui.NewBitmap(img),
		Width:    b.Dx(),
		Height:   b.Dy(),
		LoadedAt: time.Now(),
		Local:    true,
	}
}

func decodeRawLocalImage(docPath, rawURL string) image.Image {
	full, ok := resolveLocalImagePath(docPath, rawURL)
	if !ok {
		return nil
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return nil
	}
	img, _, err := decodeImageBytes(data)
	if err != nil {
		return nil
	}
	return img
}

func decodeImageBytes(data []byte) (image.Image, string, error) {
	if img, format, err := image.Decode(bytes.NewReader(data)); err == nil {
		return img, format, nil
	}
	return imagecodec.Decode(bytes.NewReader(data))
}

// saveImageAsset saves a pasted or dropped image next to docPath in an
// `<name>.assets/` folder (or system temp dir if the tab is unsaved) and
// returns the URL to insert into Markdown.
func saveImageAsset(docPath string, srcPath string, pngData []byte) (string, error) {
	var dir string
	var relPrefix string
	if docPath != "" {
		base := strings.TrimSuffix(filepath.Base(docPath), filepath.Ext(docPath))
		assetsName := base + ".assets"
		dir = filepath.Join(filepath.Dir(docPath), assetsName)
		relPrefix = assetsName
	} else {
		dir = filepath.Join(os.TempDir(), "mymd-assets")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	var name string
	var data []byte
	if srcPath != "" {
		ext := filepath.Ext(srcPath)
		stem := strings.TrimSuffix(filepath.Base(srcPath), ext)
		if stem == "" {
			stem = "image"
		}
		name = fmt.Sprintf("%s-%d%s", stem, time.Now().UnixMilli()%100000, ext)
		f, err := os.Open(srcPath)
		if err != nil {
			return "", err
		}
		defer f.Close()
		data, err = io.ReadAll(f)
		if err != nil {
			return "", err
		}
	} else {
		name = fmt.Sprintf("paste-%s.png", time.Now().Format("20060102-150405"))
		data = pngData
	}

	dst := filepath.Join(dir, name)
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return "", err
	}
	if relPrefix != "" {
		return filepath.ToSlash(filepath.Join(relPrefix, name)), nil
	}
	return dst, nil
}
