package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/cloud"
)

// CreateCloudBackup uploads the selected character's profile, saved profiles,
// settings, and checkpoint metadata to the configured private repository. The
// default profile always reflects the character's current addon state. WTF
// archives are never uploaded.
func (a *App) CreateCloudBackup(characterPath string) (CloudBackupResult, error) {
	config := readCloudConfig()
	if config.Repo == "" {
		return CloudBackupResult{}, fmt.Errorf("choose a backup repository first")
	}
	ctx := a.currentContext()
	return cloudWithClient(a, ctx, func(client *cloud.Client) (CloudBackupResult, error) {
		repo, updated, err := ensureCloudRepo(ctx, client, config)
		if err != nil {
			return CloudBackupResult{}, err
		}
		config = updated

		// Profiles are explicit snapshots, so a fresh install has none. Keep
		// a Default profile in sync with the selected character so the
		// backup always contains the current addon set.
		var pack *Pack
		if strings.TrimSpace(characterPath) != "" {
			if _, err := a.SaveProfile("Default", characterPath); err != nil {
				return CloudBackupResult{}, fmt.Errorf("save default profile: %w", err)
			}
			built, err := a.buildPack(characterPath, "Cloud backup")
			if err != nil {
				return CloudBackupResult{}, fmt.Errorf("build addon pack: %w", err)
			}
			if len(built.Addons) > 0 {
				pack = &built
			}
		}

		payload, counts, err := buildCloudBackup(pack)
		if err != nil {
			return CloudBackupResult{}, err
		}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return CloudBackupResult{}, err
		}
		if len(data) > cloudMaxBackupBytes {
			return CloudBackupResult{}, fmt.Errorf("cloud backup is too large (%s, maximum %s)",
				formatCloudBytes(int64(len(data))), formatCloudBytes(cloudMaxBackupBytes))
		}

		sha := ""
		existing, err := client.ReadFile(ctx, repo.FullName, repo.DefaultBranch, cloudBackupFilename)
		switch {
		case err == nil:
			sha = existing.SHA
		case errors.Is(err, cloud.ErrNotFound):
		default:
			return CloudBackupResult{}, err
		}

		now := time.Now().UTC()
		commit, err := client.WriteFile(ctx, repo.FullName, repo.DefaultBranch, cloudBackupFilename, sha,
			"Cure backup "+now.Format(time.RFC3339), data)
		if err != nil {
			return CloudBackupResult{}, err
		}

		config.Repo = repo.FullName
		config.LastBackup = now.Format(time.RFC3339)
		config.LastCommitURL = commit.URL
		config.LastCommitSHA = commit.SHA
		if err := writeCloudConfig(config); err != nil {
			return CloudBackupResult{}, fmt.Errorf("backup uploaded but local status could not be saved: %w", err)
		}

		return CloudBackupResult{
			Repo:        repo.FullName,
			RepoURL:     repo.HTMLURL,
			Profiles:    counts.profiles,
			Checkpoints: counts.checkpoints,
			PackAddons:  counts.packAddons,
			Settings:    counts.settings,
			CreatedAt:   now.Format(time.RFC3339),
			CommitURL:   commit.URL,
		}, nil
	})
}

func ensureCloudRepo(ctx context.Context, client *cloud.Client, config cloudConfig) (cloud.Repo, cloudConfig, error) {
	user, err := client.User(ctx)
	if err != nil {
		return cloud.Repo{}, config, err
	}
	config.Login = user.Login

	repo, err := client.GetRepo(ctx, config.Repo)
	if err == nil {
		if !repo.Private {
			return cloud.Repo{}, config, fmt.Errorf("%s is public; Cure only backs up to a private repository", repo.FullName)
		}
		return repo, config, nil
	}
	if !errors.Is(err, cloud.ErrNotFound) {
		return cloud.Repo{}, config, err
	}

	owner, name, splitErr := cloud.SplitRepo(config.Repo)
	if splitErr != nil {
		return cloud.Repo{}, config, splitErr
	}
	if owner != user.Login {
		return cloud.Repo{}, config, fmt.Errorf(
			"repository %s is not accessible; install the Cure GitHub App on it or create it on GitHub first",
			config.Repo)
	}
	repo, err = client.CreatePrivateRepo(ctx, name)
	if err != nil {
		if errors.Is(err, cloud.ErrForbidden) {
			return cloud.Repo{}, config, fmt.Errorf(
				"the Cure GitHub App cannot create repositories; approve Repository creation read/write "+
					"on the app and installation, then sign out and back in: %w", err)
		}
		return cloud.Repo{}, config, fmt.Errorf(
			"create private repository: %w (if it already exists, give the Cure GitHub App access to it)", err)
	}
	if !repo.Private {
		return cloud.Repo{}, config, fmt.Errorf("GitHub created a public repository; cloud backup was stopped")
	}
	return repo, config, nil
}

func buildCloudBackup(pack *Pack) (cloudBackupPayload, cloudCounts, error) {
	now := time.Now().UTC()
	settings, err := json.MarshalIndent(loadSettings(), "", "  ")
	if err != nil {
		return cloudBackupPayload{}, cloudCounts{}, err
	}
	profiles, err := collectCloudProfiles()
	if err != nil {
		return cloudBackupPayload{}, cloudCounts{}, err
	}
	checkpoints, err := collectCloudCheckpoints()
	if err != nil {
		return cloudBackupPayload{}, cloudCounts{}, err
	}
	if profiles == nil {
		profiles = []cloudBackupFile{}
	}
	if checkpoints == nil {
		checkpoints = []cloudBackupFile{}
	}
	counts := cloudCounts{
		profiles:    len(profiles),
		checkpoints: len(checkpoints),
		settings:    true,
	}
	if pack != nil {
		counts.packAddons = len(pack.Addons)
	}
	return cloudBackupPayload{
		Format:      cloudBackupFormat,
		Version:     cloudBackupVersion,
		CreatedAt:   now,
		Settings:    settings,
		Profiles:    profiles,
		Checkpoints: checkpoints,
		Pack:        pack,
	}, counts, nil
}

func collectCloudProfiles() ([]cloudBackupFile, error) {
	dir := profileDir()
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	files := make([]cloudBackupFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var profile profileFile
		if err := json.Unmarshal(data, &profile); err != nil || !validProfileName(profile.Name) {
			continue
		}
		files = append(files, cloudBackupFile{Name: profile.Name, Data: data})
	}
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})
	return files, nil
}

func collectCloudCheckpoints() ([]cloudBackupFile, error) {
	dir := checkpointDir()
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	files := make([]cloudBackupFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		checkpoint, err := readCheckpoint(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		// The WTF archive stays local; make the uploaded metadata agree.
		checkpoint.HasWTF = false
		data, err := json.Marshal(checkpoint)
		if err != nil {
			continue
		}
		files = append(files, cloudBackupFile{Name: checkpoint.ID, Data: data})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return files, nil
}
