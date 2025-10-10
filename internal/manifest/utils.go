package manifest

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Merge merges two manifests, with the second one taking precedence
func Merge(base, override *Manifest) *Manifest {
	merged := *base

	// Override project info if provided
	if override.Project.Name != "" {
		merged.Project.Name = override.Project.Name
	}
	if override.Project.Module != "" {
		merged.Project.Module = override.Project.Module
	}
	if override.Project.Architecture != "" {
		merged.Project.Architecture = override.Project.Architecture
	}
	if override.Project.GoVersion != "" {
		merged.Project.GoVersion = override.Project.GoVersion
	}
	if override.Project.Description != "" {
		merged.Project.Description = override.Project.Description
	}

	// Merge domains (by name)
	domainMap := make(map[string]DomainInfo)
	for _, domain := range merged.Domains {
		domainMap[domain.Name] = domain
	}
	for _, domain := range override.Domains {
		domainMap[domain.Name] = domain
	}

	merged.Domains = make([]DomainInfo, 0, len(domainMap))
	for _, domain := range domainMap {
		merged.Domains = append(merged.Domains, domain)
	}

	// Merge VPKG packages (by name)
	pkgMap := make(map[string]VPKGPackage)
	for _, pkg := range merged.VPKG.Installed {
		pkgMap[pkg.Name] = pkg
	}
	for _, pkg := range override.VPKG.Installed {
		pkgMap[pkg.Name] = pkg
	}

	merged.VPKG.Installed = make([]VPKGPackage, 0, len(pkgMap))
	for _, pkg := range pkgMap {
		merged.VPKG.Installed = append(merged.VPKG.Installed, pkg)
	}

	// Override template info if provided
	if override.Templates.Source != "" {
		merged.Templates.Source = override.Templates.Source
	}
	if override.Templates.Version != "" {
		merged.Templates.Version = override.Templates.Version
	}
	if override.Templates.Type != "" {
		merged.Templates.Type = override.Templates.Type
	}

	// Merge metadata
	if override.Metadata.GeneratedBy != "" {
		merged.Metadata.GeneratedBy = override.Metadata.GeneratedBy
	}
	if override.Metadata.CLIVersion != "" {
		merged.Metadata.CLIVersion = override.Metadata.CLIVersion
	}
	for key, value := range override.Metadata.Custom {
		if merged.Metadata.Custom == nil {
			merged.Metadata.Custom = make(map[string]string)
		}
		merged.Metadata.Custom[key] = value
	}

	merged.Touch()

	return &merged
}

// Export exports the manifest to a string (YAML format)
func (m *Manifest) Export() (string, error) {
	data, err := yaml.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Import imports a manifest from a string (YAML format)
func Import(data string) (*Manifest, error) {
	var manifest Manifest
	if err := yaml.Unmarshal([]byte(data), &manifest); err != nil {
		return nil, err
	}
	return &manifest, nil
}

// Diff computes the differences between two manifests
func Diff(old, new *Manifest) *ManifestDiff {
	diff := &ManifestDiff{
		ProjectChanges:  []string{},
		DomainsAdded:    []string{},
		DomainsRemoved:  []string{},
		PackagesAdded:   []string{},
		PackagesRemoved: []string{},
		OtherChanges:    []string{},
	}

	// Project changes
	if old.Project.Name != new.Project.Name {
		diff.ProjectChanges = append(diff.ProjectChanges, fmt.Sprintf("Name: %s → %s", old.Project.Name, new.Project.Name))
	}
	if old.Project.Module != new.Project.Module {
		diff.ProjectChanges = append(diff.ProjectChanges, fmt.Sprintf("Module: %s → %s", old.Project.Module, new.Project.Module))
	}
	if old.Project.Architecture != new.Project.Architecture {
		diff.ProjectChanges = append(diff.ProjectChanges, fmt.Sprintf("Architecture: %s → %s", old.Project.Architecture, new.Project.Architecture))
	}
	if old.Project.GoVersion != new.Project.GoVersion {
		diff.ProjectChanges = append(diff.ProjectChanges, fmt.Sprintf("Go Version: %s → %s", old.Project.GoVersion, new.Project.GoVersion))
	}

	// Domain changes
	oldDomains := make(map[string]bool)
	for _, domain := range old.Domains {
		oldDomains[domain.Name] = true
	}

	newDomains := make(map[string]bool)
	for _, domain := range new.Domains {
		newDomains[domain.Name] = true
		if !oldDomains[domain.Name] {
			diff.DomainsAdded = append(diff.DomainsAdded, domain.Name)
		}
	}

	for _, domain := range old.Domains {
		if !newDomains[domain.Name] {
			diff.DomainsRemoved = append(diff.DomainsRemoved, domain.Name)
		}
	}

	// VPKG package changes
	oldPackages := make(map[string]bool)
	for _, pkg := range old.VPKG.Installed {
		oldPackages[pkg.Name] = true
	}

	newPackages := make(map[string]bool)
	for _, pkg := range new.VPKG.Installed {
		newPackages[pkg.Name] = true
		if !oldPackages[pkg.Name] {
			diff.PackagesAdded = append(diff.PackagesAdded, pkg.Name)
		}
	}

	for _, pkg := range old.VPKG.Installed {
		if !newPackages[pkg.Name] {
			diff.PackagesRemoved = append(diff.PackagesRemoved, pkg.Name)
		}
	}

	// Template changes
	if old.Templates.Source != new.Templates.Source {
		diff.OtherChanges = append(diff.OtherChanges, fmt.Sprintf("Template Source: %s → %s", old.Templates.Source, new.Templates.Source))
	}
	if old.Templates.Version != new.Templates.Version {
		diff.OtherChanges = append(diff.OtherChanges, fmt.Sprintf("Template Version: %s → %s", old.Templates.Version, new.Templates.Version))
	}

	return diff
}

// ManifestDiff represents differences between two manifests
type ManifestDiff struct {
	ProjectChanges  []string
	DomainsAdded    []string
	DomainsRemoved  []string
	PackagesAdded   []string
	PackagesRemoved []string
	OtherChanges    []string
}

// HasChanges returns true if there are any changes
func (d *ManifestDiff) HasChanges() bool {
	return len(d.ProjectChanges) > 0 ||
		len(d.DomainsAdded) > 0 ||
		len(d.DomainsRemoved) > 0 ||
		len(d.PackagesAdded) > 0 ||
		len(d.PackagesRemoved) > 0 ||
		len(d.OtherChanges) > 0
}

// String returns a human-readable representation of the diff
func (d *ManifestDiff) String() string {
	var sb strings.Builder

	if len(d.ProjectChanges) > 0 {
		sb.WriteString("Project Changes:\n")
		for _, change := range d.ProjectChanges {
			sb.WriteString(fmt.Sprintf("  • %s\n", change))
		}
	}

	if len(d.DomainsAdded) > 0 {
		sb.WriteString("\nDomains Added:\n")
		for _, domain := range d.DomainsAdded {
			sb.WriteString(fmt.Sprintf("  + %s\n", domain))
		}
	}

	if len(d.DomainsRemoved) > 0 {
		sb.WriteString("\nDomains Removed:\n")
		for _, domain := range d.DomainsRemoved {
			sb.WriteString(fmt.Sprintf("  - %s\n", domain))
		}
	}

	if len(d.PackagesAdded) > 0 {
		sb.WriteString("\nPackages Added:\n")
		for _, pkg := range d.PackagesAdded {
			sb.WriteString(fmt.Sprintf("  + %s\n", pkg))
		}
	}

	if len(d.PackagesRemoved) > 0 {
		sb.WriteString("\nPackages Removed:\n")
		for _, pkg := range d.PackagesRemoved {
			sb.WriteString(fmt.Sprintf("  - %s\n", pkg))
		}
	}

	if len(d.OtherChanges) > 0 {
		sb.WriteString("\nOther Changes:\n")
		for _, change := range d.OtherChanges {
			sb.WriteString(fmt.Sprintf("  • %s\n", change))
		}
	}

	if !d.HasChanges() {
		sb.WriteString("No changes detected\n")
	}

	return sb.String()
}

// Clone creates a deep copy of the manifest
func (m *Manifest) Clone() *Manifest {
	clone := *m

	// Deep copy domains
	clone.Domains = make([]DomainInfo, len(m.Domains))
	for i, domain := range m.Domains {
		clone.Domains[i] = domain
		clone.Domains[i].Components = make([]ComponentInfo, len(domain.Components))
		copy(clone.Domains[i].Components, domain.Components)
		clone.Domains[i].Tables = make([]string, len(domain.Tables))
		copy(clone.Domains[i].Tables, domain.Tables)
	}

	// Deep copy VPKG packages
	clone.VPKG.Installed = make([]VPKGPackage, len(m.VPKG.Installed))
	for i, pkg := range m.VPKG.Installed {
		clone.VPKG.Installed[i] = pkg
		clone.VPKG.Installed[i].Tags = make([]string, len(pkg.Tags))
		copy(clone.VPKG.Installed[i].Tags, pkg.Tags)
	}

	// Deep copy metadata
	if m.Metadata.Custom != nil {
		clone.Metadata.Custom = make(map[string]string)
		for k, v := range m.Metadata.Custom {
			clone.Metadata.Custom[k] = v
		}
	}

	return &clone
}

// Summary returns a summary of the manifest
type ManifestSummary struct {
	ProjectName    string
	Architecture   string
	DomainCount    int
	PackageCount   int
	ComponentCount int
}

// GetSummary returns a summary of the manifest
func (m *Manifest) GetSummary() *ManifestSummary {
	componentCount := 0
	for _, domain := range m.Domains {
		componentCount += len(domain.Components)
	}

	return &ManifestSummary{
		ProjectName:    m.Project.Name,
		Architecture:   m.Project.Architecture,
		DomainCount:    len(m.Domains),
		PackageCount:   len(m.VPKG.Installed),
		ComponentCount: componentCount,
	}
}

// String returns a human-readable summary
func (s *ManifestSummary) String() string {
	return fmt.Sprintf("Project: %s (%s)\nDomains: %d\nComponents: %d\nPackages: %d",
		s.ProjectName, s.Architecture, s.DomainCount, s.ComponentCount, s.PackageCount)
}
