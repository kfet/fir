package mcp

import (
	"reflect"
	"testing"
)

func TestManager_DeferredServers(t *testing.T) {
	m := NewManager(map[string]ServerConfig{
		"a": {Command: "x", Deferred: true},
		"b": {Command: "x"},
		"c": {Command: "x", Deferred: true, Disabled: true},
	}, false)
	if got, want := m.DeferredServers(), map[string]bool{"a": true}; !reflect.DeepEqual(got, want) {
		t.Fatalf("DeferredServers = %v, want %v", got, want)
	}
}
