package tui

import (
	db "echo/db/repository"
	"echo/services"
	"echo/tui/keymaps"
	"echo/tui/messages"
	"echo/workers"
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type RootModel struct {
	activeRoute     route
	currentMode     mode
	Routes          []tea.Model
	isAuthenticated bool
	userService     *services.UserService
	quiting         bool
}

func InitialRootModel(userRepo db.UserRepository, hubReqChan chan workers.ClientHubReq) RootModel {
	return RootModel{
		activeRoute:     Auth,
		currentMode:     Nav,
		Routes:          []tea.Model{InitialAuthModel(), InitChatModel(hubReqChan)},
		isAuthenticated: false,
		userService:     services.NewUserService(userRepo),
		quiting:         false,
	}
}

func (m RootModel) Init() tea.Cmd {
	var cmds []tea.Cmd
	for _, route := range m.Routes {
		cmds = append(cmds, route.Init())
	}

	cmds = append(cmds, tea.RequestWindowSize)
	return tea.Batch(cmds...)
}

func (m RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd = nil
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		var cmds []tea.Cmd = nil
		for routeidx, route := range m.Routes {
			m.Routes[routeidx], cmd = route.Update(msg)
			cmds = append(cmds, cmd)
		}
		debug.print(func() {
			fmt.Println("window size event")
		})
		return m, tea.Batch(cmds...)
	case messages.SignUpAttemptMsg:
		cmd := m.signUp(msg.Username, msg.Passwords)
		return m, cmd
	case messages.SignInAttemptMsg:
		cmd := m.signIn(msg.Username, msg.Password)
		return m, cmd
	case messages.AuthFailedMsg:
		if m.activeRoute == Auth {
			m.Routes[m.activeRoute], cmd = m.Routes[m.activeRoute].Update(msg)
		}
		return m, cmd
	case messages.AuthSuccessMsg:
		if m.activeRoute == Auth {
			m.isAuthenticated = true
			m.Routes[m.activeRoute], cmd = m.Routes[m.activeRoute].Update(msg)
		}
		return m, cmd
	case messages.AccessChatMsg:
		if m.isAuthenticated {
			m.activeRoute = Chat
			keymaps.AuthKeyMaps.Deactivate()
			keymaps.ChatKeyMaps.Activate()
			m.Routes[m.activeRoute], cmd = m.Routes[m.activeRoute].Update(msg)
		}
		return m, cmd
	case messages.LogoutMsg:
		m.Routes[m.activeRoute], cmd = m.Routes[m.activeRoute].Update(msg)
		m.isAuthenticated = false
		m.activeRoute = Auth
		keymaps.ChatKeyMaps.Deactivate()
		keymaps.AuthKeyMaps.Activate()
		m.Routes[m.activeRoute], cmd = m.Routes[m.activeRoute].Update(msg)
		return m, cmd
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keymaps.GlobalKeyMaps.Quit):
			m.quiting = true
			return m, tea.Quit
		default:
			m.Routes[m.activeRoute], cmd = m.Routes[m.activeRoute].Update(msg)
			return m, cmd
		}
	default:
		m.Routes[m.activeRoute], cmd = m.Routes[m.activeRoute].Update(msg)
		return m, cmd
	}
}

func (m RootModel) signUp(username string, passwords []string) tea.Cmd {
	return func() tea.Msg {

		if len(username) < 1 {
			return messages.AuthFailedMsg{
				Reason:      "You can't be nameless, put a username already -_-",
				DebugReason: "username too short",
			}
		}
		if passwords[0] != passwords[1] {
			return messages.AuthFailedMsg{
				Reason:      "Passwords dont match, use your fingers properly",
				DebugReason: "password too short",
			}
		}
		if len(passwords[0]) < 7 {
			return messages.AuthFailedMsg{
				Reason:      "Size does matter in passwords, it need to be at least 7 characters long",
				DebugReason: "passwords dont match",
			}
		}

		return m.userService.SignUp(username, passwords[0])
	}
}

func (m RootModel) signIn(username, password string) tea.Cmd {
	return func() tea.Msg {

		if len(username) < 1 || len(password) < 1 {
			return messages.AuthFailedMsg{
				Reason: "You aren't expecting to get access without credentials, are u?",
			}
		}

		return m.userService.SignIn(username, password)
	}
}

func (m RootModel) View() tea.View {
	if m.quiting {
		return tea.NewView("byeee!\n")
	}
	debug.print(func() {
		fmt.Println("current view:", "'", m.Routes[m.activeRoute].View(), "'")
		fmt.Println("\nactive route: ", m.activeRoute)
	})
	v := m.Routes[m.activeRoute].View()

	v.AltScreen = true
	v.ReportFocus = true
	v.WindowTitle = "Echo chat"
	return v
}
