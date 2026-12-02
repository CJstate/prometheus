package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"testing"
)

type shortCallWriter struct {
	buf bytes.Buffer
}

func (w *shortCallWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n := len(p) - 1
	w.buf.Write(p[:n])
	return n, nil
}

func TestTarGzFileWriterShortWrite(t *testing.T) {
	sw := &shortCallWriter{}
	w := &tarGzFileWriter{tarWriter: tar.NewWriter(sw)}
	err := w.write("f", []byte("payload"))
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("write: got %v, want io.ErrShortWrite", err)
	}
}
