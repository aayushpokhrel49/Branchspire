// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package migrations

import (
	"testing"

	"gitea.dev/modules/structs"

	"github.com/stretchr/testify/assert"
)

func TestDetectGitServiceType(t *testing.T) {
	for _, tc := range []struct {
		addr    string
		service structs.GitServiceType
	}{
		{"https://github.com/aayushpokhrel49/branchspire-cli.git", structs.GithubService},
		{"git@github.com:owner/repo.git", structs.GithubService},
		{"https://gitlab.com/owner/repo.git", structs.GitlabService},
		{"https://bitbucket.org/owner/repo.git", structs.BitbucketService},
		{"https://codeberg.org/owner/repo.git", structs.ForgejoService},
		{"https://gitea.com/owner/repo.git", structs.GiteaService},
		{"https://git.example.com/owner/repo.git", structs.PlainGitService},
	} {
		t.Run(tc.addr, func(t *testing.T) {
			assert.Equal(t, tc.service, DetectGitServiceType(tc.addr))
		})
	}
}
