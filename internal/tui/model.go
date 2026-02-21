package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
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

	// Data - Global Cache
	Dialogs []tg.DialogClass
	Users   map[int64]tg.UserClass
	Chats   map[int64]tg.ChatClass
	Error   error

	// Data - Conversation
	CurrentMessages []tg.MessageClass

	// UI State
	SelectedIndex int
	ScrollOffset  int
	ThemeIndex    int
	Width         int
	Height        int

	// Input
	TextInput textinput.Model
}

func NewModel(ctx context.Context, client *internal_tg.Client) Model {
	ti := textinput.New()
	ti.Placeholder = "Type a message..."
	ti.Focus()
	ti.CharLimit = 4096

	return Model{
		Theme:     Gruvbox,
		State:     StateLoading,
		Context:   ctx,
		Client:    client,
		Users:     make(map[int64]tg.UserClass),
		Chats:     make(map[int64]tg.ChatClass),
		TextInput: ti,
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

func (m Model) FetchMessages(peer tg.InputPeerClass) tea.Cmd {
	return func() tea.Msg {
		history, err := m.Client.GetHistory(m.Context, peer, 50)
		if err != nil {
			return errorMsg{err}
		}
		return messagesMsg{history}
	}
}

func (m Model) SendMessage(peer tg.InputPeerClass, text string) tea.Cmd {
	return func() tea.Msg {
		_, err := m.Client.Raw.MessagesSendMessage(m.Context, &tg.MessagesSendMessageRequest{
			Peer:     peer,
			Message:  text,
			RandomID: time.Now().UnixNano(),
		})
		if err != nil {
			return errorMsg{err}
		}
		return m.FetchMessages(peer)()
	}
}

type dialogsMsg struct {
	dialogs []tg.DialogClass
	users   []tg.UserClass
	chats   []tg.ChatClass
}

type messagesMsg struct {
	history tg.MessagesMessagesClass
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
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case dialogsMsg:
		m.Dialogs = msg.dialogs
		m.updateMetadata(msg.users, msg.chats)
		m.State = StateChatList
		return m, nil

	case messagesMsg:
		switch h := msg.history.(type) {
		case *tg.MessagesMessages:
			m.CurrentMessages = h.Messages
			m.updateMetadata(h.Users, h.Chats)
		case *tg.MessagesMessagesSlice:
			m.CurrentMessages = h.Messages
			m.updateMetadata(h.Users, h.Chats)
		case *tg.MessagesChannelMessages:
			m.CurrentMessages = h.Messages
			m.updateMetadata(h.Users, h.Chats)
		}
		m.State = StateConversation
		return m, nil

	case errorMsg:
		m.Error = msg.err
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.State = StateChatList
			return m, nil
		case "up", "k":
			if m.State == StateChatList && m.SelectedIndex > 0 {
				m.SelectedIndex--
				m.scroll()
			}
		case "down", "j":
			if m.State == StateChatList && m.SelectedIndex < len(m.Dialogs)-1 {
				m.SelectedIndex++
				m.scroll()
			}
		case "enter":
			if m.State == StateChatList && len(m.Dialogs) > 0 {
				peer := m.getInputPeer(m.Dialogs[m.SelectedIndex])
				if peer != nil {
					return m, m.FetchMessages(peer)
				}
			} else if m.State == StateConversation {
				text := m.TextInput.Value()
				if strings.TrimSpace(text) != "" {
					peer := m.getInputPeer(m.Dialogs[m.SelectedIndex])
					m.TextInput.Reset()
					return m, m.SendMessage(peer, text)
				}
			}
		case "tab":
			themes := GetAllThemes()
			m.ThemeIndex = (m.ThemeIndex + 1) % len(themes)
			m.Theme = themes[m.ThemeIndex]
		}
	}

	if m.State == StateConversation {
		m.TextInput, cmd = m.TextInput.Update(msg)
	}

	return m, cmd
}

func (m *Model) updateMetadata(users []tg.UserClass, chats []tg.ChatClass) {
	for _, u := range users {
		switch user := u.(type) {
		case *tg.User:
			m.Users[user.ID] = user
		}
	}
	for _, c := range chats {
		switch chat := c.(type) {
		case *tg.Chat:
			m.Chats[chat.ID] = chat
		case *tg.Channel:
			m.Chats[chat.ID] = chat
		}
	}
}

func (m Model) getInputPeer(d tg.DialogClass) tg.InputPeerClass {
	dlg, ok := d.(*tg.Dialog)
	if !ok {
		return nil
	}
	switch p := dlg.Peer.(type) {
	case *tg.PeerUser:
		if u, ok := m.Users[p.UserID].(*tg.User); ok {
			return &tg.InputPeerUser{UserID: u.ID, AccessHash: u.AccessHash}
		}
	case *tg.PeerChat:
		return &tg.InputPeerChat{ChatID: p.ChatID}
	case *tg.PeerChannel:
		if c, ok := m.Chats[p.ChannelID].(*tg.Channel); ok {
			return &tg.InputPeerChannel{ChannelID: c.ID, AccessHash: c.AccessHash}
		}
	}
	return nil
}

func (m Model) getTitle(peer tg.PeerClass) string {
	if peer == nil {
		return "System"
	}
	switch p := peer.(type) {
	case *tg.PeerUser:
		if u, ok := m.Users[p.UserID].(*tg.User); ok {
			firstName := strings.TrimSpace(u.FirstName)
			lastName := strings.TrimSpace(u.LastName)
			if firstName == "" && lastName == "" {
				if u.Username != "" {
					return "@" + u.Username
				}
				return "User"
			}
			return strings.TrimSpace(firstName + " " + lastName)
		}
	case *tg.PeerChat:
		if c, ok := m.Chats[p.ChatID].(*tg.Chat); ok {
			return strings.TrimSpace(c.Title)
		}
	case *tg.PeerChannel:
		if c, ok := m.Chats[p.ChannelID].(*tg.Channel); ok {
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

	// 1. Calculate Pane Dimensions
	sidebarWidth := m.Width / 4
	if sidebarWidth < 25 { sidebarWidth = 25 }
	if sidebarWidth > 40 { sidebarWidth = 40 }
	mainWidth := m.Width - sidebarWidth - 1

	// 2. Sidebar View
	sidebarStyle := lipgloss.NewStyle().
		Width(sidebarWidth).
		Height(m.Height).
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(m.Theme.Dim).
		Background(m.Theme.Background)

	itemStyle := lipgloss.NewStyle().Width(sidebarWidth).PaddingLeft(1)
	selectedStyle := itemStyle.Copy().Foreground(m.Theme.Background).Background(m.Theme.Accent).Bold(true)
	unselectedStyle := itemStyle.Copy().Foreground(m.Theme.Foreground)

	var chatLines []string
	visibleHeight := m.Height
	end := m.ScrollOffset + visibleHeight
	if end > len(m.Dialogs) { end = len(m.Dialogs) }
	visibleDialogs := m.Dialogs[m.ScrollOffset:end]

	for i, d := range visibleDialogs {
		absoluteIndex := i + m.ScrollOffset
		if dlg, ok := d.(*tg.Dialog); ok {
			title := m.getTitle(dlg.Peer)
			maxTitleWidth := sidebarWidth - 2
			truncatedTitle := runewidth.Truncate(title, maxTitleWidth, " ")
			lineText := runewidth.FillRight(truncatedTitle, maxTitleWidth)

			if absoluteIndex == m.SelectedIndex {
				chatLines = append(chatLines, selectedStyle.Render(lineText))
			} else {
				chatLines = append(chatLines, unselectedStyle.Render(lineText))
			}
		}
	}
	sidebar := sidebarStyle.Render(lipgloss.JoinVertical(lipgloss.Left, chatLines...))

	// 3. Main View
	mainStyle := lipgloss.NewStyle().
		Width(mainWidth).
		Height(m.Height).
		Background(m.Theme.Background).
		Foreground(m.Theme.Foreground)

	var mainContent string
	if m.State == StateConversation {
		const inputHeight = 3
		historyHeight := m.Height - inputHeight
		if historyHeight < 0 { historyHeight = 0 }

		var messageLines []string
		senderNameStyle := lipgloss.NewStyle().Foreground(m.Theme.Accent).Bold(true).Background(m.Theme.Background)
		messageTextStyle := lipgloss.NewStyle().Foreground(m.Theme.Foreground).Background(m.Theme.Background)

		for i := len(m.CurrentMessages) - 1; i >= 0; i-- {
			msg := m.CurrentMessages[i]
			if msgObj, ok := msg.(*tg.Message); ok {
				senderPeer := msgObj.FromID
				if senderPeer == nil { senderPeer = msgObj.PeerID }
				sender := m.getTitle(senderPeer)
				
				// Wrap each message based on current mainWidth
				wrappedMsg := lipgloss.NewStyle().Width(mainWidth - 4).Render(msgObj.Message)
				lines := strings.Split(wrappedMsg, "\n")
				
				for j, line := range lines {
					if j == 0 {
						messageLines = append(messageLines, senderNameStyle.Render(sender+": ")+messageTextStyle.Render(line))
					} else {
						messageLines = append(messageLines, strings.Repeat(" ", runewidth.StringWidth(sender)+2)+messageTextStyle.Render(line))
					}
				}
			}
		}

		// Only show the most recent lines that fit in historyHeight
		if len(messageLines) > historyHeight {
			messageLines = messageLines[len(messageLines)-historyHeight:]
		}

		historyView := lipgloss.NewStyle().
			Height(historyHeight).
			MaxHeight(historyHeight).
			Width(mainWidth).
			Render(lipgloss.JoinVertical(lipgloss.Left, messageLines...))

		m.TextInput.Width = mainWidth - 4
		inputStyle := lipgloss.NewStyle().
			Width(mainWidth).
			Height(inputHeight).
			PaddingLeft(2).
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(m.Theme.Dim)
		
		inputBox := inputStyle.Render(m.TextInput.View())
		mainContent = lipgloss.JoinVertical(lipgloss.Left, historyView, inputBox)
	} else {
		currentChat := "None"
		if len(m.Dialogs) > 0 {
			currentChat = m.getTitleFromDialog(m.Dialogs[m.SelectedIndex])
		}
		mainContent = lipgloss.NewStyle().
			Width(mainWidth).
			Height(m.Height).
			Align(lipgloss.Center, lipgloss.Center).
			Render(fmt.Sprintf("Chat: %s\n\n[Enter] to view messages\n[Tab] Cycle Themes", currentChat))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, 
		sidebar, 
		mainStyle.MaxHeight(m.Height).Render(mainContent),
	)
}

func (m Model) getTitleFromDialog(d tg.DialogClass) string {
	if dlg, ok := d.(*tg.Dialog); ok {
		return m.getTitle(dlg.Peer)
	}
	return "Unknown"
}
