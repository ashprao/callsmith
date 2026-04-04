package ui

import (
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ashprao/callsmith/internal/app"
	"github.com/ashprao/callsmith/internal/auth"
)

// Composer is the request-building panel: method + URL + tabs for params, headers, body.
type Composer struct {
	Container *fyne.Container

	methodSelect *widget.Select
	urlEntry     *widget.Entry
	sendBtn      *widget.Button
	cancelBtn    *widget.Button

	// Params tab — rows of key/value entries kept in sync with the URL query string.
	paramRows   []paramRow
	paramBox    *fyne.Container
	addParamBtn *widget.Button

	// Headers tab — rows of key/value entries.
	headerRows   []headerRow
	headerBox    *fyne.Container
	addHeaderBtn *widget.Button

	// Body tab.
	bodyEntry *widget.Entry

	// Auth + AWS panels (needed to snapshot the session).
	authPanel *AuthPanel

	// Callbacks set by app.go
	OnSend   func()
	OnCancel func()

	// internal flags to prevent recursive sync loops
	syncingURL    bool
	syncingRegion bool
}

type paramRow struct{ key, value *widget.Entry }
type headerRow struct{ key, value *widget.Entry }

// NewComposer constructs a Composer that reads auth state from authPanel.
func NewComposer(authPanel *AuthPanel) *Composer {
	c := &Composer{authPanel: authPanel}

	// Method selector.
	methods := make([]string, len(app.AllMethods))
	for i, m := range app.AllMethods {
		methods[i] = string(m)
	}
	c.methodSelect = widget.NewSelect(methods, nil)
	c.methodSelect.SetSelected(string(app.MethodGET))

	// URL entry — sync query params on change.
	c.urlEntry = widget.NewEntry()
	c.urlEntry.SetPlaceHolder("https://…")
	c.urlEntry.OnChanged = func(text string) {
		if !c.syncingURL {
			c.syncParamsFromURL(text)
		}
		if !c.syncingRegion {
			if region := parseRegionFromURL(text); region != "" {
				c.syncingRegion = true
				c.authPanel.awsPanel.SetRegion(region)
				c.authPanel.awsKeysRegion.SetText(region)
				c.syncingRegion = false
			}
		}
	}

	// Wire region fields → URL (reverse direction of URL → region).
	authPanel.awsPanel.OnRegionChanged = func(region string) { c.applyRegionToURL(region) }
	authPanel.awsKeysRegion.OnChanged = func(region string) { c.applyRegionToURL(region) }

	// Send / Cancel buttons.
	c.sendBtn = widget.NewButtonWithIcon("Send", theme.MediaPlayIcon(), func() {
		if c.OnSend != nil {
			c.OnSend()
		}
	})
	c.cancelBtn = widget.NewButtonWithIcon("Cancel", theme.MediaStopIcon(), func() {
		if c.OnCancel != nil {
			c.OnCancel()
		}
	})
	c.cancelBtn.Disable()

	// Top bar: method | URL | send | cancel
	topBar := container.NewBorder(nil, nil,
		c.methodSelect,
		container.NewHBox(c.sendBtn, c.cancelBtn),
		c.urlEntry,
	)

	// Params tab.
	c.paramBox = container.NewVBox()
	c.addParamBtn = widget.NewButton("+ Add Param", func() { c.addParamRow("", "") })
	paramsTab := container.NewBorder(nil, c.addParamBtn, nil, nil, c.paramBox)

	// Headers tab.
	c.headerBox = container.NewVBox()
	c.addHeaderBtn = widget.NewButton("+ Add Header", func() { c.addHeaderRow("", "") })
	headersTab := container.NewBorder(nil, c.addHeaderBtn, nil, nil, c.headerBox)

	// Body tab — plain multiline entry, no syntax highlighting for MVP.
	c.bodyEntry = widget.NewMultiLineEntry()
	c.bodyEntry.SetPlaceHolder("Request body (JSON, XML, plain text…)")
	bodyTab := container.NewStack(c.bodyEntry)

	tabs := container.NewAppTabs(
		container.NewTabItem("Params", paramsTab),
		container.NewTabItem("Headers", headersTab),
		container.NewTabItem("Body", bodyTab),
	)

	c.Container = container.NewBorder(topBar, nil, nil, nil, tabs)
	return c
}

// --- Param helpers ---

func (c *Composer) addParamRow(key, value string) {
	k := widget.NewEntry()
	k.SetPlaceHolder("Key")
	k.SetText(key)
	v := widget.NewEntry()
	v.SetPlaceHolder("Value")
	v.SetText(value)

	// Rebuild URL query string on any edit.
	onChange := func(_ string) { c.syncURLFromParams() }
	k.OnChanged = onChange
	v.OnChanged = onChange

	row := container.NewGridWithColumns(2, k, v)
	c.paramRows = append(c.paramRows, paramRow{k, v})
	c.paramBox.Objects = append(c.paramBox.Objects, row)
	c.paramBox.Refresh()
}

// syncURLFromParams rebuilds the URL query string from the current param rows.
func (c *Composer) syncURLFromParams() {
	raw := c.urlEntry.Text
	u, err := url.Parse(raw)
	if err != nil {
		return
	}
	q := url.Values{}
	for _, r := range c.paramRows {
		if r.key.Text != "" {
			q.Set(r.key.Text, r.value.Text)
		}
	}
	u.RawQuery = q.Encode()
	c.syncingURL = true
	c.urlEntry.SetText(u.String())
	c.syncingURL = false
}

// syncParamsFromURL refreshes param rows from the URL query string.
func (c *Composer) syncParamsFromURL(raw string) {
	u, err := url.Parse(raw)
	if err != nil {
		return
	}
	q := u.Query()

	// Clear existing rows.
	c.paramRows = nil
	c.paramBox.Objects = nil
	for key, vals := range q {
		for _, v := range vals {
			c.addParamRow(key, v)
		}
	}
	c.paramBox.Refresh()
}

// --- Header helpers ---

func (c *Composer) addHeaderRow(key, value string) {
	k := widget.NewEntry()
	k.SetPlaceHolder("Header name")
	k.SetText(key)
	v := widget.NewEntry()
	v.SetPlaceHolder("Value")
	v.SetText(value)
	row := container.NewGridWithColumns(2, k, v)
	c.headerRows = append(c.headerRows, headerRow{k, v})
	c.headerBox.Objects = append(c.headerBox.Objects, row)
	c.headerBox.Refresh()
}

// --- Session snapshot / restore ---

// CurrentSession builds an app.Session from the current composer + authPanel state.
func (c *Composer) CurrentSession() app.Session {
	s := app.NewSession()
	s.Method = app.HTTPMethod(c.methodSelect.Selected)
	s.URL = c.urlEntry.Text

	for _, r := range c.paramRows {
		if r.key.Text != "" {
			s.QueryParams[r.key.Text] = r.value.Text
		}
	}
	for _, r := range c.headerRows {
		if r.key.Text != "" {
			s.Headers[r.key.Text] = r.value.Text
		}
	}
	s.Body = c.bodyEntry.Text

	// Auth fields.
	s.AuthMode = c.authPanel.Mode()
	switch s.AuthMode {
	case auth.AuthModeBasic:
		s.BasicUser, s.BasicPass = c.authPanel.BasicCredentials()
	case auth.AuthModeBearer:
		s.BearerToken = c.authPanel.BearerTokenValue()
	case auth.AuthModeAPIKey:
		s.APIKeyName, s.APIKeyValue, s.APIKeyInHeader = c.authPanel.APIKeyConfig()
	case auth.AuthModeSigV4:
		s.AWSProfile = c.authPanel.awsPanel.Profile()
		s.AWSRegion = c.authPanel.awsPanel.Region()
		s.AWSService = "execute-api"
	case auth.AuthModeAWSKeys:
		s.AWSAccessKey, s.AWSSecretKey, s.AWSSessionToken, s.AWSRegion = c.authPanel.AWSKeysConfig()
		s.AWSService = "execute-api"
	}
	return s
}

// LoadSession populates the composer + authPanel from a saved session.
func (c *Composer) LoadSession(s app.Session) {
	c.methodSelect.SetSelected(string(s.Method))
	c.urlEntry.SetText(s.URL)
	c.bodyEntry.SetText(s.Body)

	// Reload query params.
	c.paramRows = nil
	c.paramBox.Objects = nil
	for k, v := range s.QueryParams {
		c.addParamRow(k, v)
	}
	c.paramBox.Refresh()

	// Reload headers.
	c.headerRows = nil
	c.headerBox.Objects = nil
	for k, v := range s.Headers {
		c.addHeaderRow(k, v)
	}
	c.headerBox.Refresh()

	// Auth fields.
	c.authPanel.SetMode(s.AuthMode)
	c.authPanel.basicUser.SetText(s.BasicUser)
	c.authPanel.basicPass.SetText(s.BasicPass)
	c.authPanel.bearerToken.SetText(s.BearerToken)
	c.authPanel.apiKeyName.SetText(s.APIKeyName)
	c.authPanel.apiKeyValue.SetText(s.APIKeyValue)
	if s.APIKeyInHeader {
		c.authPanel.apiKeyTarget.SetSelected("Header")
	} else {
		c.authPanel.apiKeyTarget.SetSelected("Query Param")
	}
	c.authPanel.awsPanel.SetProfile(s.AWSProfile)
	c.authPanel.awsPanel.SetRegion(s.AWSRegion)
	c.authPanel.awsKeysRegion.SetText(s.AWSRegion)

	// Normalise URL to match loaded params.
	c.syncParamsFromURL(s.URL)
}

// URL returns the current URL text, trimmed.
func (c *Composer) URL() string { return strings.TrimSpace(c.urlEntry.Text) }

// SetSending enables/disables send/cancel buttons during a request.
func (c *Composer) SetSending(sending bool) {
	if sending {
		c.sendBtn.Disable()
		c.cancelBtn.Enable()
	} else {
		c.sendBtn.Enable()
		c.cancelBtn.Disable()
	}
}

// parseRegionFromURL extracts the AWS region from a standard API Gateway URL.
// The pattern is: {api-id}.execute-api.{region}.amazonaws.com
// Returns "" when the URL does not match the pattern.
func parseRegionFromURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ""
	}
	host := u.Hostname()
	const marker = ".execute-api."
	idx := strings.Index(host, marker)
	if idx < 0 {
		return ""
	}
	rest := host[idx+len(marker):]
	parts := strings.SplitN(rest, ".", 2)
	if len(parts) == 0 || parts[0] == "" {
		return ""
	}
	return parts[0]
}

// applyRegionToURL replaces the region segment in an API Gateway URL when the
// user edits a region field. Does nothing for non-API-Gateway URLs.
func (c *Composer) applyRegionToURL(region string) {
	if c.syncingRegion || region == "" {
		return
	}
	u, err := url.Parse(c.urlEntry.Text)
	if err != nil || u.Host == "" {
		return
	}
	host := u.Hostname()
	const marker = ".execute-api."
	idx := strings.Index(host, marker)
	if idx < 0 {
		return
	}
	rest := host[idx+len(marker):]
	parts := strings.SplitN(rest, ".", 2)
	if len(parts) < 2 || parts[0] == region {
		return
	}
	newHost := host[:idx] + marker + region + "." + parts[1]
	if port := u.Port(); port != "" {
		newHost += ":" + port
	}
	u.Host = newHost
	c.syncingRegion = true
	c.urlEntry.SetText(u.String())
	c.syncingRegion = false
}
