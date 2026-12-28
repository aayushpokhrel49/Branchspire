// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package migrations

import (
	"net/url"
	"strings"

	"gitea.dev/modules/structs"
)

// DetectGitServiceType recognizes well-known public forge hosts from a clone
// address, so a pasted URL does not silently fall back to plain Git migration.
func DetectGitServiceType(remoteAddr string) structs.GitServiceType {
	var host string
	if strings.Contains(remoteAddr, "://") {
		u, err := url.Parse(remoteAddr)
		if err != nil {
			return structs.PlainGitService
		}
		host = u.Hostname()
	} else if _, after, ok := strings.Cut(remoteAddr, "@"); ok { // scp-style: git@host:owner/repo.git
		host, _, _ = strings.Cut(after, ":")
	}
	switch strings.ToLower(host) {
	case "github.com", "www.github.com":
		return structs.GithubService
	case "gitlab.com", "www.gitlab.com":
		return structs.GitlabService
	case "bitbucket.org", "www.bitbucket.org":
		return structs.BitbucketService
	case "gitea.com":
		return structs.GiteaService
	case "codeberg.org":
		return structs.ForgejoService
	}
	return structs.PlainGitService
}
