// Package ui contains all Fyne UI code for Callsmith. It has no business logic
// and makes no HTTP calls — it is a pure view layer.
package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// AWSPanel provides controls for selecting an AWS profile, region, and service.
// It is shown only when the SigV4 auth mode is active.
type AWSPanel struct {
	Container *fyne.Container

	profileSelect *widget.Select
	regionEntry   *widget.Entry
	serviceEntry  *widget.Entry
}

// NewAWSPanel constructs an AWSPanel populated with the given profile list.
func NewAWSPanel(profiles []string) *AWSPanel {
	p := &AWSPanel{}

	p.profileSelect = widget.NewSelect(profiles, nil)
	if len(profiles) > 0 {
		p.profileSelect.SetSelected(profiles[0])
	}

	p.regionEntry = widget.NewEntry()
	p.regionEntry.SetPlaceHolder("e.g. us-east-1")

	p.serviceEntry = widget.NewEntry()
	p.serviceEntry.SetPlaceHolder("execute-api")
	p.serviceEntry.SetText("execute-api")

	form := widget.NewForm(
		widget.NewFormItem("Profile", p.profileSelect),
		widget.NewFormItem("Region", p.regionEntry),
		widget.NewFormItem("Service", p.serviceEntry),
	)

	p.Container = container.NewVBox(form)
	return p
}

// Profile returns the currently selected AWS profile name.
func (p *AWSPanel) Profile() string { return p.profileSelect.Selected }

// Region returns the currently entered AWS region.
func (p *AWSPanel) Region() string { return p.regionEntry.Text }

// Service returns the AWS service name (defaults to "execute-api").
func (p *AWSPanel) Service() string {
	if p.serviceEntry.Text == "" {
		return "execute-api"
	}
	return p.serviceEntry.Text
}

// SetProfile sets the selected profile. Safe to call from any goroutine via fyne.Do.
func (p *AWSPanel) SetProfile(profile string) { p.profileSelect.SetSelected(profile) }

// SetRegion sets the region field text.
func (p *AWSPanel) SetRegion(region string) { p.regionEntry.SetText(region) }

// UpdateProfiles replaces the profile list in the selector.
func (p *AWSPanel) UpdateProfiles(profiles []string) {
	p.profileSelect.Options = profiles
	p.profileSelect.Refresh()
}
