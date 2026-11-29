package styles

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
)

var EchoSpinner spinner.Spinner = spinner.Spinner{
	Frames: []string{
		"   ( )   ",
		"  (( ))  ",
		" ((( ))) ",
		" ((   )) ",
		" (     ) ",
		" )     ( ",
		" ))   (( ",
		"  )) ((  ",
		"   ) (   ",
		"         ",
	},
	FPS: time.Second / 5,
}

var (
	// Base colors
	ColorBg      lipgloss.Style
	ColorFg      lipgloss.Style
	ColorAccent1 lipgloss.Style
	ColorAccent2 lipgloss.Style
	ColorSuccess lipgloss.Style
	ColorError   lipgloss.Style

	NoStyle = lipgloss.NewStyle()

	SenderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))

	// authForm
	FocusedStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	BlurredStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	AuthFormFocusedButton = FocusedStyle.Render("[ lemme in ]")
	AuthFormBlurredButton = fmt.Sprintf("[ %s ]", BlurredStyle.Render("lemme in"))

	// Title + subtitle
	Title lipgloss.Style = lipgloss.NewStyle().Bold(true).
		Padding(0, 1)  // Add some horizontal padding

	Subtitle lipgloss.Style = lipgloss.NewStyle().
			Padding(0, 1)

	// Input boxes
	Input lipgloss.Style                    = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()). // Keep the rounded border
		Padding(0, 1).
		Align(lipgloss.Center)
)
