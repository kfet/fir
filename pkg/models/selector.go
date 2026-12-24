package models

import (
	"strconv"
	"strings"

	"github.com/kfet/fir/pkg/ai"
)

// latestSuffix ends the short selector form, provider/family/latest.
const latestSuffix = "/latest"

// maxVersionDigits is the longest digit run that is a version part. A
// longer run is a date (20251101, 2025) or a build stamp (0613).
const maxVersionDigits = 3

// IsSelector reports whether s selects the newest model of a family instead
// of naming one model. See LatestModel for the two forms.
func IsSelector(s string) bool {
	return strings.Contains(s, "*") || strings.HasSuffix(strings.ToLower(s), latestSuffix)
}

// LatestModel returns the model with the highest version that matches the
// selector, or nil. Case is ignored. The two forms are:
//
//   - "anthropic/claude-opus-*": provider/id with one '*' where the version
//     is. "anthropic/claude-opus-5-*" stays on 5.x.
//   - "anthropic/opus/latest": provider, family, "latest". The provider may
//     be a prefix that fits one provider only ("anth"). The family is the end
//     of the id before the version ("opus" ~ claude-opus-5-6).
//
// The version is digit runs of 1 to 3 digits joined by '-' or '.', compared
// as numbers: 5.10 is newer than 5.9. Thus dated ids and variants (-fast,
// -thinking) never match, unless the selector itself names the variant.
//
// aside.py (_latest_model) and acp-kit (command.LatestModel) use the same rules.
func LatestModel(all []*ai.Model, selector string) *ai.Model {
	version := selectorMatcher(all, strings.ToLower(selector))
	var best *ai.Model
	var bestV []int
	for _, m := range all {
		v := version(strings.ToLower(m.Provider), strings.ToLower(m.ID))
		if v != nil && (best == nil || ai.CompareGenerations(v, bestV) > 0) {
			best, bestV = m, v
		}
	}
	return best
}

// ResolveModelRef finds the model a configured provider and id name. The id
// may be a selector. With an empty provider, the id carries it:
// "anthropic/claude-opus-*". It returns nil when nothing matches.
func (r *ModelRegistry) ResolveModelRef(provider, id string) *ai.Model {
	if provider == "" {
		var ok bool
		if provider, id, ok = strings.Cut(id, "/"); !ok {
			return nil
		}
	}
	if provider == "" || id == "" {
		return nil
	}
	if IsSelector(id) {
		return LatestModel(r.GetAvailable(), provider+"/"+id)
	}
	return r.Find(provider, id)
}

// selectorMatcher returns the function that gives the version of a
// lower-case provider and id, or nil when they do not match the selector.
func selectorMatcher(all []*ai.Model, sel string) func(provider, id string) []int {
	none := func(string, string) []int { return nil }
	if before, after, ok := strings.Cut(sel, "*"); ok {
		return func(provider, id string) []int {
			rest, ok := strings.CutPrefix(provider+"/"+id, before)
			if !ok {
				return nil
			}
			if rest, ok = strings.CutSuffix(rest, after); !ok {
				return nil
			}
			return parseSelectorVersion(rest)
		}
	}
	prov, family, ok := strings.Cut(strings.TrimSuffix(sel, latestSuffix), "/")
	if !ok || prov == "" || family == "" {
		return none
	}
	if prov = findSelectorProvider(all, prov); prov == "" {
		return none
	}
	return func(provider, id string) []int {
		// The leading '-' makes the family start at a name boundary.
		i := strings.LastIndex("-"+id, "-"+family+"-")
		if provider != prov || i < 0 {
			return nil
		}
		return parseSelectorVersion(id[i+len(family)+1:])
	}
}

// findSelectorProvider returns the lower-case provider that q names: the
// exact one, else the only one that starts with q, else "".
func findSelectorProvider(all []*ai.Model, q string) string {
	found, ambiguous := "", false
	for _, m := range all {
		p := strings.ToLower(m.Provider)
		if p == q {
			return p
		}
		if strings.HasPrefix(p, q) && p != found {
			ambiguous = found != ""
			found = p
		}
	}
	if ambiguous {
		return ""
	}
	return found
}

// parseSelectorVersion reads 5, 5-6 or 5.6. It returns nil for anything else.
func parseSelectorVersion(s string) []int {
	var v []int
	for _, part := range strings.Split(strings.ReplaceAll(s, "-", "."), ".") {
		if part == "" || len(part) > maxVersionDigits || strings.Trim(part, "0123456789") != "" {
			return nil
		}
		n, _ := strconv.Atoi(part) // at most 3 digits: cannot fail
		v = append(v, n)
	}
	return v
}
