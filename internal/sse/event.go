package sse

import "bytes"

// Event represents a Server-Sent Event payload.
type Event struct {
	ID    string
	Event string
	Data  []byte
}

func (e Event) Bytes() []byte {
	var buf bytes.Buffer

	if e.ID != "" {
		buf.WriteString("id: ")
		buf.WriteString(e.ID)
		buf.WriteByte('\n')
	}

	if e.Event != "" {
		buf.WriteString("event: ")
		buf.WriteString(e.Event)
		buf.WriteByte('\n')
	}

	for line := range bytes.SplitSeq(e.Data, []byte("\n")) {
		buf.WriteString("data: ")
		buf.Write(line)
		buf.WriteByte('\n')
	}

	buf.WriteByte('\n')

	return buf.Bytes()
}
