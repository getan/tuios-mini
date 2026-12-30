package terminal

import (
	"github.com/getan/tuios-mini/internal/debuglog"
	"github.com/getan/tuios-mini/vt"
)

// The emulator writes its process-wide diagnostics (XTWINOPS requests) to the
// tuios debug log when TUIOS_DEBUG_INTERNAL=1. Both binaries link this
// package, the daemon included.
func init() { vt.SetDebugLogger(debuglog.Internal{}) }
