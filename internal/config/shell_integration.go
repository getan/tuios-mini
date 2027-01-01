package config

// ShellConfig is the [shell] table: how the daemon starts the shells in panes.
// The daemon reads it when it spawns a pane, so a change applies to the next
// pane.
type ShellConfig struct {
	// WarmShells is how many shells the daemon starts ahead of time, so a new
	// pane opens on a prompt that is already drawn. The default is 1; 0 turns
	// it off. See internal/session/warm_pool.go.
	WarmShells *int `toml:"warm_shells"`
}

// DefaultWarmShells is the [shell] warm_shells default.
const DefaultWarmShells = 1

// WarmShellCount is warm_shells, with the default for unset and 0 for a
// negative value.
func (c ShellConfig) WarmShellCount() int {
	if c.WarmShells == nil {
		return DefaultWarmShells
	}
	return max(0, *c.WarmShells)
}

// defaultShellConfig returns the section DefaultConfig carries.
func defaultShellConfig() ShellConfig {
	return ShellConfig{WarmShells: new(DefaultWarmShells)}
}
