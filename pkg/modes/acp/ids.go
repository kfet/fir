package acp

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	acpsdk "github.com/coder/acp-go-sdk"
	"github.com/google/uuid"
)

// Session identity on the ACP wire.
//
// A session's one canonical id is the bare UUID that names its transcript
// (<timestamp>_<uuid>.jsonl). session/new, list, resume, load, fork and every
// session/update use it. Older fir builds handed out the transcript path from
// session/list, and clients persisted it, so a path is still accepted as input
// forever: the dispatcher normalises it to the UUID before any handler runs,
// so one session can never be live under two keys. The path a client sent is
// kept as (a) a lookup hint, so the exact file it named is opened, and (b) a
// per-connection alias, so that session's responses and notifications go out
// under the id the client used. The cwd is only a lookup hint and list filter,
// never part of identity.

// isPathSessionID reports whether id is a transcript path rather than a UUID.
func isPathSessionID(id string) bool {
	return strings.Contains(id, string(filepath.Separator)) || strings.Contains(id, ".jsonl")
}

// sessionUUIDFromPath returns the UUID in a <timestamp>_<uuid>.jsonl file
// name, or "" when the name carries none.
func sessionUUIDFromPath(path string) string {
	name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	if i := strings.LastIndexByte(name, '_'); i >= 0 {
		name = name[i+1:]
	}
	if _, err := uuid.Parse(name); err != nil {
		return ""
	}
	return name
}

// canonicalSessionID maps a client-supplied id to the canonical UUID. Ids
// that are not paths, and paths with no UUID in the name, are returned as is.
func canonicalSessionID(id string) string {
	if !isPathSessionID(id) {
		return id
	}
	if u := sessionUUIDFromPath(id); u != "" {
		return u
	}
	return id
}

// sessionIDs holds the per-connection path aliases and lookup hints. The zero
// value is ready to use.
type sessionIDs struct {
	mu      sync.Mutex
	aliases map[string]string // uuid -> path id the client uses
	hints   map[string]string // uuid -> path the client last named
	n       atomic.Int32      // len(aliases); lets outbound skip work
}

// note records what the client called a session. A path id becomes the
// session's alias and lookup hint; the bare UUID clears the alias (the client
// has switched to canonical ids).
func (s *sessionIDs) note(clientID, canonical string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if clientID == canonical {
		if _, ok := s.aliases[canonical]; ok {
			delete(s.aliases, canonical)
			s.n.Store(int32(len(s.aliases)))
		}
		return
	}
	if s.aliases == nil {
		s.aliases = map[string]string{}
		s.hints = map[string]string{}
	}
	s.aliases[canonical] = clientID
	s.hints[canonical] = clientID
	s.n.Store(int32(len(s.aliases)))
}

// drop forgets id's alias and hint (the session is released or deleted).
func (s *sessionIDs) drop(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.aliases, id)
	delete(s.hints, id)
	s.n.Store(int32(len(s.aliases)))
}

// hint returns the transcript path the client last named for id, or "".
func (s *sessionIDs) hint(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hints[id]
}

// alias returns the id the client uses for canonical id.
func (s *sessionIDs) alias(id string) string {
	if s.n.Load() == 0 {
		return id
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if a, ok := s.aliases[id]; ok {
		return a
	}
	return id
}

// inbound normalises a request's top-level sessionId to the canonical UUID
// and records any path alias. Params without a string sessionId pass through.
func (s *sessionIDs) inbound(params json.RawMessage) json.RawMessage {
	if !strings.Contains(string(params), `"sessionId"`) {
		return params
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(params, &m); err != nil {
		return params
	}
	var id string
	if err := json.Unmarshal(m["sessionId"], &id); err != nil || id == "" {
		return params
	}
	canonical := canonicalSessionID(id)
	s.note(id, canonical)
	if canonical == id {
		return params
	}
	m["sessionId"], _ = json.Marshal(canonical) // a string: cannot fail
	out, err := json.Marshal(m)
	if err != nil {
		return params
	}
	return out
}

// outbound rewrites the top-level sessionId of an outgoing message to the id
// the client uses for that session. With no aliases it is a no-op.
func (s *sessionIDs) outbound(v any) any {
	if v == nil || s.n.Load() == 0 {
		return v
	}
	if n, ok := v.(acpsdk.SessionNotification); ok {
		n.SessionId = acpsdk.SessionId(s.alias(string(n.SessionId)))
		return n
	}
	raw, err := json.Marshal(v)
	if err != nil || !strings.Contains(string(raw), `"sessionId"`) {
		return v
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return v
	}
	var id string
	if err := json.Unmarshal(m["sessionId"], &id); err != nil || id == "" {
		return v
	}
	a := s.alias(id)
	if a == id {
		return v
	}
	m["sessionId"], _ = json.Marshal(a)
	return m
}
