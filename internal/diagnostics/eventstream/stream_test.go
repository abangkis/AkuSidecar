package eventstream

import (
	"io"
	"slices"
	"strings"
	"testing"
)

func TestLinesBoundsAnUnterminatedRecordAndRecoversAtDelimiter(t *testing.T) {
	var lines []string
	writer := &lineWriter{limit: 4, consume: func(line []byte) { lines = append(lines, string(line)) }}
	for _, fragment := range []string{"ab", "cd", strings.Repeat("x", 8000), "tail"} {
		io.WriteString(writer, fragment)
		if len(writer.line) > writer.limit {
			t.Fatal("partial record exceeded byte limit")
		}
	}
	io.WriteString(writer, "\nabcd\nef\n")
	if !slices.Equal(lines, []string{"abcd", "ef"}) {
		t.Fatalf("unexpected frames: %q", lines)
	}
}
