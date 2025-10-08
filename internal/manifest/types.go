// Package manifest provides project manifest management for Vandor projects
package manifest

import (
	"time"
)

// Version represents the manifest format version
const ManifestVersion = "1.0"

// Manifest represents the vandor.yaml project manifest
type Manifest struct {
	Version   string           `yaml:"version"`
	Project   ProjectInfo      `yaml:"project"`
	Domains   []DomainInfo     `yaml:"domains,omitempty"`
	VPKG      VPKGInfo         `yaml:"vpkg,omitempty"`
	Templates TemplateInfo     `yaml:"templates"`
	Metadata  ManifestMetadata `yaml:"metadata,omitempty"`
}

// ProjectInfo contains project-level information
type ProjectInfo struct {
	Name         string `yaml:"name"`
	Module       string `yaml:"module"`
	Architecture string `yaml:"architecture"`
	GoVersion    string `yaml:"go_version"`
	Description  string `yaml:"description,omitempty"`
	CreatedAt    string `yaml:"created_at"`
	UpdatedAt    string `yaml:"updated_at"`
}

// DomainInfo represents a domain in the project
type DomainInfo struct {
	Name        string          `yaml:"name"`
	Description string          `yaml:"description,omitempty"`
	CreatedAt   string          `yaml:"created_at"`
	Components  []ComponentInfo `yaml:"components,omitempty"`
	Tables      []string        `yaml:"tables,omitempty"`
}

// ComponentInfo represents a generated component within a domain
type ComponentInfo struct {
	Type      string `yaml:"type"` // usecase, handler, repository, etc.
	Name      string `yaml:"name"`
	CreatedAt string `yaml:"created_at"`
	Path      string `yaml:"path,omitempty"`
}

// VPKGInfo contains VPKG package information
type VPKGInfo struct {
	Installed []VPKGPackage `yaml:"installed,omitempty"`
}

// VPKGPackage represents an installed VPKG package
type VPKGPackage struct {
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
	Type        string   `yaml:"type"` // fx-module, cli-command
	InstalledAt string   `yaml:"installed_at"`
	Tags        []string `yaml:"tags,omitempty"`
}

// TemplateInfo contains template source information
type TemplateInfo struct {
	Source  string `yaml:"source"`  // github.com/vandor/vandor-template-hexagonal
	Version string `yaml:"version"` // v0.1.0
	Type    string `yaml:"type"`    // hexagonal, eda, clean, minimal
}

// ManifestMetadata contains additional metadata
type ManifestMetadata struct {
	GeneratedBy string            `yaml:"generated_by,omitempty"`
	CLIVersion  string            `yaml:"cli_version,omitempty"`
	Custom      map[string]string `yaml:"custom,omitempty"`
}

// NewManifest creates a new manifest with default values
func NewManifest(projectName, moduleName, architecture, goVersion string) *Manifest {
	now := time.Now().UTC().Format(time.RFC3339)

	return &Manifest{
		Version: ManifestVersion,
		Project: ProjectInfo{
			Name:         projectName,
			Module:       moduleName,
			Architecture: architecture,
			GoVersion:    goVersion,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		Domains: []DomainInfo{},
		VPKG: VPKGInfo{
			Installed: []VPKGPackage{},
		},
		Templates: TemplateInfo{
			Type: architecture,
		},
		Metadata: ManifestMetadata{
			Custom: make(map[string]string),
		},
	}
}

// AddDomain adds a domain to the manifest
func (m *Manifest) AddDomain(name, description string) {
	now := time.Now().UTC().Format(time.RFC3339)

	domain := DomainInfo{
		Name:        name,
		Description: description,
		CreatedAt:   now,
		Components:  []ComponentInfo{},
		Tables:      []string{},
	}

	m.Domains = append(m.Domains, domain)
	m.Project.UpdatedAt = now
}

// AddComponent adds a component to a domain
func (m *Manifest) AddComponent(domainName, componentType, componentName, path string) bool {
	now := time.Now().UTC().Format(time.RFC3339)

	for i := range m.Domains {
		if m.Domains[i].Name == domainName {
			component := ComponentInfo{
				Type:      componentType,
				Name:      componentName,
				CreatedAt: now,
				Path:      path,
			}
			m.Domains[i].Components = append(m.Domains[i].Components, component)
			m.Project.UpdatedAt = now
			return true
		}
	}

	return false
}

// AddVPKGPackage adds a VPKG package to the manifest
func (m *Manifest) AddVPKGPackage(name, version, pkgType string, tags []string) {
	now := time.Now().UTC().Format(time.RFC3339)

	pkg := VPKGPackage{
		Name:        name,
		Version:     version,
		Type:        pkgType,
		InstalledAt: now,
		Tags:        tags,
	}

	m.VPKG.Installed = append(m.VPKG.Installed, pkg)
	m.Project.UpdatedAt = now
}

// RemoveVPKGPackage removes a VPKG package from the manifest
func (m *Manifest) RemoveVPKGPackage(name string) bool {
	now := time.Now().UTC().Format(time.RFC3339)

	for i, pkg := range m.VPKG.Installed {
		if pkg.Name == name {
			m.VPKG.Installed = append(m.VPKG.Installed[:i], m.VPKG.Installed[i+1:]...)
			m.Project.UpdatedAt = now
			return true
		}
	}

	return false
}

// GetDomain retrieves a domain by name
func (m *Manifest) GetDomain(name string) *DomainInfo {
	for i := range m.Domains {
		if m.Domains[i].Name == name {
			return &m.Domains[i]
		}
	}
	return nil
}

// GetVPKGPackage retrieves a VPKG package by name
func (m *Manifest) GetVPKGPackage(name string) *VPKGPackage {
	for i := range m.VPKG.Installed {
		if m.VPKG.Installed[i].Name == name {
			return &m.VPKG.Installed[i]
		}
	}
	return nil
}

// HasDomain checks if a domain exists
func (m *Manifest) HasDomain(name string) bool {
	return m.GetDomain(name) != nil
}

// HasVPKGPackage checks if a VPKG package is installed
func (m *Manifest) HasVPKGPackage(name string) bool {
	return m.GetVPKGPackage(name) != nil
}

// ListDomains returns all domain names
func (m *Manifest) ListDomains() []string {
	names := make([]string, len(m.Domains))
	for i, domain := range m.Domains {
		names[i] = domain.Name
	}
	return names
}

// ListVPKGPackages returns all installed VPKG package names
func (m *Manifest) ListVPKGPackages() []string {
	names := make([]string, len(m.VPKG.Installed))
	for i, pkg := range m.VPKG.Installed {
		names[i] = pkg.Name
	}
	return names
}

// SetTemplateSource sets the template source information
func (m *Manifest) SetTemplateSource(source, version, templateType string) {
	m.Templates.Source = source
	m.Templates.Version = version
	m.Templates.Type = templateType
	m.Project.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

// SetMetadata sets custom metadata
func (m *Manifest) SetMetadata(key, value string) {
	if m.Metadata.Custom == nil {
		m.Metadata.Custom = make(map[string]string)
	}
	m.Metadata.Custom[key] = value
	m.Project.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

// Touch updates the UpdatedAt timestamp
func (m *Manifest) Touch() {
	m.Project.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}
