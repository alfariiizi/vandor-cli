package manifest

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/alfariiizi/vandor-cli/internal/errors"
	"gopkg.in/yaml.v3"
)

const (
	// ManifestFileName is the default manifest file name
	ManifestFileName = "vandor.yaml"

	// LegacyManifestFileName is the old config file name (for migration)
	LegacyManifestFileName = "vandor-config.yaml"
)

// Load loads the manifest from the specified path
func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.NewFileNotFoundError(path).
				WithSuggestion("Run 'vandor init' to create a new project").
				WithSuggestion("Ensure you're in a Vandor project directory")
		}
		return nil, errors.Wrap(err, errors.ErrCodeReadFailed, fmt.Sprintf("Failed to read manifest: %s", path))
	}

	var manifest Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeParseError, "Failed to parse manifest").
			WithSuggestion("Check YAML syntax in vandor.yaml").
			WithSuggestion("Ensure the file is not corrupted")
	}

	return &manifest, nil
}

// LoadFromCwd loads the manifest from the current working directory
func LoadFromCwd() (*Manifest, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrCodeInternal, "Failed to get current directory")
	}

	manifestPath := filepath.Join(cwd, ManifestFileName)

	// Try new manifest file first
	if _, err := os.Stat(manifestPath); err == nil {
		return Load(manifestPath)
	}

	// Fall back to legacy config file
	legacyPath := filepath.Join(cwd, LegacyManifestFileName)
	if _, err := os.Stat(legacyPath); err == nil {
		return Load(legacyPath)
	}

	return nil, errors.NewNotInitializedError()
}

// Save saves the manifest to the specified path
func Save(manifest *Manifest, path string) error {
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeInternal, "Failed to marshal manifest")
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return errors.Wrap(err, errors.ErrCodeWriteFailed, fmt.Sprintf("Failed to create directory: %s", dir))
	}

	// Write file
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return errors.Wrap(err, errors.ErrCodeWriteFailed, fmt.Sprintf("Failed to write manifest: %s", path))
	}

	return nil
}

// SaveToCwd saves the manifest to the current working directory
func SaveToCwd(manifest *Manifest) error {
	cwd, err := os.Getwd()
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeInternal, "Failed to get current directory")
	}

	manifestPath := filepath.Join(cwd, ManifestFileName)
	return Save(manifest, manifestPath)
}

// Exists checks if a manifest exists at the specified path
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ExistsInCwd checks if a manifest exists in the current working directory
func ExistsInCwd() bool {
	cwd, err := os.Getwd()
	if err != nil {
		return false
	}

	manifestPath := filepath.Join(cwd, ManifestFileName)
	if Exists(manifestPath) {
		return true
	}

	// Check for legacy config
	legacyPath := filepath.Join(cwd, LegacyManifestFileName)
	return Exists(legacyPath)
}

// FindManifestPath searches for a manifest file in the current and parent directories
func FindManifestPath() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", errors.Wrap(err, errors.ErrCodeInternal, "Failed to get current directory")
	}

	currentDir := cwd

	// Search up to root directory
	for {
		// Try new manifest file
		manifestPath := filepath.Join(currentDir, ManifestFileName)
		if Exists(manifestPath) {
			return manifestPath, nil
		}

		// Try legacy config file
		legacyPath := filepath.Join(currentDir, LegacyManifestFileName)
		if Exists(legacyPath) {
			return legacyPath, nil
		}

		// Move to parent directory
		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir {
			// Reached root directory
			break
		}
		currentDir = parentDir
	}

	return "", errors.NewNotInitializedError()
}

// LoadFromProjectRoot loads the manifest from the project root
func LoadFromProjectRoot() (*Manifest, error) {
	manifestPath, err := FindManifestPath()
	if err != nil {
		return nil, err
	}

	return Load(manifestPath)
}

// Create creates a new manifest file
func Create(projectName, moduleName, architecture, goVersion string, path string) error {
	// Check if manifest already exists
	if Exists(path) {
		return errors.NewFileExistsError(path).
			WithSuggestion("Use a different project name").
			WithSuggestion("Remove the existing file if you want to recreate it")
	}

	manifest := NewManifest(projectName, moduleName, architecture, goVersion)
	return Save(manifest, path)
}

// CreateInCwd creates a new manifest file in the current working directory
func CreateInCwd(projectName, moduleName, architecture, goVersion string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeInternal, "Failed to get current directory")
	}

	manifestPath := filepath.Join(cwd, ManifestFileName)
	return Create(projectName, moduleName, architecture, goVersion, manifestPath)
}

// Update loads, modifies with the provided function, and saves the manifest
func Update(path string, updateFn func(*Manifest) error) error {
	manifest, err := Load(path)
	if err != nil {
		return err
	}

	if err := updateFn(manifest); err != nil {
		return err
	}

	return Save(manifest, path)
}

// UpdateInCwd updates the manifest in the current working directory
func UpdateInCwd(updateFn func(*Manifest) error) error {
	cwd, err := os.Getwd()
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeInternal, "Failed to get current directory")
	}

	manifestPath := filepath.Join(cwd, ManifestFileName)

	// Try legacy config if new manifest doesn't exist
	if !Exists(manifestPath) {
		legacyPath := filepath.Join(cwd, LegacyManifestFileName)
		if Exists(legacyPath) {
			manifestPath = legacyPath
		}
	}

	return Update(manifestPath, updateFn)
}

// MigrateLegacyConfig migrates from vandor-config.yaml to vandor.yaml
func MigrateLegacyConfig(legacyPath, newPath string) error {
	// Load legacy config
	manifest, err := Load(legacyPath)
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeReadFailed, "Failed to load legacy config")
	}

	// Update version to current
	manifest.Version = ManifestVersion

	// Save to new location
	if err := Save(manifest, newPath); err != nil {
		return err
	}

	// Optionally remove legacy file (commented out for safety)
	// os.Remove(legacyPath)

	return nil
}

// Backup creates a backup of the manifest
func Backup(path string) error {
	backupPath := path + ".backup"

	data, err := os.ReadFile(path)
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeReadFailed, fmt.Sprintf("Failed to read manifest: %s", path))
	}

	if err := os.WriteFile(backupPath, data, 0o644); err != nil {
		return errors.Wrap(err, errors.ErrCodeWriteFailed, fmt.Sprintf("Failed to write backup: %s", backupPath))
	}

	return nil
}

// Restore restores a manifest from backup
func Restore(path string) error {
	backupPath := path + ".backup"

	if !Exists(backupPath) {
		return errors.NewFileNotFoundError(backupPath).
			WithSuggestion("No backup file found")
	}

	data, err := os.ReadFile(backupPath)
	if err != nil {
		return errors.Wrap(err, errors.ErrCodeReadFailed, fmt.Sprintf("Failed to read backup: %s", backupPath))
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return errors.Wrap(err, errors.ErrCodeWriteFailed, fmt.Sprintf("Failed to restore manifest: %s", path))
	}

	return nil
}
