// Stoots
// Copyright (C) StuxieDev hello@stuxie.dev
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUseLegacyPath(t *testing.T) {
	root := t.TempDir()
	def := filepath.Join(root, "stoots", "storage")
	legacy := filepath.Join(root, "gotosocial", "storage")
	mkdir := func(p string) {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fill := func(p string) {
		mkdir(p)
		if err := os.WriteFile(filepath.Join(p, "sqlite.db"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(current string) (string, bool) {
		got := current
		used := useLegacyPath(func() string { return got }, func(v string) { got = v }, def, legacy)
		return got, used
	}

	// Nothing at the old location: stay on the default.
	if got, used := run(def); used || got != def {
		t.Fatalf("no legacy data: got %q, used %v", got, used)
	}

	// Old location has data, default is missing: use the old location.
	fill(legacy)
	if got, used := run(def); !used || got != legacy {
		t.Fatalf("legacy data, no default: got %q, used %v", got, used)
	}

	// Default exists but is empty (as in the container): still use the old location.
	mkdir(def)
	if got, used := run(def); !used || got != legacy {
		t.Fatalf("legacy data, empty default: got %q, used %v", got, used)
	}

	// Default has data: keep it.
	fill(def)
	if got, used := run(def); used || got != def {
		t.Fatalf("both have data: got %q, used %v", got, used)
	}

	// Admin set a path themselves: never touch it.
	custom := filepath.Join(root, "custom")
	if got, used := run(custom); used || got != custom {
		t.Fatalf("custom path: got %q, used %v", got, used)
	}
}
