package ports

import "github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"

// ProtocolPrinter lays a protocol out as a PDF. Its errors hold no text of the protocol.
type ProtocolPrinter interface {
	Print(domain.Printed) ([]byte, error)
}
