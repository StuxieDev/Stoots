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
	"slices"
	"testing"
)

func TestEnvPrefixes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		env        map[string]string
		wantHost   string
		wantLegacy []string
	}{
		{
			name:     "stoots prefix",
			env:      map[string]string{"STOOTS_HOST": "stoots.example.org"},
			wantHost: "stoots.example.org",
		},
		{
			name:       "gts prefix still works",
			env:        map[string]string{"GTS_HOST": "gts.example.org"},
			wantHost:   "gts.example.org",
			wantLegacy: []string{"GTS_HOST"},
		},
		{
			name: "stoots prefix wins",
			env: map[string]string{
				"STOOTS_HOST": "stoots.example.org",
				"GTS_HOST":    "gts.example.org",
			},
			wantHost: "stoots.example.org",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Start from neither name set, then set this case's.
			for _, name := range []string{"STOOTS_HOST", "GTS_HOST"} {
				t.Setenv(name, "")
				os.Unsetenv(name)
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			st := NewState()
			if host := st.viper.GetString("host"); host != tc.wantHost {
				t.Errorf("host = %q, want %q", st.viper.GetString("host"), tc.wantHost)
			}

			used := slices.DeleteFunc(slices.Clone(LegacyEnvUsed()), func(n string) bool { return n != "GTS_HOST" })
			if !slices.Equal(used, tc.wantLegacy) {
				t.Errorf("LegacyEnvUsed() = %v, want %v", used, tc.wantLegacy)
			}

			// Getenv reads either name, STOOTS_ first.
			if got := Getenv("HOST"); got != tc.wantHost {
				t.Errorf("Getenv(HOST) = %q, want %q", got, tc.wantHost)
			}
		})
	}
}
