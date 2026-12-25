package testutil

import (
	"bytes"
	"io"
	"os"
)

// CaptureStdout captures everything written to os.Stdout by fn.
// It is not safe for parallel tests: it swaps the process-global os.Stdout.
func CaptureStdout(fn func()) string {
	return capture(&os.Stdout, fn)
}

// CaptureStderr captures everything written to os.Stderr by fn.
// It is not safe for parallel tests: it swaps the process-global os.Stderr.
func CaptureStderr(fn func()) string {
	return capture(&os.Stderr, fn)
}

// capture drains the pipe while fn runs: a pipe holds about 64 KB, so reading
// only afterwards would block fn forever on a longer output.
func capture(stream **os.File, fn func()) string {
	old := *stream
	r, w, _ := os.Pipe()
	*stream = w
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		io.Copy(&buf, r)
		close(done)
	}()
	fn()
	w.Close()
	*stream = old
	<-done
	return buf.String()
}
