package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func checkpointZipPath(id string) string {
	dir := checkpointDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, id+".zip")
}

func checkpointJSONPath(id string) (string, error) {
	dir := checkpointDir()
	if dir == "" {
		return "", fmt.Errorf("no data directory available")
	}
	if !strings.HasPrefix(id, "checkpoint-") || id == "." || id == ".." ||
		filepath.Base(id) != id || strings.ContainsAny(id, `/\`) {
		return "", fmt.Errorf("invalid checkpoint id")
	}
	return filepath.Join(dir, id+".json"), nil
}

func listCheckpointFiles() ([]checkpointFile, error) {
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

	checkpoints := make([]checkpointFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		checkpoint, err := readCheckpoint(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		checkpoints = append(checkpoints, checkpoint)
	}
	sort.Slice(checkpoints, func(i, j int) bool {
		if checkpoints[i].CreatedAt.Equal(checkpoints[j].CreatedAt) {
			return checkpoints[i].ID > checkpoints[j].ID
		}
		return checkpoints[i].CreatedAt.After(checkpoints[j].CreatedAt)
	})
	return checkpoints, nil
}

func loadCheckpoint(id string) (checkpointFile, error) {
	path, err := checkpointJSONPath(id)
	if err != nil {
		return checkpointFile{}, err
	}
	return readCheckpoint(path)
}

func readCheckpoint(path string) (checkpointFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return checkpointFile{}, err
	}
	var checkpoint checkpointFile
	if err := json.Unmarshal(data, &checkpoint); err != nil {
		return checkpointFile{}, fmt.Errorf("parse checkpoint: %w", err)
	}
	if checkpoint.ID == "" || checkpoint.Install.Path == "" {
		return checkpointFile{}, fmt.Errorf("invalid checkpoint")
	}
	return checkpoint, nil
}

func writeCheckpoint(checkpoint checkpointFile) error {
	path, err := checkpointJSONPath(checkpoint.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(checkpoint, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".cure-checkpoint-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func deleteCheckpointFiles(id string) error {
	path, err := checkpointJSONPath(id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	if err := os.Remove(checkpointZipPath(id)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func pruneAutoCheckpoints(keep int) {
	checkpoints, err := listCheckpointFiles()
	if err != nil {
		return
	}
	autos := 0
	for _, checkpoint := range checkpoints {
		if !checkpoint.Auto {
			continue
		}
		autos++
		if autos > keep {
			_ = deleteCheckpointFiles(checkpoint.ID)
		}
	}
}
