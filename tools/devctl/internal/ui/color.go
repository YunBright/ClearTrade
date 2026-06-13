package ui

import "github.com/fatih/color"

// Success, Warn, Error, Info return colourised strings ready to print.
var (
	Success = color.New(color.FgGreen, color.Bold).SprintFunc()
	Warn    = color.New(color.FgYellow, color.Bold).SprintFunc()
	Error   = color.New(color.FgRed, color.Bold).SprintFunc()
	Info    = color.New(color.FgCyan).SprintFunc()
	Dim     = color.New(color.FgWhite).SprintFunc()
)
