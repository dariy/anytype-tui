package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dariy/anytype-tui/internal/tui"
)

func main() {
	port := flag.Int("port", 31009, "gRPC port of the Anytype daemon")
	daemonPath := flag.String("daemon-path", "", "path to anytypeHelper binary (default: bundled path)")
	phrase := flag.String("phrase", "", "mnemonic seed phrase (skips interactive prompt)")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	model := tui.NewAppModel(addr, *daemonPath, *phrase)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		_, err := fmt.Fprintln(os.Stderr, "error:", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}
}
