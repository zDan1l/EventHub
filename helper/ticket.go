package helper

import (
	"crypto/rand"
	"math/big"
)

const ticketCharset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const ticketCodeLength = 6

// GenerateTicketCode menghasilkan kode tiket acak dengan format EVT-XXXXXX.
func GenerateTicketCode() (string, error) {
	b := make([]byte, ticketCodeLength)
	max := big.NewInt(int64(len(ticketCharset)))

	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = ticketCharset[n.Int64()]
	}

	return "EVT-" + string(b), nil
}
