package ui

import (
	"context"
	"net/url"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	callapp "github.com/ashprao/callsmith/internal/app"
	"github.com/ashprao/callsmith/internal/auth"
	"github.com/ashprao/callsmith/internal/persistence"
	appversion "github.com/ashprao/callsmith/internal/version"
)

// App is the root UI object, wiring all panels together.
type App struct {
	fyneApp fyne.App
	window  fyne.Window

	historyPanel  *HistoryPanel
	awsPanel      *AWSPanel
	authPanel     *AuthPanel
	composer      *Composer
	responsePanel *ResponsePanel

	executor *callapp.Executor
	histMgr  *callapp.HistoryManager
	config   *persistence.AppConfig
	profiles []string

	cancel context.CancelFunc
}

// NewApp constructs the root UI, wiring all dependencies.
func NewApp(
	executor *callapp.Executor,
	histMgr *callapp.HistoryManager,
	cfg *persistence.AppConfig,
	profiles []string,
) *App {
	a := &App{
		executor: executor,
		histMgr:  histMgr,
		config:   cfg,
		profiles: profiles,
	}

	a.fyneApp = fyneapp.NewWithID("io.github.ashprao.callsmith")
	a.window = a.fyneApp.NewWindow("Callsmith")
	a.window.Resize(fyne.NewSize(1200, 750))

	// Build panels.
	a.awsPanel = NewAWSPanel(profiles)
	a.authPanel = NewAuthPanel(a.awsPanel)
	a.composer = NewComposer(a.authPanel)
	a.responsePanel = NewResponsePanel(a.window)

	a.historyPanel = NewHistoryPanel(func() {
		a.histMgr.Clear()
		a.historyPanel.Refresh(nil)
	})

	// Wire callbacks.
	a.composer.OnSend = a.onSend
	a.composer.OnCancel = a.onCancel

	a.historyPanel.OnSelect = func(s callapp.Session) {
		a.composer.LoadSession(s)
		a.responsePanel.Clear()
	}

	// Left sidebar: bold section headers + separator keep auth and history visually distinct.
	// topFixed is pinned to the top; historyPanel.Container fills the remaining space so
	// the list scrolls and the Clear button stays anchored at the bottom of the panel.
	authHeader := widget.NewRichTextFromMarkdown("**Authentication**")
	histHeader := widget.NewRichTextFromMarkdown("**Request History**")
	topFixed := container.NewVBox(
		authHeader,
		a.authPanel.Container,
		widget.NewSeparator(),
		histHeader,
	)
	sidebar := container.NewBorder(topFixed, nil, nil, nil, a.historyPanel.Container)

	centerSplit := container.NewVSplit(a.composer.Container, a.responsePanel.Container)
	centerSplit.SetOffset(0.4)

	root := container.NewHSplit(sidebar, centerSplit)
	root.SetOffset(0.25)

	a.window.SetContent(root)
	a.window.SetMaster()
	a.window.SetMainMenu(a.buildMainMenu())

	// Seed the history list from disk so entries appear immediately on launch
	// without requiring the user to make a new request first.
	a.historyPanel.Refresh(a.histMgr.Sessions())

	return a
}

// buildMainMenu constructs the application menu bar following Fyne + macOS conventions.
// On macOS, Fyne's menus appear after the system app menu (whose name comes from the
// binary / Info.plist). We do NOT add a custom app-name menu because macOS already
// provides one — doing so creates a duplicate. "Help" is the cross-platform standard
// location for About.
func (a *App) buildMainMenu() *fyne.MainMenu {
	// Label must be exactly "About" — Fyne's macOS driver detects this label and
	// moves the item into the system App Menu (at index 1), replacing the default
	// macOS About panel with our custom callback. The Help menu is then empty and
	// does not appear. On other platforms the item stays in Help as usual.
	aboutItem := fyne.NewMenuItem("About", a.showAbout)
	return fyne.NewMainMenu(
		fyne.NewMenu("Help", aboutItem),
	)
}

// showAbout displays a professional About dialog.
func (a *App) showAbout() {
	repoURL, _ := url.Parse("https://github.com/ashprao/callsmith")

	title := widget.NewRichTextFromMarkdown("# Callsmith")
	title.Wrapping = fyne.TextWrapOff

	version := widget.NewLabel("Version " + appversion.Version)
	desc := widget.NewRichTextFromMarkdown(
		"A lightweight desktop client for testing AWS API Gateway endpoints\n" +
			"using local AWS credentials and SSO sessions.\n\n" +
			"Also supports standard REST APIs with Bearer, Basic, and API Key auth.",
	)
	desc.Wrapping = fyne.TextWrapWord

	link := widget.NewHyperlink("github.com/ashprao/callsmith", repoURL)
	copyright := widget.NewLabel("© 2026 Ashwin Rao  •  MIT License")
	copyright.TextStyle = fyne.TextStyle{Italic: true}

	content := container.NewVBox(
		title,
		version,
		widget.NewSeparator(),
		desc,
		container.NewHBox(link),
		widget.NewSeparator(),
		copyright,
	)

	dialog.ShowCustom("About Callsmith", "Close", content, a.window)
}

// RestoreSession loads the last-used auth mode/profile/region from config.
func (a *App) RestoreSession() {
	a.authPanel.SetMode(auth.AuthMode(a.config.LastAuthMode))
	a.awsPanel.SetRegion(a.config.LastAWSRegion)
	a.awsPanel.UpdateProfiles(a.profiles)
	if a.config.LastAWSProfile != "" {
		a.awsPanel.SetProfile(a.config.LastAWSProfile)
	}
}

// Run starts the Fyne event loop (blocks until the window is closed).
func (a *App) Run() {
	a.window.ShowAndRun()
}

// onSend fires when the user presses Send.
func (a *App) onSend() {
	if err := a.authPanel.Validate(); err != nil {
		a.responsePanel.DisplayResult(callapp.Result{Err: err})
		return
	}

	session := a.composer.CurrentSession()
	a.composer.SetSending(true)

	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel

	ch := a.executor.Execute(ctx, session, a.responsePanel.debugVisible)

	go func() {
		result := <-ch
		cancel()
		fyne.Do(func() {
			a.composer.SetSending(false)
			a.responsePanel.DisplayResult(result)
		})
		if result.Err == nil {
			a.histMgr.Record(session, result.Response)
			fyne.Do(func() {
				a.historyPanel.Refresh(a.histMgr.Sessions())
			})
			// Persist last-used config settings.
			a.config.LastAuthMode = string(session.AuthMode)
			a.config.LastAWSProfile = session.AWSProfile
			a.config.LastAWSRegion = session.AWSRegion
			_ = persistence.SaveConfig(a.config)
		}
	}()
}

// onCancel cancels the in-flight request.
func (a *App) onCancel() {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	fyne.Do(func() {
		a.composer.SetSending(false)
	})
}

// RefreshProfiles updates the AWS profile list shown in the panel.
func (a *App) RefreshProfiles(profiles []string) {
	a.profiles = profiles
	fyne.Do(func() { a.awsPanel.UpdateProfiles(profiles) })
}
