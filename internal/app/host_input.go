package app

import "os"

// HostInput is the reader between the client's terminal and Bubble Tea. It
// stops reading while another program has the terminal, and names the
// terminal that program reads.
type HostInput interface {
	Pause()
	Resume()
	Source() *os.File
}

// UseHostInput makes h the reader of the client's terminal.
func (m *OS) UseHostInput(h HostInput) { m.hostInput = h }
