package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// Offline injected sessions use deterministic material; network handshakes do not.
func sessionPlaintext() []byte { return bapwire.SessionPlaintext() }
