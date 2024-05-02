package cadence

import (
	"crypto/sha256"
	"encoding/hex"
)

// Ledger maintains a rolling hash chain over appended entries.
type Ledger struct {
	head []byte
}

// NewLedger seeds the chain with a domain-separated genesis digest for reproducible audits.
func NewLedger(seed string) Ledger {
	sum := sha256.Sum256([]byte("cadence-anchor:v1:" + seed))
	return Ledger{head: sum[:]}
}

// Append hashes the prior head together with the entry, updates the ledger, and returns the new head as lowercase hex.
func (l *Ledger) Append(entry string) string {
	sum := sha256.Sum256(append(append([]byte{}, l.head...), []byte(entry)...))
	l.head = sum[:]
	return hex.EncodeToString(l.head)
}

// HeadHex exposes the current digest as lowercase hex.
func (l Ledger) HeadHex() string {
	return hex.EncodeToString(l.head)
}


