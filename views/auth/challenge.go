package auth

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// SolvedMsg is sent when the mnemonic is submitted.
type SolvedMsg struct{ Err error }

// MnemonicModel is a Bubble Tea model for entering the account mnemonic (seed phrase).
type MnemonicModel struct {
	input  textinput.Model
	errMsg string
	solve  func(mnemonic string) error
}

// NewMnemonicModel creates a model ready to accept a mnemonic seed phrase.
// solve is called when the user submits; it should call RecoverWithMnemonic.
func NewMnemonicModel(solve func(string) error) MnemonicModel {
	ti := textinput.New()
	ti.Placeholder = "word1 word2 word3 …"
	ti.Width = 60
	ti.Focus()
	return MnemonicModel{
		input: ti,
		solve: solve,
	}
}

func (m MnemonicModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m MnemonicModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case SolvedMsg:
		if msg.Err != nil {
			m.errMsg = msg.Err.Error()
			m.input.SetValue("")
			return m, textinput.Blink
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			return m, m.submitCmd()
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m MnemonicModel) submitCmd() tea.Cmd {
	mnemonic := m.input.Value()
	return func() tea.Msg {
		return SolvedMsg{Err: m.solve(mnemonic)}
	}
}

func (m MnemonicModel) View() string {
	s := "Enter your Anytype mnemonic (seed phrase)\n\n"
	s += m.input.View()
	if m.errMsg != "" {
		s += "\n\nError: " + m.errMsg
	}
	return s
}
