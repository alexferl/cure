package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/cloud"
)

// fetchCloudBackup downloads and validates a cloud backup payload. An empty ref
// reads the repository's default branch; otherwise it is a commit SHA.
func fetchCloudBackup(ctx context.Context, client *cloud.Client, repoName, ref string) (cloud.Repo, cloudBackupPayload, error) {
	repo, err := client.GetRepo(ctx, repoName)
	if err != nil {
		return cloud.Repo{}, cloudBackupPayload{}, err
	}
	if !repo.Private {
		return cloud.Repo{}, cloudBackupPayload{}, fmt.Errorf(
			"%s is public; Cure only restores from a private repository", repo.FullName)
	}

	branch := repo.DefaultBranch
	if ref != "" {
		branch = ref
	}
	file, err := client.ReadFile(ctx, repo.FullName, branch, cloudBackupFilename)
	if errors.Is(err, cloud.ErrNotFound) {
		return cloud.Repo{}, cloudBackupPayload{}, fmt.Errorf("%s has no Cure backup yet", repo.FullName)
	}
	if err != nil {
		return cloud.Repo{}, cloudBackupPayload{}, err
	}
	if len(file.Content) > cloudMaxBackupBytes {
		return cloud.Repo{}, cloudBackupPayload{}, fmt.Errorf("cloud backup is too large")
	}

	var payload cloudBackupPayload
	if err := json.Unmarshal(file.Content, &payload); err != nil {
		return cloud.Repo{}, cloudBackupPayload{}, fmt.Errorf("parse cloud backup: %w", err)
	}
	if err := validateCloudBackup(payload); err != nil {
		return cloud.Repo{}, cloudBackupPayload{}, err
	}
	return repo, payload, nil
}

// ListCloudBackups returns the commits that changed the cloud backup file,
// newest first. Git history is the backup version store.
func (a *App) ListCloudBackups() ([]CloudBackupRevision, error) {
	config := readCloudConfig()
	if config.Repo == "" {
		return nil, fmt.Errorf("choose a backup repository first")
	}
	ctx := a.currentContext()
	return cloudWithClient(a, ctx, func(client *cloud.Client) ([]CloudBackupRevision, error) {
		repo, err := client.GetRepo(ctx, config.Repo)
		if err != nil {
			return nil, err
		}
		if !repo.Private {
			return nil, fmt.Errorf("%s is public; Cure only reads backups from a private repository", repo.FullName)
		}
		commits, err := client.ListFileCommits(ctx, repo.FullName, cloudBackupFilename,
			loadAutoBackupSettings().HistoryLimit)
		if err != nil {
			return nil, err
		}
		// Older configs only stored the commit URL; recover its SHA so the
		// newest revision can still be marked without another backup.
		currentSHA := config.LastCommitSHA
		if currentSHA == "" {
			if _, after, ok := strings.Cut(config.LastCommitURL, "/commit/"); ok {
				currentSHA = after
			}
		}
		revisions := make([]CloudBackupRevision, 0, len(commits))
		for i, commit := range commits {
			current := commit.SHA == currentSHA
			if currentSHA == "" && i == 0 {
				current = true
			}
			revisions = append(revisions, CloudBackupRevision{
				SHA:       commit.SHA,
				CreatedAt: commit.Date,
				Message:   commit.Message,
				Author:    commit.Author,
				URL:       commit.URL,
				Current:   current,
			})
		}
		return revisions, nil
	})
}

// GetCloudBackupContents returns a read-only summary of one backup revision,
// including the addon set recorded in its pack. An empty revision reads the
// latest backup.
func (a *App) GetCloudBackupContents(revision string) (CloudBackupContents, error) {
	if strings.TrimSpace(revision) != "" {
		normalized, err := normalizeCloudRevision(revision)
		if err != nil {
			return CloudBackupContents{}, err
		}
		revision = normalized
	}
	config := readCloudConfig()
	if config.Repo == "" {
		return CloudBackupContents{}, fmt.Errorf("choose a backup repository first")
	}
	ctx := a.currentContext()
	return cloudWithClient(a, ctx, func(client *cloud.Client) (CloudBackupContents, error) {
		repo, payload, err := fetchCloudBackup(ctx, client, config.Repo, revision)
		if err != nil {
			return CloudBackupContents{}, err
		}
		contents, err := describeCloudBackup(repo, payload)
		if err != nil {
			return CloudBackupContents{}, err
		}
		contents.Revision = revision
		return contents, nil
	})
}

func describeCloudBackup(repo cloud.Repo, payload cloudBackupPayload) (CloudBackupContents, error) {
	profiles, err := validateCloudProfiles(payload.Profiles)
	if err != nil {
		return CloudBackupContents{}, err
	}
	checkpoints, err := validateCloudCheckpoints(payload.Checkpoints)
	if err != nil {
		return CloudBackupContents{}, err
	}
	_, hasSettings, err := parseCloudSettings(payload.Settings)
	if err != nil {
		return CloudBackupContents{}, err
	}
	contents := CloudBackupContents{
		Repo:        repo.FullName,
		CreatedAt:   payload.CreatedAt.Format(time.RFC3339),
		Profiles:    make([]CloudBackupProfileSummary, 0, len(profiles)),
		Checkpoints: make([]CloudBackupCheckpointSummary, 0, len(checkpoints)),
		Addons:      []CloudBackupAddon{},
		Settings:    hasSettings,
	}
	for _, profile := range profiles {
		enabled := 0
		for _, isEnabled := range profile.Addons {
			if isEnabled {
				enabled++
			}
		}
		contents.Profiles = append(contents.Profiles, CloudBackupProfileSummary{
			Name:    profile.Name,
			Addons:  len(profile.Addons),
			Enabled: enabled,
		})
	}
	for _, checkpoint := range checkpoints {
		contents.Checkpoints = append(contents.Checkpoints, CloudBackupCheckpointSummary{
			ID:        checkpoint.ID,
			CreatedAt: checkpoint.CreatedAt.Format(time.RFC3339),
			Addons:    len(checkpoint.Addons),
			Auto:      checkpoint.Auto,
		})
	}
	if payload.Pack != nil {
		if err := validatePack(*payload.Pack); err != nil {
			return CloudBackupContents{}, fmt.Errorf("invalid addon pack: %w", err)
		}
		for _, entry := range payload.Pack.Addons {
			contents.Addons = append(contents.Addons, CloudBackupAddon{
				Folder:  entry.Folder,
				Title:   entry.Title,
				Enabled: entry.Enabled,
				Version: entry.Version,
				Source:  entry.Source,
				Slug:    entry.Slug,
				Channel: entry.Channel,
			})
		}
		sort.Slice(contents.Addons, func(i, j int) bool {
			left := contents.Addons[i].Title
			if left == "" {
				left = contents.Addons[i].Folder
			}
			right := contents.Addons[j].Title
			if right == "" {
				right = contents.Addons[j].Folder
			}
			return strings.ToLower(left) < strings.ToLower(right)
		})
	}
	return contents, nil
}
