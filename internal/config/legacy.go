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

import "os"

// GoToSocial's default locations, used by servers moving to Stoots.
const (
	legacyStorageLocalBasePath = "/gotosocial/storage"
	legacyLetsEncryptCertDir   = "/gotosocial/storage/certs"
)

var legacyPathsUsed []string

// UseLegacyPaths lets a GoToSocial server switch to Stoots without
// changing its volume mounts. For each path still on Stoots' default
// whose default location is missing or empty, it uses GoToSocial's old
// default location instead, if that has something in it. (The Stoots
// container creates its default folders, so they always exist there.)
func UseLegacyPaths() {
	legacyPathsUsed = legacyPathsUsed[:0]
	if useLegacyPath(GetStorageLocalBasePath, SetStorageLocalBasePath,
		Defaults.StorageLocalBasePath, legacyStorageLocalBasePath) {
		legacyPathsUsed = append(legacyPathsUsed, "storage-local-base-path="+legacyStorageLocalBasePath)
	}
	if useLegacyPath(GetLetsEncryptCertDir, SetLetsEncryptCertDir,
		Defaults.LetsEncryptCertDir, legacyLetsEncryptCertDir) {
		legacyPathsUsed = append(legacyPathsUsed, "letsencrypt-cert-dir="+legacyLetsEncryptCertDir)
	}
}

// LegacyPathsUsed returns the settings UseLegacyPaths changed,
// as name=path pairs, so they can be logged.
func LegacyPathsUsed() []string {
	return legacyPathsUsed
}

// useLegacyPath sets the path to legacy, and returns true, when it's
// still set to def, def is missing or empty, and legacy isn't empty.
func useLegacyPath(get func() string, set func(string), def, legacy string) bool {
	if get() != def || !isEmptyDir(def) || isEmptyDir(legacy) {
		return false
	}
	set(legacy)
	return true
}

// isEmptyDir reports whether path is missing, unreadable,
// not a folder, or a folder with nothing in it.
func isEmptyDir(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return true
	}
	defer f.Close()
	names, err := f.Readdirnames(1)
	return err != nil || len(names) == 0
}
