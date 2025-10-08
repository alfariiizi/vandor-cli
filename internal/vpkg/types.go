package vpkg

import "time"

// Registry represents the main registry index (new repository-based format)
type Registry struct {
	Version      string           `yaml:"version"`
	RegistryURL  string           `yaml:"registry_url"`
	Repositories []RepositoryInfo `yaml:"repositories"`
	Tags         []Tag            `yaml:"tags"`
}

// RepositoryInfo represents a repository entry in the registry
type RepositoryInfo struct {
	Name       string `yaml:"name"`       // e.g. "vpkg-vandor-official"
	Repository string `yaml:"repository"` // GitHub repository URL
	MetaURL    string `yaml:"meta_url"`   // URL to meta.yaml
	Author     string `yaml:"author"`     // Repository author
	Verified   bool   `yaml:"verified"`   // Whether repository is verified
}

// RepositoryMeta represents the meta.yaml from a repository (new array format)
type RepositoryMeta struct {
	Version    string    `yaml:"version"`
	Repository string    `yaml:"repository"`
	Author     string    `yaml:"author"`
	License    string    `yaml:"license"`
	Packages   []Package `yaml:"packages"` // Array of packages in this repository
}

// PackageType defines the type of VPKG package
type PackageType string

const (
	// TypeFxModule is a library package that integrates with Uber FX
	TypeFxModule PackageType = "fx-module"

	// TypeCliCommand is an executable CLI tool package
	TypeCliCommand PackageType = "cli-command"

	// TypeUtility is a utility/helper package without FX integration
	TypeUtility PackageType = "utility"
)

// Package represents a single package (now part of RepositoryMeta.Packages)
type Package struct {
	// Basic Information
	Name        string      `yaml:"name"`        // e.g., "vandor/redis-cache"
	Title       string      `yaml:"title"`       // e.g., "Redis Cache"
	Description string      `yaml:"description"` // Short description
	Type        PackageType `yaml:"type"`        // fx-module, cli-command, or utility
	Version     string      `yaml:"version"`     // e.g., "v1.0.0"
	Author      string      `yaml:"author"`      // Package author
	License     string      `yaml:"license"`     // e.g., "MIT"

	// Installation
	Templates   string `yaml:"templates"`   // Directory path - all templates auto-discovered
	Destination string `yaml:"destination"` // Installation destination

	// Categorization
	Tags         []string `yaml:"tags,omitempty"`         // Tags for filtering
	Capabilities []string `yaml:"capabilities,omitempty"` // What the package provides

	// Dependencies
	Dependencies     []string `yaml:"dependencies,omitempty"`      // Go dependencies (github.com/...)
	VpkgDependencies []string `yaml:"vpkg_dependencies,omitempty"` // VPkg dependencies (vandor/redis-cache)

	// Configuration (optional)
	Config *PackageConfig `yaml:"config,omitempty"`

	// CLI Commands (for cli-command type only)
	CLI *PackageCLI `yaml:"cli,omitempty"`
}

// PackageConfig defines configuration structure for a package
type PackageConfig struct {
	StructName  string `yaml:"struct_name"`  // Config struct name
	YamlKey     string `yaml:"yaml_key"`     // Key in config.yaml
	Description string `yaml:"description"`  // Config description
}

// PackageCLI defines CLI commands for a package
type PackageCLI struct {
	Entry    string           `yaml:"entry"`    // Entry point file
	Commands []PackageCommand `yaml:"commands"` // Available commands
}

// PackageCommand represents a CLI command
type PackageCommand struct {
	Name        string `yaml:"name"`        // Command name
	Description string `yaml:"description"` // Command description
	Usage       string `yaml:"usage"`       // Usage example
}

// Tag represents a category tag
type Tag struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// PackageWithRepo combines package info with its repository context
type PackageWithRepo struct {
	Package        Package        `json:"package"`
	RepositoryInfo RepositoryInfo `json:"repository"`
	RepositoryMeta RepositoryMeta `json:"repo_meta"`
}

// InstalledPackage represents a locally installed package
type InstalledPackage struct {
	Name        string      `yaml:"name"`
	Version     string      `yaml:"version"`
	InstalledAt time.Time   `yaml:"installed_at"`
	Path        string      `yaml:"path"`
	Type        PackageType `yaml:"type"`
	Meta        Package     `yaml:"meta"` // Use Package type instead of PackageMeta
}

// TemplateContext provides data for template rendering
type TemplateContext struct {
	Module      string // Go module path from go.mod
	VpkgName    string // e.g. "vandor/redis-cache"
	Namespace   string // e.g. "vandor"
	Pkg         string // e.g. "redis-cache"
	Package     string // sanitized package name e.g. "rediscache"
	PackagePath string // e.g. "internal/vpkg/vandor/redis-cache"
	ImportPath  string // Combined import path e.g. "github.com/user/project/internal/vpkg/vandor/redis-cache"
	Version     string
	Author      string
	Time        string
	Title       string
	Description string
}

// InstallOptions holds options for package installation
type InstallOptions struct {
	Registry string
	Dest     string
	Force    bool
	DryRun   bool
	Version  string
}

// ListOptions holds options for listing packages
type ListOptions struct {
	Registry string
	Tags     []string
	Type     string
}

// SearchOptions holds options for package search
type SearchOptions struct {
	Query        string      // Search query
	Type         PackageType // Filter by type
	Tags         []string    // Filter by tags
	Capabilities []string    // Filter by capabilities
}

// RemoveOptions holds options for package removal
type RemoveOptions struct {
	PackageName string // Package to remove
	Backup      bool   // Create backup before removal
}

// UsageReceipt contains instructions for using an installed package
type UsageReceipt struct {
	PackageName string
	Version     string
	Type        PackageType

	// For fx-module packages
	ImportPath string
	ModuleName string

	// For cli-command packages
	Commands []PackageCommand

	// Configuration
	ConfigRequired bool
	ConfigExample  string

	// Next Steps
	NextSteps []string
}

// ProjectManifest tracks installed packages in a project
type ProjectManifest struct {
	Module   string              `yaml:"module"`   // Go module name
	Packages []*InstalledPackage `yaml:"packages"` // Installed packages
}

// GenerateOptions holds options for template generation
type GenerateOptions struct {
	InputPath   string // Input file or directory
	OutputPath  string // Output file or directory
	PackageName string // Package name for context (optional)
	DryRun      bool   // Show what would be generated
	Verbose     bool   // Show detailed process
}

// DependencyGraph represents the dependency resolution graph
type DependencyGraph struct {
	Nodes map[string]*DependencyNode `json:"nodes"`
	Root  string                     `json:"root"`
}

// DependencyNode represents a single package in the dependency graph
type DependencyNode struct {
	Package      *PackageWithRepo  `json:"package"`
	Dependencies []*DependencyNode `json:"dependencies"`
	Dependents   []*DependencyNode `json:"dependents"`
	Status       DependencyStatus  `json:"status"`
	Depth        int               `json:"depth"`
}

// DependencyStatus represents the status of a dependency
type DependencyStatus string

const (
	StatusPending    DependencyStatus = "pending"
	StatusInstalled  DependencyStatus = "installed"
	StatusInstalling DependencyStatus = "installing"
	StatusFailed     DependencyStatus = "failed"
	StatusSkipped    DependencyStatus = "skipped"
)

// InstallPlan represents the installation plan for a package and its dependencies
type InstallPlan struct {
	Packages     []*PackageWithRepo `json:"packages"`
	InstallOrder []string           `json:"install_order"`
	TotalCount   int                `json:"total_count"`
}

// DependencyConflict represents a conflict in dependency resolution
type DependencyConflict struct {
	Package    string   `json:"package"`
	Versions   []string `json:"versions"`
	Requestors []string `json:"requestors"`
}
