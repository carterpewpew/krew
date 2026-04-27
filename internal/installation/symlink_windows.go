// Copyright 2019 The Kubernetes Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build windows

package installation

import (
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

func createSymlink(oldname, newname string) error {
	if resolved, err := filepath.EvalSymlinks(oldname); err == nil {
		oldname = resolved
	}
	linkErr := os.Link(oldname, newname)
	if linkErr == nil {
		return nil
	}
	symErr := os.Symlink(oldname, newname)
	if symErr == nil {
		return nil
	}
	return errors.Errorf("hard link and symlink both failed (%v; %v). Same drive allows hard link; else symlink may need Developer Mode or an admin prompt", linkErr, symErr)
}

func isLink(fi os.FileInfo) bool {
	m := fi.Mode()
	if m&os.ModeSymlink != 0 {
		return true
	}
	if m&os.ModeIrregular != 0 {
		return true
	}
	return !m.IsDir() && m.IsRegular()
}
