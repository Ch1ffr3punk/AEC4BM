package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image/color"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	maxFileSize = 2600 // bytes
	appVersion  = "v0.1.0"
	appTitle    = "AEC for Bitmessage"
)

type redThemeWrapper struct {
	base fyne.Theme
}

func (g *redThemeWrapper) Font(s fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(s)
}

func (g *redThemeWrapper) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 194, G: 30, B: 57, A: 255}
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameHyperlink:
		return color.NRGBA{R: 194, G: 30, B: 57, A: 255}
	default:
		return g.base.Color(name, variant)
	}
}

func (g *redThemeWrapper) Icon(name fyne.ThemeIconName) fyne.Resource {
	return g.base.Icon(name)
}

func (g *redThemeWrapper) Size(name fyne.ThemeSizeName) float32 {
	return g.base.Size(name)
}

type PNG2B64App struct {
	app          fyne.App
	window       fyne.Window
	textArea     *widget.Entry
	statusLabel  *widget.Label
	statusDetail *widget.Label
	themeSwitch  *widget.Button
	isDarkTheme  bool
	loadedData   []byte
	loadedName   string
}

func (m *PNG2B64App) updateStatus(status, detail string) {
	fyne.Do(func() {
		m.statusLabel.SetText(status)
		m.statusDetail.SetText(detail)
	})
}

func (m *PNG2B64App) getAdaptivePadding() float32 {
	scale := fyne.CurrentApp().Settings().Scale()
	padding := float32(8) * scale
	if padding < 6 {
		return 6
	}
	if padding > 16 {
		return 16
	}
	return padding
}

func (m *PNG2B64App) applyredTheme() {
	m.app.Settings().SetTheme(&redThemeWrapper{base: m.app.Settings().Theme()})
}

func (m *PNG2B64App) toggleTheme() {
	fyne.Do(func() {
		if m.isDarkTheme {
			m.app.Settings().SetTheme(theme.LightTheme())
			m.isDarkTheme = false
			m.themeSwitch.SetText("🌙")
		} else {
			m.app.Settings().SetTheme(theme.DarkTheme())
			m.isDarkTheme = true
			m.themeSwitch.SetText("☀️")
		}
		m.applyredTheme()
		m.window.Content().Refresh()
	})
}

func (m *PNG2B64App) showInfoPopup() {
	linkURL, err := url.Parse("https://github.com/Ch1ffr3punk/AEC4BM")
	if err != nil {
		fyne.LogError("Could not parse URL", err)
	}

	openSourceLink := widget.NewHyperlinkWithStyle("An Open Source project", linkURL, fyne.TextAlignCenter, fyne.TextStyle{})

	okButton := widget.NewButton("OK", func() {
		if overlays := m.window.Canvas().Overlays(); overlays.Top() != nil {
			overlays.Remove(overlays.Top())
		}
	})
	okButton.Importance = widget.HighImportance

	content := container.NewVBox(
		widget.NewLabelWithStyle(appTitle+" "+appVersion,
			fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewHBox(layout.NewSpacer(), openSourceLink, layout.NewSpacer()),
		widget.NewSeparator(),
		widget.NewLabelWithStyle("released under the Apache 2.0 license",
			fyne.TextAlignCenter, fyne.TextStyle{}),
		widget.NewLabelWithStyle("© 2026 Ch1ffr3punk",
			fyne.TextAlignCenter, fyne.TextStyle{}),
		container.NewHBox(layout.NewSpacer(), okButton, layout.NewSpacer()),
	)
	dialog.ShowCustomWithoutButtons("", content, m.window)
}

func validatePNGFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("file could not be accessed: %v", err)
	}
	if info.IsDir() {
		return nil, errors.New("selected path is a directory")
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".png" {
		return nil, fmt.Errorf("invalid file type %q (only .png allowed)", ext)
	}
	if info.Size() == 0 {
		return nil, errors.New("file is empty")
	}
	if info.Size() > maxFileSize {
		return nil, fmt.Errorf("file too large: %d bytes (max %d)", info.Size(), maxFileSize)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("file could not be opened: %v", err)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("file could not be read: %v", err)
	}
	pngMagic := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if len(data) < len(pngMagic) {
		return nil, errors.New("file is not a valid PNG")
	}
	for i, b := range pngMagic {
		if data[i] != b {
			return nil, errors.New("file is not a valid PNG (bad magic bytes)")
		}
	}
	return data, nil
}

func (m *PNG2B64App) handleLoad() {
	m.updateStatus("Load", "Select AEC file...")
	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, m.window)
			m.updateStatus("Error", "File selection failed")
			return
		}
		if reader == nil {
			m.updateStatus("Ready", "Load canceled")
			return
		}
		path := reader.URI().Path()
		reader.Close()

		data, err := validatePNGFile(path)
		if err != nil {
			dialog.ShowError(err, m.window)
			m.updateStatus("Error", "Validation failed")
			return
		}

		m.loadedData = data
		m.loadedName = filepath.Base(path)

		// automatisch konvertieren
		base64String := base64.StdEncoding.EncodeToString(data)
		html := fmt.Sprintf("<img src=\"data:image/png;base64,%s\" alt=\"%s\"/>\n",
			base64String, m.loadedName)
		m.textArea.SetText(html)

		m.updateStatus("Complete",
			fmt.Sprintf("Converted %s (%d bytes)", m.loadedName, len(data)))
	}, m.window)
}

func (m *PNG2B64App) clearAll() {
	m.loadedData = nil
	m.loadedName = ""
	m.textArea.SetText("")
	m.window.Clipboard().SetContent("")
	m.updateStatus("Ready", "Cleared")
}

func main() {
	a := app.NewWithID("com.oc2mx.net.aec4bm")
	w := a.NewWindow(appTitle)
	w.Resize(fyne.NewSize(800, 640))
	w.CenterOnScreen()

	m := &PNG2B64App{
		app:         a,
		window:      w,
		isDarkTheme: true,
	}

	a.Settings().SetTheme(theme.DarkTheme())
	m.applyredTheme()

	textArea := widget.NewMultiLineEntry()
	textArea.SetPlaceHolder("HTML output will appear here...")
	textArea.TextStyle = fyne.TextStyle{Monospace: true}
	textArea.Wrapping = fyne.TextWrapWord
	textScroll := container.NewScroll(textArea)
	textScroll.Direction = container.ScrollBoth
	textScroll.SetMinSize(fyne.NewSize(760, 420))
	m.textArea = textArea

	m.statusLabel = widget.NewLabel("Ready")
	m.statusLabel.TextStyle = fyne.TextStyle{Bold: true}
	m.statusDetail = widget.NewLabel("AEC4BM ready")
	statusBar := container.NewVBox(
		widget.NewSeparator(),
		container.NewHBox(m.statusLabel, layout.NewSpacer()),
		m.statusDetail,
	)

	m.themeSwitch = widget.NewButton("☀️", m.toggleTheme)
	infoBtn := widget.NewButtonWithIcon("", theme.InfoIcon(), m.showInfoPopup)

	topBar := container.NewHBox(
		infoBtn, layout.NewSpacer(), m.themeSwitch,
	)

	headerSection := container.NewVBox(
		topBar,
		widget.NewSeparator(),
	)

	loadBtn := widget.NewButtonWithIcon("Load", theme.FolderOpenIcon(), func() {
		m.handleLoad()
	})
	loadBtn.Importance = widget.HighImportance

	clearBtn := widget.NewButtonWithIcon("Clear", theme.ContentClearIcon(), func() {
		m.clearAll()
	})
	clearBtn.Importance = widget.HighImportance

	buttonRow := container.New(
		layout.NewGridLayoutWithColumns(2),
		loadBtn, clearBtn,
	)
	buttonBox := container.NewHBox(layout.NewSpacer(), buttonRow, layout.NewSpacer())

	mainContent := container.NewVBox(
		headerSection,
		textScroll,
		widget.NewSeparator(),
		buttonBox,
		widget.NewSeparator(),
		statusBar,
	)

	padded := container.New(
		layout.NewCustomPaddedLayout(
			m.getAdaptivePadding(), m.getAdaptivePadding(),
			m.getAdaptivePadding(), m.getAdaptivePadding(),
		),
		mainContent,
	)
	w.SetContent(padded)

	w.SetOnClosed(func() {
		m.clearAll()
	})

	w.ShowAndRun()
}
