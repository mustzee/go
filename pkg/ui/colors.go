package ui

import (
	"fmt"
)

// ANSI color codes
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"
	Bold   = "\033[1m"
)

// Color helpers
func Red_(text string) string {
	return Red + text + Reset
}

func Green_(text string) string {
	return Green + text + Reset
}

func Yellow_(text string) string {
	return Yellow + text + Reset
}

func Blue_(text string) string {
	return Blue + text + Reset
}

func Cyan_(text string) string {
	return Cyan + text + Reset
}

func Bold_(text string) string {
	return Bold + text + Reset
}

// Status icons
const (
	IconSuccess = "✅"
	IconWarning = "⚠️ "
	IconError   = "❌"
	IconInfo    = "ℹ️ "
	IconPod     = "🔷"
	IconNode    = "🖥️ "
	IconHealth  = "🏥"
	IconScale   = "📊"
	IconLog     = "📝"
	IconEvent   = "📡"
)

// PrintSuccess prints a success message
func PrintSuccess(message string) {
	fmt.Printf("%s %s\n", IconSuccess, Green_(message))
}

// PrintWarning prints a warning message
func PrintWarning(message string) {
	fmt.Printf("%s %s\n", IconWarning, Yellow_(message))
}

// PrintError prints an error message
func PrintError(message string) {
	fmt.Printf("%s %s\n", IconError, Red_(message))
}

// PrintInfo prints an info message
func PrintInfo(message string) {
	fmt.Printf("%s %s\n", IconInfo, Cyan_(message))
}

// StatusColor returns colored status text
func StatusColor(status string) string {
	switch status {
	case "Running", "Ready", "Active", "Healthy":
		return Green_(status)
	case "Pending", "Creating":
		return Yellow_(status)
	case "Failed", "Error", "CrashLoopBackOff", "NotReady":
		return Red_(status)
	default:
		return status
	}
}
