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
	"strings"
)

const (
	// EnvPrefix starts the name of every environment
	// variable Stoots reads: flag 'some-flag-name' is
	// set by the variable STOOTS_SOME_FLAG_NAME.
	EnvPrefix = "STOOTS_"

	// LegacyEnvPrefix is GoToSocial's prefix. Servers moving
	// to Stoots can keep their GTS_ variables: each one is
	// used as its STOOTS_ name, unless that is set too.
	LegacyEnvPrefix = "GTS_"
)

var legacyEnvUsed []string

// adoptLegacyEnv sets STOOTS_X from GTS_X for every GTS_ environment
// variable whose STOOTS_ name isn't set, so both prefixes work and
// STOOTS_ wins when a setting has both. It's safe to call again.
func adoptLegacyEnv() {
	legacyEnvUsed = legacyEnvUsed[:0]
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		rest, ok := strings.CutPrefix(name, LegacyEnvPrefix)
		if !ok || rest == "" {
			continue
		}
		if current, set := os.LookupEnv(EnvPrefix + rest); set {
			// STOOTS_ wins. If it holds the same value, the GTS_
			// name is still in use (adopted on an earlier call).
			if current == value {
				legacyEnvUsed = append(legacyEnvUsed, name)
			}
			continue
		}
		_ = os.Setenv(EnvPrefix+rest, value)
		legacyEnvUsed = append(legacyEnvUsed, name)
	}
	slices.Sort(legacyEnvUsed)
}

// LegacyEnvUsed returns the GTS_ environment variables in use,
// so they can be logged as worth renaming to STOOTS_.
func LegacyEnvUsed() []string {
	return legacyEnvUsed
}

// Getenv returns the environment variable STOOTS_<name>, or GTS_<name>
// if that isn't set. For the few settings read straight from the
// environment rather than through the configuration.
func Getenv(name string) string {
	if v, ok := os.LookupEnv(EnvPrefix + name); ok {
		return v
	}
	return os.Getenv(LegacyEnvPrefix + name)
}
