package emit

import (
	"bufio"
	"io"
)

// Txt writes one word per line.
type Txt struct{}

func (Txt) Filename(base string) string { return base + ".txt" }

func (Txt) Write(w io.Writer, d Data) error {
	bw := bufio.NewWriter(w)
	for _, word := range d.Words {
		bw.WriteString(word)
		bw.WriteByte('\n')
	}
	return bw.Flush()
}
