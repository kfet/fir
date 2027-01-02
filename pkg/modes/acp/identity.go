package acp

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/kfet/fir/pkg/session/store"
)

// identities maps transcripts to session ids and back (see ids.go for what an
// id is). It caches directory scans, so make one per request.
type identities struct {
	pa    *firAgent
	dirs  map[string]map[string]string // dir -> handle -> newest transcript naming it
	bound map[string]bool              // transcripts some handle points at
}

func (pa *firAgent) identities() *identities {
	return &identities{pa: pa, dirs: map[string]map[string]string{}}
}

// savedHandle returns the handle the transcript at path was last saved under,
// or "". A handle that is a transcript path with a UUID comes from an old
// build; the UUID replaced it, so it does not count. Read-only stores hold
// the handles of other hosts, which mean nothing here.
func (x *identities) savedHandle(path string) string {
	if _, ro := store.ReadOnlyStoreFor(path); ro {
		return ""
	}
	h := store.SavedHandle(path)
	if h == "" && x.pa.agentDir != "" {
		if x.bound == nil {
			x.bound = store.BoundTranscripts(x.pa.agentDir)
		}
		if x.bound[path] {
			h = store.EarlierHandle(x.pa.agentDir, path)
		}
	}
	if isPathSessionID(h) && sessionUUIDFromPath(h) != "" {
		return ""
	}
	return h
}

// newestNaming returns the newest transcript in dir whose saved state names
// handle, or "" when there is none or the newest one was deleted.
func (x *identities) newestNaming(handle, dir string) string {
	return undeleted(x.index(dir)[handle])
}

// index is handleIndex(dir), cached.
func (x *identities) index(dir string) map[string]string {
	idx, ok := x.dirs[dir]
	if !ok {
		idx = handleIndex(dir)
		x.dirs[dir] = idx
	}
	return idx
}

func undeleted(path string) string {
	if strings.HasSuffix(path, deletedSuffix) {
		return ""
	}
	return path
}

// handleIndex maps each handle named by a saved state in dir to the newest
// transcript naming it. A deleted transcript keeps its suffix: it still
// counts as the newest, or the handle would fall back to its ancestor.
func handleIndex(dir string) map[string]string {
	idx := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return idx
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && store.IsTranscriptName(strings.TrimSuffix(e.Name(), deletedSuffix)) {
			names = append(names, e.Name())
		}
	}
	handles := make([]string, len(names))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			handles[i] = store.SavedHandle(filepath.Join(dir, strings.TrimSuffix(n, deletedSuffix)))
		}()
	}
	wg.Wait()
	// Names start with the creation time, so a later match is newer.
	for i, h := range handles {
		if h != "" {
			idx[h] = filepath.Join(dir, names[i])
		}
	}
	return idx
}

// holder returns the transcript handle means now: the bound one or, when the
// binding is lost, the newest in dir that names it.
func (x *identities) holder(handle, dir string) string {
	if t := store.ResolveHandle(x.pa.agentDir, handle); t != "" {
		return t
	}
	return x.newestNaming(handle, dir)
}

// idOf returns the one session id of the transcript at path: its handle when
// that handle means this transcript, else its own UUID. When the UUID is
// itself a handle that has moved on (a fork, or a session first opened by
// UUID, that was then handed off), it returns the file name without .jsonl.
func (x *identities) idOf(path string) string {
	dir := filepath.Dir(path)
	saved := x.savedHandle(path)
	if saved != "" && x.holder(saved, dir) == path {
		return saved
	}
	own := sessionUUIDFromPath(path)
	if own == "" {
		own = path // no UUID in the file name: the path is all there is
	}
	h := store.ResolveHandle(x.pa.agentDir, own)
	if h == "" && saved == own {
		h = x.newestNaming(own, dir)
	}
	if h == "" || h == path {
		return own
	}
	return transcriptStem(path)
}

// transcriptStem is the transcript's file name without .jsonl.
func transcriptStem(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".jsonl")
}

// resolve returns the session id and the transcript that a client means by
// id, which can be a handle, a transcript UUID, a transcript file name
// without .jsonl, or a transcript path. transcript is "" when nothing on
// disk matches. A path to a file that is not a transcript never matches.
func (x *identities) resolve(id, cwd string) (canonical, transcript string) {
	if isPathSessionID(id) {
		return x.resolvePath(id, cwd)
	}
	pa := x.pa
	if t := pa.resolveTranscript(id); t != "" {
		// Older builds could bind two handles to one transcript. The one
		// saved last is the session's.
		if s := x.savedHandle(t); s != "" && s != id {
			if cur := x.holder(s, filepath.Dir(t)); cur != "" {
				return s, cur
			}
		}
		return id, t
	}
	t := pa.ids.file(id)
	if !fileExists(t) {
		t = resolveSessionByUUID(id, resolveAgentDir(), cwd)
	}
	if t == "" {
		return id, ""
	}
	if x.savedHandle(t) != "" {
		if cur := x.newestNaming(id, filepath.Dir(t)); cur != "" {
			return id, cur
		}
	}
	return x.idOf(t), t
}

func (x *identities) resolvePath(id, cwd string) (canonical, transcript string) {
	if !store.IsTranscriptName(filepath.Base(id)) {
		return id, ""
	}
	own := sessionUUIDFromPath(id)
	t := x.pa.resolveTranscript(id) // old builds bound path ids
	if t == "" {
		if abs, err := filepath.Abs(id); err == nil && isValidSessionPath(abs, resolveAgentDir()) && isRegularFile(abs) {
			t = abs
		}
	}
	if t == "" {
		if own == "" {
			return id, ""
		}
		return x.resolve(own, cwd) // moved, e.g. to an archive
	}
	canonical = x.idOf(t)
	// The path of a transcript whose UUID is a handle that has moved on
	// names that session, so it opens the current transcript.
	if u := sessionUUIDFromPath(t); u != "" && canonical == transcriptStem(t) && x.savedHandle(t) != canonical {
		if cur := x.holder(u, filepath.Dir(t)); cur != "" {
			return x.idOf(cur), cur
		}
	}
	return canonical, t
}

// newestAnywhere finds a lost binding: the newest transcript in cwd's project
// directory whose saved state names handle, else in any project directory.
func (x *identities) newestAnywhere(handle, cwd string) string {
	if x.pa.agentDir == "" || handle == "" {
		return ""
	}
	if cwd != "" {
		if t := x.newestNaming(handle, store.SessionDirForCwd(x.pa.agentDir, cwd)); t != "" {
			return t
		}
	}
	root := store.SessionsDir(x.pa.agentDir)
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	best := ""
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if t := x.index(filepath.Join(root, e.Name()))[handle]; t != "" && (best == "" || filepath.Base(t) > filepath.Base(best)) {
			best = t
		}
	}
	return undeleted(best)
}

// canonicalID returns the session id that a client-supplied id means. Live
// sessions and ids this connection already uses need no disk access.
func (pa *firAgent) canonicalID(id, cwd string) string {
	if pa.lookupSession(id) != nil {
		return id
	}
	if c := pa.ids.aliased(id); c != "" {
		return c
	}
	canonical, transcript := pa.identities().resolve(id, cwd)
	if canonical != id {
		pa.ids.note(id, canonical, transcript)
	}
	return canonical
}

func isRegularFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}
