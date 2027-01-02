package store

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// savedHandles caches SavedHandle by transcript: the state file is re-read
// only when its size or mtime changes.
var savedHandles sync.Map // transcript path -> savedHandle

type savedHandle struct {
	size   int64
	mtime  time.Time
	handle string
}

// stateHandle is the part of a StateRecord that names the session's handle.
type stateHandle struct {
	State *struct {
		Runtime struct {
			Handle string `json:"handle"`
		} `json:"runtime"`
	} `json:"state"`
}

// SavedHandle returns the handle in sessionFile's latest saved state, or "".
// State files grow to megabytes, so it reads only the last valid line.
func SavedHandle(sessionFile string) string {
	path := StatePath(sessionFile)
	fi, err := os.Stat(path)
	if err != nil {
		migrateLegacyState(sessionFile)
		if fi, err = os.Stat(path); err != nil {
			return ""
		}
	}
	if c, ok := savedHandles.Load(sessionFile); ok {
		if c := c.(savedHandle); c.size == fi.Size() && c.mtime.Equal(fi.ModTime()) {
			return c.handle
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := lastStateHandle(f, fi.Size())
	savedHandles.Store(sessionFile, savedHandle{fi.Size(), fi.ModTime(), h})
	return h
}

// lastStateHandle decodes the handle of the last valid record in a state
// history of the given size, reading backwards from the end.
func lastStateHandle(r io.ReaderAt, size int64) string {
	const firstChunk = 32 << 10
	for n := int64(firstChunk); ; n *= 4 {
		off := max(size-n, 0)
		buf := make([]byte, size-off)
		if _, err := r.ReadAt(buf, off); err != nil && err != io.EOF {
			return ""
		}
		for buf = bytes.TrimSpace(buf); len(buf) > 0; buf = bytes.TrimSpace(buf) {
			i := bytes.LastIndexByte(buf, '\n')
			if h, ok := tailHandle(buf[i+1:]); ok {
				return h
			}
			if i < 0 && off > 0 {
				break // the line starts before the chunk
			}
			var rec stateHandle
			if json.Unmarshal(buf[i+1:], &rec) == nil && rec.State != nil {
				return rec.State.Runtime.Handle
			}
			buf = buf[:i+1]
		}
		if off == 0 {
			return ""
		}
	}
}

// tailHandle decodes runtime.handle from the end of a record, without the
// large fields before it. The handle is near the end of a record, so what
// follows it completes `{"state":{"runtime":{` to valid JSON. A "handle" key
// at any other depth leaves the braces unbalanced, and ok is false.
func tailHandle(line []byte) (handle string, ok bool) {
	i := bytes.LastIndex(line, []byte(`"handle":"`))
	if i < 0 {
		return "", false
	}
	var rec stateHandle
	if json.Unmarshal(append([]byte(`{"state":{"runtime":{`), line[i:]...), &rec) != nil {
		return "", false
	}
	return rec.State.Runtime.Handle, true
}

// EarlierHandle returns the newest handle in sessionFile's state history that
// is bound to sessionFile. Opening a transcript without its handle (e.g. in
// the CLI) saves a state that names none, and the binding stays. It reads the
// whole history, so use it only for a transcript in BoundTranscripts.
func EarlierHandle(agentDir, sessionFile string) string {
	recs := ReadStateHistory(sessionFile)
	for i := len(recs) - 1; i >= 0; i-- {
		var st struct {
			Runtime struct {
				Handle string `json:"handle"`
			} `json:"runtime"`
		}
		if json.Unmarshal(recs[i].State, &st) == nil && st.Runtime.Handle != "" &&
			ResolveHandle(agentDir, st.Runtime.Handle) == sessionFile {
			return st.Runtime.Handle
		}
	}
	return ""
}

// BoundTranscripts returns the set of transcripts some handle points at.
func BoundTranscripts(agentDir string) map[string]bool {
	out := map[string]bool{}
	entries, err := os.ReadDir(handlesDir(agentDir))
	if err != nil {
		return out
	}
	for _, e := range entries {
		if data, err := os.ReadFile(filepath.Join(handlesDir(agentDir), e.Name())); err == nil {
			out[strings.TrimSpace(string(data))] = true
		}
	}
	return out
}
