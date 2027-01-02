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
// A session's one id is its handle: the id session/new returned, which core
// keeps bound to the session's current transcript (store.BindHandle). The
// UUID that names a transcript (<timestamp>_<uuid>.jsonl) is storage: after a
// handoff the handle means the new transcript, and the old one keeps only its
// own UUID. A transcript no handle means (a CLI session, the ancestor left by
// a handoff) has its own UUID as id. identity.go maps between the two.
//
// Clients also hold older ids: transcript UUIDs and transcript paths that
// session/list returned in earlier builds. The dispatcher normalises every
// incoming id before any handler runs, so one transcript can never be live
// under two keys. The id a client sent is kept as a per-connection alias: the
// session's responses and notifications go out under it, and it keeps meaning
// that session after a handoff. The cwd is only a lookup hint and list filter,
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

// sessionIDs holds the per-connection aliases and lookup hints. The zero
// value is ready to use.
type sessionIDs struct {
	mu      sync.Mutex
	aliases map[string]string // session id -> other id the client uses
	hints   map[string]string // session id -> id the client last used for it
	files   map[string]string // session id -> transcript that id named
	n       atomic.Int32      // len(aliases); lets outbound skip work
}

// note records that the client called a session by clientID, which named
// transcript. Another id than the canonical one becomes the session's alias
// and lookup hint; the canonical one clears the alias (the client has
// switched).
func (s *sessionIDs) note(clientID, canonical, transcript string) {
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
		s.files = map[string]string{}
	}
	s.aliases[canonical] = clientID
	s.hints[canonical] = clientID
	s.files[canonical] = transcript
	s.n.Store(int32(len(s.aliases)))
}

// aliased returns the session id for which clientID is the current alias, or
// "".
func (s *sessionIDs) aliased(clientID string) string {
	if s.n.Load() == 0 {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for canonical, a := range s.aliases {
		if a == clientID {
			return canonical
		}
	}
	return ""
}

// drop forgets id's alias and hint (the session is released or deleted).
func (s *sessionIDs) drop(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.aliases, id)
	delete(s.hints, id)
	delete(s.files, id)
	s.n.Store(int32(len(s.aliases)))
}

// hint returns the id the client last used for id, or "".
func (s *sessionIDs) hint(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hints[id]
}

// file returns the transcript the client last named for id, or "".
func (s *sessionIDs) file(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.files[id]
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

// inboundParams normalises a request's top-level sessionId to the session's
// one id and records any alias. Params without a string sessionId pass
// through.
func (pa *firAgent) inboundParams(params json.RawMessage) json.RawMessage {
	if !strings.Contains(string(params), `"sessionId"`) {
		return params
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(params, &m); err != nil {
		return params
	}
	var id, cwd string
	if err := json.Unmarshal(m["sessionId"], &id); err != nil || id == "" {
		return params
	}
	_ = json.Unmarshal(m["cwd"], &cwd) // optional lookup hint
	canonical := pa.canonicalID(id, cwd)
	if canonical == id {
		pa.ids.note(id, id, "")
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
