package utils

import (
	"crypto/rand"
	"fmt"
	"time"
)

func GenerateInvoiceCode(userID uint) string {
    b := make([]byte, 3)
    _, _ = rand.Read(b)
    ts := time.Now().UTC().Format("20060102")
    return fmt.Sprintf("INV-%s-%d-%X", ts, userID, b)
}


