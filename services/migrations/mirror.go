// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package migrations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unit"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/git"
	base "gitea.dev/modules/migration"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/structs"
)

// SyncMirrorReleases fetches the releases of a pull mirror from its upstream
// and creates or updates the local copies. It does not close gitRepo.
func SyncMirrorReleases(ctx context.Context, repo *repo_model.Repository, doer *user_model.User, gitRepo *git.Repository) error {
	if repo.OriginalServiceType == structs.NotMigrated {
		return nil
	}
	serviceType := repo.OriginalServiceType
	if serviceType == structs.PlainGitService { // older migrations may have fallen back to plain Git
		serviceType = DetectGitServiceType(repo.OriginalURL)
		if serviceType == structs.PlainGitService {
			return nil
		}
	}
	if !repo.UnitEnabled(ctx, unit.TypeReleases) {
		return nil
	}

	remoteURL, err := git.ParseRemoteAddressURL(ctx, repo, "origin")
	if err != nil {
		return fmt.Errorf("SyncMirrorReleases: parse remote address: %w", err)
	}

	cloneAddr := repo.OriginalURL
	if remoteURL.URL.Scheme == "http" || remoteURL.URL.Scheme == "https" {
		cloneAddr = remoteURL.String()
	}
	if cloneAddr == "" {
		return nil // an SSH remote without an HTTP upstream URL cannot be queried through a forge API
	}
	cloneURL, err := url.Parse(cloneAddr)
	if err != nil {
		return fmt.Errorf("SyncMirrorReleases: parse clone address: %w", err)
	}
	if cloneURL.Scheme != "http" && cloneURL.Scheme != "https" {
		return nil
	}
	if err := IsMigrateURLAllowed(cloneAddr, doer); err != nil {
		return fmt.Errorf("SyncMirrorReleases: %w", err)
	}

	var authUsername, authPassword, authToken string
	if remoteURL.User != nil {
		authUsername = remoteURL.User.Username()
		authPassword, _ = remoteURL.User.Password()
		if authUsername == "oauth2" { // tokens are stored as the password of the oauth2 user
			authToken, authPassword = authPassword, ""
		}
	}

	opts := base.MigrateOptions{
		CloneAddr:      cloneAddr,
		RepoName:       repo.Name,
		UID:            int(repo.OwnerID),
		GitServiceType: serviceType,
		OriginalURL:    repo.OriginalURL,
		Releases:       true,
		AuthUsername:   authUsername,
		AuthPassword:   authPassword,
		AuthToken:      authToken,
	}
	downloader, err := newDownloader(ctx, repo.OwnerName, opts)
	if err != nil {
		return fmt.Errorf("SyncMirrorReleases: %w", err)
	}

	uploader := NewGiteaLocalUploader(ctx, doer, repo.OwnerName, repo.Name)
	uploader.repo = repo
	uploader.gitRepo = gitRepo // borrowed from the mirror sync, not closed here
	uploader.gitServiceType = serviceType
	uploader.sameApp = strings.HasPrefix(repo.OriginalURL, setting.AppURL)
	return migrateMetadataBatches(ctx, uploader, "release", downloader.GetReleases, uploader.UpsertReleases)
}
