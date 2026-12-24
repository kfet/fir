package models

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kfet/fir/pkg/ai"
	"github.com/kfet/fir/pkg/auth"
)

func selectorModels(refs ...[2]string) []*ai.Model {
	out := make([]*ai.Model, len(refs))
	for i, r := range refs {
		out[i] = &ai.Model{Provider: r[0], ID: r[1]}
	}
	return out
}

func TestLatestModel(t *testing.T) {
	all := selectorModels(
		[2]string{"anthropic", "claude-opus-5-9"},
		[2]string{"anthropic", "claude-opus-5-10"},
		[2]string{"anthropic", "claude-opus-5"},
		[2]string{"anthropic", "claude-opus-5-20251101"},
		[2]string{"anthropic", "claude-opus-6-fast"},
		[2]string{"anthropic", "claude-sonnet-7"},
		[2]string{"openrouter", "anthropic/claude-opus-5.8"},
		[2]string{"openai", "gpt-6.1"},
	)
	for sel, want := range map[string]string{
		"anthropic/claude-opus-*":            "anthropic/claude-opus-5-10",
		"Anthropic/Claude-Opus-5-*":          "anthropic/claude-opus-5-10",
		"anthropic/claude-opus-*-fast":       "anthropic/claude-opus-6-fast",
		"anth/opus/latest":                   "anthropic/claude-opus-5-10",
		"anthropic/sonnet/latest":            "anthropic/claude-sonnet-7",
		"openai/gpt/latest":                  "openai/gpt-6.1",
		"openrouter/anthropic/claude-opus-*": "openrouter/anthropic/claude-opus-5.8",
		"open/gpt/latest":                    "", // openrouter or openai
		"nobody/opus/latest":                 "",
		"opus/latest":                        "",
		"anthropic/pus/latest":               "",
		"anthropic/claude-mythos-*":          "",
	} {
		got := ""
		if m := LatestModel(all, sel); m != nil {
			got = m.Provider + "/" + m.ID
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", sel, got, want)
		}
	}
}

// selectorRegistry has one API-key provider with two generations.
func selectorRegistry(t *testing.T) (*ModelRegistry, string) {
	t.Helper()
	const prov = "selectortest"
	store := auth.NewInMemoryAuthStorage(nil)
	if err := store.Set(prov, auth.AuthCredential{Type: auth.CredentialTypeAPIKey, Key: "k"}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"big-one-1", "big-one-2"} {
		ai.RegisterModel(&ai.Model{ID: id, Provider: prov, BaseURL: "https://example.invalid"})
	}
	t.Cleanup(func() { ai.UnregisterProviderModels(prov) })
	return NewModelRegistry(store, ""), prov
}

func TestSelectorsInConfig(t *testing.T) {
	reg, prov := selectorRegistry(t)
	for _, c := range []struct{ provider, id, want string }{
		{prov, "big-one-*", "big-one-2"},
		{prov, "one/latest", "big-one-2"},
		{"", prov + "/big-one-*", "big-one-2"},
		{"", prov + "/big-one-1", "big-one-1"},
		{prov, "big-one-1", "big-one-1"},
		{"", "big-one-1", ""},
		{prov, "", ""},
		{"", "", ""},
	} {
		got := ""
		if m := reg.ResolveModelRef(c.provider, c.id); m != nil {
			got = m.ID
		}
		if got != c.want {
			t.Errorf("ResolveModelRef(%q, %q) = %q, want %q", c.provider, c.id, got, c.want)
		}
	}
	if r := FindInitialModel(FindInitialModelOptions{DefaultProvider: prov, DefaultModelID: "big-one-*", ModelRegistry: reg}); r.Model == nil || r.Model.ID != "big-one-2" {
		t.Errorf("FindInitialModel: %+v", r.Model)
	}
	for _, o := range []ResolveCliModelOptions{
		{CLIModel: prov + "/big-one-*:high"},
		{CLIProvider: prov, CLIModel: "one/latest:high"},
		{CLIProvider: prov, CLIModel: prov + "/one/latest:high"},
	} {
		o.ModelRegistry = reg
		if r := ResolveCliModel(o); r.Error != "" || r.Model == nil || r.Model.ID != "big-one-2" || r.ThinkingLevel != "high" {
			t.Errorf("ResolveCliModel(%+v) = %+v", o, r)
		}
	}
	if r := ResolveCliModel(ResolveCliModelOptions{CLIModel: prov + "/none-*", ModelRegistry: reg}); r.Error == "" {
		t.Error("a selector with no match must fail")
	}
}

type funcLister func() ([]string, error)

func (f funcLister) ListModels(context.Context, string, string) ([]string, error) { return f() }

// A model that the provider lists only after the session started becomes
// available at the next update; a failed update keeps the old list.
func TestUpdateLiveLists(t *testing.T) {
	reg, prov := selectorRegistry(t)
	ids, listErr := []string{"big-one-1"}, error(nil)
	RegisterModelLister(prov, funcLister(func() ([]string, error) { return ids, listErr }))
	t.Cleanup(func() { UnregisterModelLister(prov) })

	changed := make(chan struct{}, 16)
	reg.SetOnChange(func() { changed <- struct{}{} })
	awaitChange := func() {
		t.Helper()
		select {
		case <-changed:
		case <-time.After(20 * time.Second):
			t.Fatal("no change callback")
		}
	}
	latest := func() string {
		m := reg.ResolveModelRef(prov, "big-one-*")
		if m == nil {
			return ""
		}
		return m.ID
	}

	reg.StartLiveModelFetch(context.Background(), "", nil) // no disk cache
	awaitChange()
	if got := latest(); got != "big-one-1" {
		t.Fatalf("before the release: %q", got)
	}

	ids, listErr = nil, errors.New("down")
	reg.updateLiveLists(context.Background())
	if got := latest(); got != "big-one-1" {
		t.Fatalf("a failed update must keep the old list, got %q", got)
	}

	ids, listErr = []string{"big-one-1", "big-one-2"}, nil
	reg.updateLiveLists(context.Background())
	awaitChange()
	if got := latest(); got != "big-one-2" {
		t.Fatalf("after the release: %q", got)
	}

	// Another process fetched: the fresh disk cache is enough.
	dir := t.TempDir()
	reg.liveModelsMu.Lock()
	reg.liveCacheDir = dir
	reg.liveModelsMu.Unlock()
	reg.saveLiveCache(dir, prov, []string{"big-one-1"}, nil)
	reg.updateLiveLists(context.Background())
	awaitChange()
	if got := latest(); got != "big-one-1" {
		t.Fatalf("from the disk cache: %q", got)
	}
}
