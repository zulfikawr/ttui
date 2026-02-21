package tui

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	Name       string
	Background lipgloss.Color
	Foreground lipgloss.Color
	Sidebar    lipgloss.Color
	Accent     lipgloss.Color // Selection/Active color
	Success    lipgloss.Color
	Error      lipgloss.Color
	Dim        lipgloss.Color
}

var (
	// Gruvbox (Retro, warm)
	Gruvbox = Theme{
		Name:       "Gruvbox",
		Background: lipgloss.Color("#282828"),
		Foreground: lipgloss.Color("#ebdbb2"),
		Sidebar:    lipgloss.Color("#3c3836"),
		Accent:     lipgloss.Color("#fabd2f"),
		Success:    lipgloss.Color("#b8bb26"),
		Error:      lipgloss.Color("#fb4934"),
		Dim:        lipgloss.Color("#928374"),
	}

	// Monokai (Classic, high-contrast)
	Monokai = Theme{
		Name:       "Monokai",
		Background: lipgloss.Color("#272822"),
		Foreground: lipgloss.Color("#f8f8f2"),
		Sidebar:    lipgloss.Color("#1e1f1c"),
		Accent:     lipgloss.Color("#a6e22e"),
		Success:    lipgloss.Color("#a6e22e"),
		Error:      lipgloss.Color("#f92672"),
		Dim:        lipgloss.Color("#75715e"),
	}

	// Nord (Icy, cool)
	Nord = Theme{
		Name:       "Nord",
		Background: lipgloss.Color("#2e3440"),
		Foreground: lipgloss.Color("#d8dee9"),
		Sidebar:    lipgloss.Color("#3b4252"),
		Accent:     lipgloss.Color("#88c0d0"),
		Success:    lipgloss.Color("#a3be8c"),
		Error:      lipgloss.Color("#bf616a"),
		Dim:        lipgloss.Color("#4c566a"),
	}

	// Dracula (Vibrant purple)
	Dracula = Theme{
		Name:       "Dracula",
		Background: lipgloss.Color("#282a36"),
		Foreground: lipgloss.Color("#f8f8f2"),
		Sidebar:    lipgloss.Color("#44475a"),
		Accent:     lipgloss.Color("#bd93f9"),
		Success:    lipgloss.Color("#50fa7b"),
		Error:      lipgloss.Color("#ff5555"),
		Dim:        lipgloss.Color("#6272a4"),
	}

	// Tokyo Night (Modern neon)
	TokyoNight = Theme{
		Name:       "Tokyo Night",
		Background: lipgloss.Color("#1a1b26"),
		Foreground: lipgloss.Color("#a9b1d6"),
		Sidebar:    lipgloss.Color("#16161e"),
		Accent:     lipgloss.Color("#7aa2f7"),
		Success:    lipgloss.Color("#9ece6a"),
		Error:      lipgloss.Color("#f7768e"),
		Dim:        lipgloss.Color("#565f89"),
	}
)

func GetAllThemes() []Theme {
	return []Theme{Gruvbox, Monokai, Nord, Dracula, TokyoNight}
}
