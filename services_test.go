package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// manifest mirrors services.json. Unknown fields are rejected so that a typo
// in a key name fails the test instead of being silently ignored.
type manifest struct {
	Version     int               `json:"version"`
	Description string            `json:"description"`
	Purposes    map[string]string `json:"purposes"`
	Sources     []struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		Vendor   string   `json:"vendor"`
		Purpose  string   `json:"purpose"`
		List     string   `json:"list"`
		RDNS     []string `json:"rdns"`
		ASNNames []string `json:"asn_names"`
		Docs     string   `json:"docs"`
		Notes    string   `json:"notes"`
	} `json:"sources"`
	Agents []struct {
		Token   string   `json:"token"`
		Name    string   `json:"name"`
		Vendor  string   `json:"vendor"`
		Purpose string   `json:"purpose"`
		Sources []string `json:"sources"`
		Docs    string   `json:"docs"`
		Notes   string   `json:"notes"`
	} `json:"agents"`
	Ignore []struct {
		Match string `json:"match"`
		Notes string `json:"notes"`
	} `json:"ignore"`
}

func TestServicesManifest(t *testing.T) {
	f, err := os.Open("services.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()

	var m manifest
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("services.json: %v", err)
	}

	if m.Version != 1 {
		t.Errorf("version = %d, want 1", m.Version)
	}

	if len(m.Purposes) == 0 {
		t.Fatal("no purposes defined")
	}

	sourceVendor := map[string]string{}
	for _, s := range m.Sources {
		if s.ID == "" || s.Name == "" || s.Vendor == "" {
			t.Errorf("source %q: id, name and vendor are required", s.ID)
		}
		if _, dup := sourceVendor[s.ID]; dup {
			t.Errorf("source %q: duplicate id", s.ID)
		}
		sourceVendor[s.ID] = s.Vendor

		if _, ok := m.Purposes[s.Purpose]; !ok {
			t.Errorf("source %q: unknown purpose %q", s.ID, s.Purpose)
		}
		if s.List == "" && len(s.RDNS) == 0 && len(s.ASNNames) == 0 {
			t.Errorf("source %q: needs at least one of list, rdns or asn_names", s.ID)
		}
		if s.List != "" {
			if s.List != filepath.Base(s.List) {
				t.Errorf("source %q: list %q must be a file name in lists/", s.ID, s.List)
			} else if _, err := os.Stat(filepath.Join("lists", s.List)); err != nil {
				t.Errorf("source %q: %v", s.ID, err)
			}
		}
		for _, suffix := range s.RDNS {
			if !strings.HasPrefix(suffix, ".") || suffix != strings.ToLower(suffix) {
				t.Errorf("source %q: rdns suffix %q must be lowercase and start with a dot", s.ID, suffix)
			}
		}
		for _, asn := range s.ASNNames {
			if asn != strings.ToLower(asn) {
				t.Errorf("source %q: asn name %q must be lowercase", s.ID, asn)
			}
		}
	}

	tokens := map[string]bool{}
	for _, a := range m.Agents {
		if a.Token == "" || a.Token != strings.TrimSpace(a.Token) {
			t.Errorf("agent %q: token must be non-empty without surrounding spaces", a.Token)
		}
		// Tokens match case-insensitively, so they must be unique that way too.
		lc := strings.ToLower(a.Token)
		if tokens[lc] {
			t.Errorf("agent %q: duplicate token (case-insensitive)", a.Token)
		}
		tokens[lc] = true

		if _, ok := m.Purposes[a.Purpose]; !ok {
			t.Errorf("agent %q: unknown purpose %q", a.Token, a.Purpose)
		}
		if a.Sources == nil {
			t.Errorf("agent %q: sources must be present (use [] when unverifiable)", a.Token)
		}
		for _, id := range a.Sources {
			vendor, ok := sourceVendor[id]
			if !ok {
				t.Errorf("agent %q: unknown source %q", a.Token, id)
				continue
			}
			// An agent verifies against its own vendor's lists only.
			if vendor != a.Vendor {
				t.Errorf("agent %q: vendor %q differs from source %q vendor %q", a.Token, a.Vendor, id, vendor)
			}
		}
	}

	matches := map[string]bool{}
	for _, ig := range m.Ignore {
		if ig.Match == "" || ig.Match != strings.TrimSpace(ig.Match) {
			t.Errorf("ignore %q: match must be non-empty without surrounding spaces", ig.Match)
		}
		lc := strings.ToLower(ig.Match)
		if matches[lc] {
			t.Errorf("ignore %q: duplicate match (case-insensitive)", ig.Match)
		}
		matches[lc] = true
		if ig.Notes == "" {
			t.Errorf("ignore %q: notes are required (say which client sends it)", ig.Match)
		}
	}
}
