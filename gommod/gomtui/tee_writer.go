package gomtui

import "os"

// TeeWriter wraps an *os.File, writing all bytes to both the underlying file
// and a log file. This is useful for capturing the raw escape sequences that
// BubbleTea sends to the terminal.
type TeeWriter struct {
	file *os.File // real output (e.g. os.Stdout)
	log  *os.File // log file
}

// NewTeeWriter creates a TeeWriter that writes to both output and logPath.
func NewTeeWriter(output *os.File, logPath string) (tw *TeeWriter, err error) {
	var logFile *os.File

	logFile, err = os.Create(logPath)
	if err != nil {
		goto end
	}
	tw = &TeeWriter{
		file: output,
		log:  logFile,
	}
end:
	return tw, err
}

// Write writes p to both the real output and the log file.
func (w *TeeWriter) Write(p []byte) (n int, err error) {
	n, err = w.file.Write(p)
	if err != nil {
		goto end
	}
	_, err = w.log.Write(p[:n])
end:
	return n, err
}

// Read delegates to the underlying output file. Required to satisfy
// charm.land/x/term.File (io.ReadWriteCloser + Fd) so BubbleTea recognizes
// the output as a TTY.
func (w *TeeWriter) Read(p []byte) (int, error) {
	return w.file.Read(p)
}

// Fd returns the file descriptor of the underlying output file. This preserves
// BubbleTea's TTY detection which checks for an Fd() method.
func (w *TeeWriter) Fd() uintptr {
	return w.file.Fd()
}

// Close closes the log file. The underlying output file is not closed.
func (w *TeeWriter) Close() error {
	return w.log.Close()
}
