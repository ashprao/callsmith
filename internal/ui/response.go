package ui

import (
	"fmt"
	"strconv"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/ashprao/callsmith/internal/app"
)

// displayBodyBytes is the maximum number of bytes sent to the MultiLineEntry
// widget. Fyne lays out every character during SetText; sending more than this
// blocks the main thread long enough to trigger the macOS watchdog.
// TextWrapOff (set in NewResponsePanel) also helps — without it word-wrap
// recalculates line-breaks at every character, multiplying the cost.
const displayBodyBytes = 32 * 1024 // 32 KB

// ResponsePanel displays the HTTP response and an optional debug drawer.
type ResponsePanel struct {
	Container *fyne.Container

	// Status bar.
	statusBound binding.String
	timeBound   binding.String

	// Body tab.
	bodyEntry   *widget.Entry
	truncNotice *widget.Label
	saveBtn     *widget.Button
	fullBody    string // complete body retained for save-to-file

	// Headers tab.
	headerList      *widget.List
	responseHeaders []string // "Key: Value" lines for list rendering

	// Debug drawer (hidden by default).
	debugEntry   *widget.Entry
	debugSection *fyne.Container
	debugVisible bool
	toggleDebug  *widget.Button

	// Reference to window for file-save dialog.
	window fyne.Window
}

// NewResponsePanel constructs the response viewer with an embedded debug drawer.
func NewResponsePanel(win fyne.Window) *ResponsePanel {
	rp := &ResponsePanel{window: win}

	rp.statusBound = binding.NewString()
	_ = rp.statusBound.Set("— No response yet —")
	rp.timeBound = binding.NewString()
	_ = rp.timeBound.Set("")

	statusLabel := widget.NewLabelWithData(rp.statusBound)
	timeLabel := widget.NewLabelWithData(rp.timeBound)
	statusBar := container.NewHBox(statusLabel, timeLabel)

	// Body tab.
	rp.bodyEntry = widget.NewMultiLineEntry()
	rp.bodyEntry.Wrapping = fyne.TextWrapOff // word-wrap is extremely expensive in Fyne for large text

	rp.truncNotice = widget.NewLabel("")
	rp.truncNotice.Hide()

	rp.saveBtn = widget.NewButton("Save full body…", func() {
		dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil || writer == nil {
				return
			}
			defer writer.Close()
			_, _ = writer.Write([]byte(rp.fullBody))
		}, rp.window)
	})
	rp.saveBtn.Hide()

	bodyTab := container.NewBorder(
		container.NewVBox(rp.truncNotice, rp.saveBtn),
		nil, nil, nil,
		rp.bodyEntry,
	)

	// Headers tab.
	rp.responseHeaders = nil
	rp.headerList = widget.NewList(
		func() int { return len(rp.responseHeaders) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(rp.responseHeaders[id])
		},
	)
	headersTab := container.NewStack(rp.headerList)

	tabs := container.NewAppTabs(
		container.NewTabItem("Body", bodyTab),
		container.NewTabItem("Headers", headersTab),
	)

	// Debug drawer.
	rp.debugEntry = widget.NewMultiLineEntry()
	rp.debugEntry.Wrapping = fyne.TextWrapWord

	rp.toggleDebug = widget.NewButton("Show Debug Info", func() { rp.toggleDebugPanel() })

	rp.debugSection = container.NewVBox(
		widget.NewSeparator(),
		widget.NewLabel("SigV4 Debug"),
		rp.debugEntry,
	)
	rp.debugSection.Hide()

	rp.Container = container.NewBorder(
		statusBar,
		container.NewVBox(rp.toggleDebug, rp.debugSection),
		nil, nil,
		tabs,
	)
	return rp
}

// DisplayResult updates the panel with a completed request result.
// Must be called from the main goroutine (wrap with fyne.Do if called from goroutine).
func (rp *ResponsePanel) DisplayResult(result app.Result) {
	if result.Err != nil {
		_ = rp.statusBound.Set("Error: " + result.Err.Error())
		_ = rp.timeBound.Set("")
		rp.bodyEntry.SetText("")
		rp.responseHeaders = nil
		rp.headerList.Refresh()
		rp.truncNotice.Hide()
		rp.saveBtn.Hide()
		rp.debugEntry.SetText("")
		return
	}

	r := result.Response
	statusText := fmt.Sprintf("%d %s", r.StatusCode, r.StatusText)
	timeText := fmt.Sprintf("  %d ms", r.ResponseTimeMs)
	_ = rp.statusBound.Set(statusText)
	_ = rp.timeBound.Set(timeText)

	// Keep the complete body for save-to-file, then cap what goes into the
	// widget. MultiLineEntry does a full layout on every SetText call, so
	// sending megabytes of text freezes the UI.
	rp.fullBody = r.Body
	displayBody := r.Body
	displayTruncated := len(r.Body) > displayBodyBytes
	if displayTruncated {
		displayBody = r.Body[:displayBodyBytes]
		// Trim back to a valid UTF-8 boundary so Fyne doesn't encounter a
		// broken multi-byte sequence at the cut point.
		for len(displayBody) > 0 && !utf8.ValidString(displayBody[len(displayBody)-1:]) {
			displayBody = displayBody[:len(displayBody)-1]
		}
	}
	rp.bodyEntry.SetText(displayBody)

	switch {
	case r.BodyTruncated:
		rp.truncNotice.SetText("⚠ Response exceeded 5 MB read limit — body is incomplete. Save to file to see what was received.")
		rp.truncNotice.Show()
		rp.saveBtn.Show()
	case displayTruncated:
		rp.truncNotice.SetText(fmt.Sprintf("⚠ Large response (%s) — displaying first %s. Save to file for the complete body.",
			byteSize(len(r.Body)), byteSize(displayBodyBytes)))
		rp.truncNotice.Show()
		rp.saveBtn.Show()
	default:
		rp.truncNotice.Hide()
		rp.saveBtn.Hide()
	}

	// Build header lines.
	rp.responseHeaders = nil
	for k, v := range r.Headers {
		rp.responseHeaders = append(rp.responseHeaders, k+": "+v)
	}
	rp.headerList.Refresh()

	// Populate debug drawer.
	rp.populateDebug(result)
}

func (rp *ResponsePanel) populateDebug(result app.Result) {
	cap := result.Captured
	if cap.CanonicalRequest == "" && cap.StringToSign == "" && cap.MaskedAccessKeyID == "" {
		rp.debugEntry.SetText("(SigV4 was not used for this request)")
		return
	}
	text := "Access Key ID: " + cap.MaskedAccessKeyID + "\n\n"
	text += "Signed Headers: " + cap.SignedHeaders + "\n\n"
	if cap.CanonicalRequest != "" {
		text += "Canonical Request:\n" + cap.CanonicalRequest + "\n\n"
	}
	if cap.StringToSign != "" {
		text += "String to Sign:\n" + cap.StringToSign + "\n"
	}
	rp.debugEntry.SetText(text)
}

// statusCodeColor is reserved for phase 8 theming.
func statusCodeColor(code int) string { return strconv.Itoa(code) }

// byteSize formats a byte count as a human-readable string (KB or MB).
func byteSize(n int) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%d KB", n/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (rp *ResponsePanel) toggleDebugPanel() {
	rp.debugVisible = !rp.debugVisible
	if rp.debugVisible {
		rp.debugSection.Show()
		rp.toggleDebug.SetText("Hide Debug Info")
	} else {
		rp.debugSection.Hide()
		rp.toggleDebug.SetText("Show Debug Info")
	}
}
