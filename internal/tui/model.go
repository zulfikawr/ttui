package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gotd/td/tg"
	"github.com/mattn/go-runewidth"
	internal_tg "github.com/zulfikawr/ttui/internal/telegram"
)

type State int

const (
	StateLoading State = iota
	StateChatList
	StateConversation
)

type Model struct {
	Theme   Theme
	State   State
	Context context.Context
	Client  *internal_tg.Client

	// Data
	Dialogs []tg.DialogClass
	Users   map[int64]*tg.User
	Chats   map[int64]*tg.Chat
	Error   error

	// UI State
	SelectedIndex int
	ScrollOffset  int
	ThemeIndex    int
	Width         int
	Height        int
}

func NewModel(ctx context.Context, client *internal_tg.Client) Model {
	return Model{
		Theme:   Gruvbox,
		State:   StateLoading,
		Context: ctx,
		Client:  client,
		Users:   make(map[int64]*tg.User),
		Chats:   make(map[int64]*tg.Chat),
	}
}

func (m Model) Init() tea.Cmd {
	return m.FetchDialogs()
}

func (m Model) FetchDialogs() tea.Cmd {
	return func() tea.Msg {
		dialogs, users, chats, err := m.Client.GetDialogs(m.Context, 200)
		if err != nil {
			return errorMsg{err}
		}
		return dialogsMsg{dialogs, users, chats}
	}
}

type dialogsMsg struct {
	dialogs []tg.DialogClass
	users   []tg.UserClass
	chats   []tg.ChatClass
}

type errorMsg struct {
	err error
}

func (m *Model) scroll() {
	if m.Height <= 0 {
		return
	}
	if m.SelectedIndex < m.ScrollOffset {
		m.ScrollOffset = m.SelectedIndex
	}
	if m.SelectedIndex >= m.ScrollOffset+m.Height {
		m.ScrollOffset = m.SelectedIndex - m.Height + 1
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case dialogsMsg:
		m.Dialogs = msg.dialogs
		for _, u := range msg.users {
			if user, ok := u.(*tg.User); ok {
				m.Users[user.ID] = user
			}
		}
		for _, c := range msg.chats {
			if chat, ok := c.(*tg.Chat); ok {
				m.Chats[chat.ID] = chat
			} else if channel, ok := c.(*tg.Channel); ok {
				m.Chats[channel.ID] = &tg.Chat{ID: channel.ID, Title: channel.Title}
			}
		}
		m.State = StateChatList
		return m, nil

	case errorMsg:
		m.Error = msg.err
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.SelectedIndex > 0 {
				m.SelectedIndex--
			}
		case "down", "j":
			if m.SelectedIndex < len(m.Dialogs)-1 {
				m.SelectedIndex++
			}
		case "tab":
			themes := GetAllThemes()
			m.ThemeIndex = (m.ThemeIndex + 1) % len(themes)
			m.Theme = themes[m.ThemeIndex]
		}
		m.scroll()
	}

	return m, nil
}

func (m Model) getTitle(peer tg.PeerClass) string {
	switch p := peer.(type) {
	case *tg.PeerUser:
		if u, ok := m.Users[p.UserID]; ok {
			firstName := strings.TrimSpace(u.FirstName)
			lastName := strings.TrimSpace(u.LastName)
			if firstName == "" && lastName == "" {
				return "Deleted Account"
			}
			return strings.TrimSpace(firstName + " " + lastName)
		}
	case *tg.PeerChat:
		if c, ok := m.Chats[p.ChatID]; ok {
			return strings.TrimSpace(c.Title)
		}
	case *tg.PeerChannel:
		if c, ok := m.Chats[p.ChannelID]; ok {
			return strings.TrimSpace(c.Title)
		}
	}
	return "Unknown"
}

func (m Model) View() string {
	if m.Width == 0 || m.Height == 0 {
		return "Initializing..."
	}

	if m.Error != nil {
		return lipgloss.NewStyle().
			Foreground(m.Theme.Error).
			Width(m.Width).
			Height(m.Height).
			Align(lipgloss.Center, lipgloss.Center).
			Render(fmt.Sprintf("ERROR\n\n%v", m.Error))
	}

	if m.State == StateLoading {
		return lipgloss.NewStyle().
			Width(m.Width).
			Height(m.Height).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Loading chats...")
	}

	// Calculate Responsive Dimensions
	sidebarWidth := m.Width / 4
	if sidebarWidth < 25 {
		sidebarWidth = 25
	}
	if sidebarWidth > 40 {
		sidebarWidth = 40
	}
	
	mainWidth := m.Width - sidebarWidth - 1

	// Sidebar Style (Removed Sidebar Background per request)
	sidebarStyle := lipgloss.NewStyle().
		Width(sidebarWidth).
		Height(m.Height).
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(m.Theme.Dim).
		Background(m.Theme.Background) // Match main background

	// Item Styles
	itemStyle := lipgloss.NewStyle().
		Width(sidebarWidth).
		MaxHeight(1).
		PaddingLeft(1)

	selectedStyle := itemStyle.Copy().
		Foreground(m.Theme.Background).
		Background(m.Theme.Accent).
		Bold(true)

	unselectedStyle := itemStyle.Copy().
		Foreground(m.Theme.Foreground)

	var chatLines []string
	
	end := m.ScrollOffset + m.Height
	if end > len(m.Dialogs) {
		end = len(m.Dialogs)
	}
	
	visibleDialogs := m.Dialogs[m.ScrollOffset:end]

	for i, d := range visibleDialogs {
		absoluteIndex := i + m.ScrollOffset
		if dlg, ok := d.(*tg.Dialog); ok {
			title := m.getTitle(dlg.Peer)
			maxTitleWidth := sidebarWidth - 2
			truncatedTitle := runewidth.Truncate(title, maxTitleWidth, " ")

			// Padding logic to ensure background fills the whole width
			lineText := runewidth.FillRight(truncatedTitle, maxTitleWidth)

			if absoluteIndex == m.SelectedIndex {
				chatLines = append(chatLines, selectedStyle.Render(lineText))
			} else {
				chatLines = append(chatLines, unselectedStyle.Render(lineText))
			}
		}
	}

	sidebar := sidebarStyle.Render(lipgloss.JoinVertical(lipgloss.Left, chatLines...))

	// Main View Styles
	mainStyle := lipgloss.NewStyle().
		Width(mainWidth).
		Height(m.Height).
		Background(m.Theme.Background).
		Foreground(m.Theme.Foreground)

	currentChat := "None"
	if len(m.Dialogs) > 0 {
		currentChat = m.getTitleFromDialog(m.Dialogs[m.SelectedIndex])
	}

	mainContent := lipgloss.NewStyle().
		Width(mainWidth).
		Height(m.Height).
		Align(lipgloss.Center, lipgloss.Center).
		Render(fmt.Sprintf("Chat: %s\n\n(Messages coming soon)\n\nTheme: %s\n[Tab] Cycle Themes | [q] Quit", currentChat, m.Theme.Name))

	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, mainStyle.Render(mainContent))
}

func (m Model) getTitleFromDialog(d tg.DialogClass) string {
	if dlg, ok := d.(*tg.Dialog); ok {
		return m.getTitle(dlg.Peer)
	}
	return "Unknown"
}
