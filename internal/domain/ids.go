package domain

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

var sequence uint64

func NewID(prefix string) string {
	n := atomic.AddUint64(&sequence, 1)
	return fmt.Sprintf("%s-%d-%d", strings.ToLower(prefix), time.Now().UnixNano(), n)
}
func NormalizeID(value string) string    { return strings.TrimSpace(strings.ToLower(value)) }
func NormalizeLabel(value string) string { return strings.Join(strings.Fields(value), " ") }
