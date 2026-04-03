package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/ashprao/callsmith/internal/app"
)

// HistoryPanel shows a list of past requests and fires OnSelect when one is clicked.
type HistoryPanel struct {
	Container *fyne.Container

	list     *widget.List
	entries  []app.Session
	OnSelect func(app.Session)
}

// NewHistoryPanel constructs the history panel.
// onClear is called when the user clicks "Clear History".
func NewHistoryPanel(onClear func()) *HistoryPanel {
	p := &HistoryPanel{}

	p.list = widget.NewList(
		func() int { return len(p.entries) },
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabel("METHOD  URL"),
				widget.NewLabel("status • time"),
			)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			vbox := o.(*fyne.Container)
			s := p.entries[id]
			top := vbox.Objects[0].(*widget.Label)
			bot := vbox.Objects[1].(*widget.Label)
			top.SetText(string(s.Method) + "  " + truncate(s.URL, 40))
			bot.SetText(fmt.Sprintf("Session %d", id+1))
		},
	)
	p.list.OnSelected = func(id widget.ListItemID) {
		if p.OnSelect != nil && id < len(p.entries) {
			p.OnSelect(p.entries[id])
		}
	}

	clearBtn := widget.NewButton("Clear History", func() {
		if onClear != nil {
			onClear()
		}
	})

	p.Container = container.NewBorder(nil, clearBtn, nil, nil, p.list)
	return p
}

// Refresh updates the panel with the latest sessions (newest first).
func (p *HistoryPanel) Refresh(sessions []app.Session) {
	p.entries = sessions
	p.list.Refresh()
}

// truncate shortens s with an ellipsis if it exceeds maxLen runes.
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-1]) + "…"
}

// historyLabel builds a short description line for a session.
// Exported for potential use in app.go.
func historyLabel(s app.Session) string {
	return fmt.Sprintf("%s  %s  (%s)",
		s.Method,
		truncate(s.URL, 30),
		time.Now().Format("15:04:05"),
	)
}
