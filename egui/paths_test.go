// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package egui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unsetPathEnv unsets the variables, restoring them after the test.
func unsetPathEnv(t *testing.T) {
	for _, v := range []string{SimHomeEnv, SimDataEnv} {
		t.Setenv(v, "")
		require.NoError(t, os.Unsetenv(v))
	}
}

func TestExpandPath(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	root, err := os.Getwd()
	require.NoError(t, err)
	local := filepath.Join(root, "sims", "ra25")   // has simdata
	job := filepath.Join(root, "jobs", "ore00012") // a job on a cluster
	require.NoError(t, os.MkdirAll(filepath.Join(local, "ra25"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(local, "simdata", "jobs"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(job, "ra25"), 0755))

	for _, tt := range []struct{ wd, home, data string }{
		{local, local, filepath.Join(local, "simdata", "jobs")},
		{filepath.Join(local, "ra25"), local, filepath.Join(local, "simdata", "jobs")},
		{job, job, filepath.Join(root, "jobs")},
	} {
		t.Run(filepath.Base(filepath.Dir(tt.wd)), func(t *testing.T) {
			unsetPathEnv(t)
			t.Chdir(tt.wd)
			assert.Equal(t, tt.home+"/a.wts", ExpandPath("$SIM_HOME/a.wts"))
			assert.Equal(t, tt.data+"/ore00001/a.wts", ExpandPath("${SIM_DATA}/ore00001/a.wts"))
			assert.Equal(t, "../a.wts", ExpandPath("../a.wts"))
			assert.Equal(t, "", ExpandPath(""))
		})
	}
}

func TestExpandPathSet(t *testing.T) {
	t.Setenv(SimHomeEnv, "/home/sim")
	t.Setenv(SimDataEnv, "/data")
	assert.Equal(t, "/home/sim:/data", ExpandPath("$SIM_HOME:$SIM_DATA"))
	assert.Equal(t, "${SIM_NOT_SET}/a", ExpandPath("$SIM_NOT_SET/a"))
}
