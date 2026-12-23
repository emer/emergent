// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package egui

import (
	"fmt"
	"os"
	"path/filepath"

	"cogentcore.org/core/base/errors"
	"cogentcore.org/core/base/fsx"
)

const (
	// SimHomeEnv is the environment variable for the directory of the sim:
	// see [SetPathEnv].
	SimHomeEnv = "SIM_HOME"

	// SimDataEnv is the environment variable for the directory with the
	// job directories of the sim: see [SetPathEnv].
	SimDataEnv = "SIM_DATA"
)

// SetPathEnv sets these environment variables for use in the file names of
// config files (see [ExpandPath]), if they are not already set, so that the
// same names work wherever the sim is run, including in a job on a cluster:
//
//   - SIM_HOME is the directory of the sim: the current directory, or its
//     parent if that has the same name, for a sim run from its command
//     subdirectory (e.g., ra25/ra25).
//
//   - SIM_DATA is the directory with the job directories of the sim, as
//     organized by simmer: SIM_HOME/simdata/jobs if it exists, and otherwise
//     the parent of SIM_HOME, which it is for a sim running in its own job
//     directory.
//
// It is called at the start of [Run].
func SetPathEnv() {
	home := os.Getenv(SimHomeEnv)
	if home == "" {
		wd, err := os.Getwd()
		if errors.Log(err) != nil {
			return
		}
		home = wd
		if up := filepath.Dir(wd); up != wd && filepath.Base(up) == filepath.Base(wd) {
			home = up
		}
		errors.Log(os.Setenv(SimHomeEnv, home))
	}
	if os.Getenv(SimDataEnv) == "" {
		data := filepath.Join(home, "simdata", "jobs")
		if !errors.Ignore1(fsx.DirExists(data)) {
			data = filepath.Join(home, "..")
		}
		errors.Log(os.Setenv(SimDataEnv, data))
	}
}

// ExpandPath returns the given file name with any environment variables in it
// ($VAR or ${VAR}) replaced by their values, including SIM_HOME and SIM_DATA
// (see [SetPathEnv]). For example, $SIM_DATA/ore00504/x.wts.gz is a file in
// the directory of a job. Use it to open any file named in a config.
// It logs an error for a variable that is not set, which is left as is.
func ExpandPath(path string) string {
	SetPathEnv()
	return os.Expand(path, func(name string) string {
		if val, ok := os.LookupEnv(name); ok {
			return val
		}
		errors.Log(fmt.Errorf("egui.ExpandPath: environment variable %q is not set, in: %s", name, path))
		return "${" + name + "}"
	})
}
