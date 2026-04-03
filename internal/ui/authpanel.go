// Package ui contains all Fyne UI code for Callsmith.
package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/ashprao/callsmith/internal/auth"
)

// AuthPanel provides a mode selector and swappable sub-panels for each auth type.
type AuthPanel struct {
	Container *fyne.Container

	modeSelect *widget.Select
	subContent *fyne.Container
	awsPanel   *AWSPanel

	// Non-AWS sub-panel fields
	basicUser    *widget.Entry
	basicPass    *widget.Entry
	bearerToken  *widget.Entry
	apiKeyName   *widget.Entry
	apiKeyValue  *widget.Entry
	apiKeyTarget *widget.RadioGroup // "Header" or "Query Param"

	// AWS Keys sub-panel fields (static credentials — held in memory only)
	awsKeysAccessKey    *widget.Entry
	awsKeysSecretKey    *widget.Entry
	awsKeysSessionToken *widget.Entry
	awsKeysRegion       *widget.Entry
	awsKeysService      *widget.Entry

	currentMode auth.AuthMode
}

// NewAuthPanel constructs an AuthPanel. awsPanel is shown when SigV4 is selected.
func NewAuthPanel(awsPanel *AWSPanel) *AuthPanel {
	p := &AuthPanel{
		awsPanel:    awsPanel,
		currentMode: auth.AuthModeNone,
	}

	// Build sub-panel widgets.
	p.basicUser = widget.NewEntry()
	p.basicUser.SetPlaceHolder("Username")
	p.basicPass = widget.NewPasswordEntry()
	p.basicPass.SetPlaceHolder("Password")

	p.bearerToken = widget.NewEntry()
	p.bearerToken.SetPlaceHolder("Token")

	p.apiKeyName = widget.NewEntry()
	p.apiKeyName.SetPlaceHolder("Key name (e.g. X-API-Key)")
	p.apiKeyValue = widget.NewEntry()
	p.apiKeyValue.SetPlaceHolder("Key value")
	p.apiKeyTarget = widget.NewRadioGroup([]string{"Header", "Query Param"}, nil)
	p.apiKeyTarget.SetSelected("Header")
	p.apiKeyTarget.Horizontal = true

	p.awsKeysAccessKey = widget.NewEntry()
	p.awsKeysAccessKey.SetPlaceHolder("AKIAIOSFODNN7EXAMPLE")
	p.awsKeysSecretKey = widget.NewPasswordEntry()
	p.awsKeysSecretKey.SetPlaceHolder("Secret Access Key")
	p.awsKeysSessionToken = widget.NewPasswordEntry()
	p.awsKeysSessionToken.SetPlaceHolder("Session Token (optional)")
	p.awsKeysRegion = widget.NewEntry()
	p.awsKeysRegion.SetPlaceHolder("e.g. us-east-1")
	p.awsKeysService = widget.NewEntry()
	p.awsKeysService.SetPlaceHolder("e.g. execute-api")

	p.subContent = container.NewVBox()

	// Build mode selector with human-readable labels.
	labels := make([]string, len(auth.AllAuthModes))
	for i, m := range auth.AllAuthModes {
		labels[i] = auth.AuthModeLabels[m]
	}
	p.modeSelect = widget.NewSelect(labels, func(selected string) {
		for _, m := range auth.AllAuthModes {
			if auth.AuthModeLabels[m] == selected {
				p.setMode(m)
				break
			}
		}
	})
	p.modeSelect.SetSelected(auth.AuthModeLabels[auth.AuthModeNone])

	p.Container = container.NewVBox(
		p.modeSelect,
		p.subContent,
	)
	return p
}

// setMode updates the sub-panel to match the chosen auth mode.
func (p *AuthPanel) setMode(mode auth.AuthMode) {
	p.currentMode = mode
	p.subContent.Objects = nil

	switch mode {
	case auth.AuthModeNone:
		// nothing additional

	case auth.AuthModeBasic:
		p.subContent.Objects = []fyne.CanvasObject{
			widget.NewForm(
				widget.NewFormItem("Username", p.basicUser),
				widget.NewFormItem("Password", p.basicPass),
			),
		}

	case auth.AuthModeBearer:
		p.subContent.Objects = []fyne.CanvasObject{
			widget.NewForm(
				widget.NewFormItem("Token", p.bearerToken),
			),
		}

	case auth.AuthModeAPIKey:
		p.subContent.Objects = []fyne.CanvasObject{
			widget.NewForm(
				widget.NewFormItem("Key Name", p.apiKeyName),
				widget.NewFormItem("Key Value", p.apiKeyValue),
				widget.NewFormItem("Send As", p.apiKeyTarget),
			),
		}

	case auth.AuthModeSigV4:
		p.subContent.Objects = []fyne.CanvasObject{p.awsPanel.Container}

	case auth.AuthModeAWSKeys:
		p.subContent.Objects = []fyne.CanvasObject{
			widget.NewForm(
				widget.NewFormItem("Access Key ID", p.awsKeysAccessKey),
				widget.NewFormItem("Secret Access Key", p.awsKeysSecretKey),
				widget.NewFormItem("Session Token", p.awsKeysSessionToken),
				widget.NewFormItem("Region", p.awsKeysRegion),
				widget.NewFormItem("Service", p.awsKeysService),
			),
		}
	}

	p.subContent.Refresh()
}

// Mode returns the currently selected AuthMode.
func (p *AuthPanel) Mode() auth.AuthMode { return p.currentMode }

// SetMode programmatically sets the auth mode (e.g. when restoring a session).
func (p *AuthPanel) SetMode(mode auth.AuthMode) {
	label, ok := auth.AuthModeLabels[mode]
	if !ok {
		label = auth.AuthModeLabels[auth.AuthModeNone]
	}
	p.modeSelect.SetSelected(label)
}

// BasicCredentials returns username and password from the Basic sub-panel.
func (p *AuthPanel) BasicCredentials() (string, string) {
	return p.basicUser.Text, p.basicPass.Text
}

// BearerTokenValue returns the bearer token from the Bearer sub-panel.
func (p *AuthPanel) BearerTokenValue() string { return p.bearerToken.Text }

// APIKeyConfig returns name, value, and inHeader from the API Key sub-panel.
func (p *AuthPanel) APIKeyConfig() (name, value string, inHeader bool) {
	return p.apiKeyName.Text, p.apiKeyValue.Text, p.apiKeyTarget.Selected == "Header"
}

// AWSKeysConfig returns the static AWS credentials from the AWS Keys sub-panel.
// The service defaults to "execute-api" when blank.
func (p *AuthPanel) AWSKeysConfig() (accessKey, secretKey, sessionToken, region, service string) {
	svc := p.awsKeysService.Text
	if svc == "" {
		svc = "execute-api"
	}
	return p.awsKeysAccessKey.Text, p.awsKeysSecretKey.Text, p.awsKeysSessionToken.Text, p.awsKeysRegion.Text, svc
}

// Validate checks that the required fields for the current mode are filled in.
func (p *AuthPanel) Validate() error {
	switch p.currentMode {
	case auth.AuthModeBearer:
		if p.bearerToken.Text == "" {
			return fmt.Errorf("Bearer token is required")
		}
	case auth.AuthModeAPIKey:
		if p.apiKeyName.Text == "" {
			return fmt.Errorf("API Key name is required")
		}
	case auth.AuthModeSigV4:
		if p.awsPanel.Profile() == "" {
			return fmt.Errorf("AWS profile must be selected")
		}
		if p.awsPanel.Region() == "" {
			return fmt.Errorf("AWS region is required")
		}
	case auth.AuthModeAWSKeys:
		if p.awsKeysAccessKey.Text == "" {
			return fmt.Errorf("Access Key ID is required")
		}
		if p.awsKeysSecretKey.Text == "" {
			return fmt.Errorf("Secret Access Key is required")
		}
		if p.awsKeysRegion.Text == "" {
			return fmt.Errorf("AWS region is required")
		}
	}
	return nil
}
