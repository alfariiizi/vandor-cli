package manifest

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/alfariiizi/vandor-cli/internal/errors"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

// ValidationResult contains validation results
type ValidationResult struct {
	Valid    bool
	Errors   []ValidationError
	Warnings []string
}

// Validate validates the manifest
func (m *Manifest) Validate() *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []ValidationError{},
		Warnings: []string{},
	}

	// Validate version
	if m.Version == "" {
		result.addError("version", "Version is required")
	} else if m.Version != ManifestVersion {
		result.addWarning(fmt.Sprintf("Manifest version '%s' may not be compatible with current CLI (expected '%s')", m.Version, ManifestVersion))
	}

	// Validate project info
	result.validateProject(&m.Project)

	// Validate domains
	for i, domain := range m.Domains {
		result.validateDomain(&domain, i)
	}

	// Validate VPKG packages
	for i, pkg := range m.VPKG.Installed {
		result.validateVPKGPackage(&pkg, i)
	}

	// Validate templates
	result.validateTemplates(&m.Templates)

	return result
}

func (r *ValidationResult) addError(field, message string) {
	r.Valid = false
	r.Errors = append(r.Errors, ValidationError{
		Field:   field,
		Message: message,
	})
}

func (r *ValidationResult) addWarning(message string) {
	r.Warnings = append(r.Warnings, message)
}

func (r *ValidationResult) validateProject(project *ProjectInfo) {
	if project.Name == "" {
		r.addError("project.name", "Project name is required")
	} else if !isValidProjectName(project.Name) {
		r.addError("project.name", "Project name must be lowercase with hyphens (e.g., my-project)")
	}

	if project.Module == "" {
		r.addError("project.module", "Module path is required")
	} else if !isValidModulePath(project.Module) {
		r.addError("project.module", "Module path is invalid (e.g., github.com/user/project)")
	}

	if project.Architecture == "" {
		r.addError("project.architecture", "Architecture is required")
	} else if !isValidArchitecture(project.Architecture) {
		r.addWarning(fmt.Sprintf("Architecture '%s' is not a standard type (hexagonal, eda, clean, minimal)", project.Architecture))
	}

	if project.GoVersion == "" {
		r.addWarning("Go version is not specified")
	}

	if project.CreatedAt == "" {
		r.addError("project.created_at", "Created timestamp is required")
	}

	if project.UpdatedAt == "" {
		r.addError("project.updated_at", "Updated timestamp is required")
	}
}

func (r *ValidationResult) validateDomain(domain *DomainInfo, index int) {
	prefix := fmt.Sprintf("domains[%d]", index)

	if domain.Name == "" {
		r.addError(prefix+".name", "Domain name is required")
	} else if !isValidDomainName(domain.Name) {
		r.addError(prefix+".name", "Domain name must be PascalCase (e.g., Order, UserProfile)")
	}

	if domain.CreatedAt == "" {
		r.addError(prefix+".created_at", "Created timestamp is required")
	}

	// Validate components
	for i, component := range domain.Components {
		r.validateComponent(&component, fmt.Sprintf("%s.components[%d]", prefix, i))
	}

	// Check for table-based anti-pattern
	if len(domain.Tables) > 0 {
		tableNames := strings.Join(domain.Tables, ", ")
		if containsTableAntiPattern(domain.Tables) {
			r.addWarning(fmt.Sprintf("Domain '%s' may be table-based (tables: %s). Consider grouping by business capability instead.", domain.Name, tableNames))
		}
	}
}

func (r *ValidationResult) validateComponent(component *ComponentInfo, prefix string) {
	if component.Type == "" {
		r.addError(prefix+".type", "Component type is required")
	}

	if component.Name == "" {
		r.addError(prefix+".name", "Component name is required")
	}

	if component.CreatedAt == "" {
		r.addError(prefix+".created_at", "Created timestamp is required")
	}
}

func (r *ValidationResult) validateVPKGPackage(pkg *VPKGPackage, index int) {
	prefix := fmt.Sprintf("vpkg.installed[%d]", index)

	if pkg.Name == "" {
		r.addError(prefix+".name", "Package name is required")
	}

	if pkg.Version == "" {
		r.addError(prefix+".version", "Package version is required")
	}

	if pkg.Type == "" {
		r.addWarning(fmt.Sprintf("Package '%s' has no type specified", pkg.Name))
	} else if !isValidVPKGType(pkg.Type) {
		r.addWarning(fmt.Sprintf("Package '%s' has unknown type '%s' (expected: fx-module or cli-command)", pkg.Name, pkg.Type))
	}

	if pkg.InstalledAt == "" {
		r.addError(prefix+".installed_at", "Installation timestamp is required")
	}
}

func (r *ValidationResult) validateTemplates(templates *TemplateInfo) {
	if templates.Type == "" {
		r.addError("templates.type", "Template type is required")
	}

	if templates.Source == "" {
		r.addWarning("Template source is not specified")
	}

	if templates.Version == "" {
		r.addWarning("Template version is not specified")
	}
}

// Validation helper functions

func isValidProjectName(name string) bool {
	// Lowercase with hyphens: my-project
	matched, _ := regexp.MatchString(`^[a-z][a-z0-9-]*[a-z0-9]$`, name)
	return matched
}

func isValidModulePath(path string) bool {
	// Basic module path validation: github.com/user/repo
	return strings.Contains(path, "/")
}

func isValidArchitecture(arch string) bool {
	validArchitectures := []string{"hexagonal", "eda", "clean", "minimal"}
	for _, valid := range validArchitectures {
		if arch == valid {
			return true
		}
	}
	return false
}

func isValidDomainName(name string) bool {
	// PascalCase: Order, UserProfile
	matched, _ := regexp.MatchString(`^[A-Z][a-zA-Z0-9]*$`, name)
	return matched
}

func isValidVPKGType(pkgType string) bool {
	return pkgType == "fx-module" || pkgType == "cli-command"
}

func containsTableAntiPattern(tables []string) bool {
	// Check for common table suffixes that indicate table-based design
	tableSuffixes := []string{"_table", "s", "es"}

	for _, table := range tables {
		lowerTable := strings.ToLower(table)
		for _, suffix := range tableSuffixes {
			if strings.HasSuffix(lowerTable, suffix) {
				return true
			}
		}
	}

	return false
}

// ValidateOrError validates the manifest and returns an error if invalid
func (m *Manifest) ValidateOrError() error {
	result := m.Validate()

	if !result.Valid {
		errMsg := "Manifest validation failed:"
		for _, err := range result.Errors {
			errMsg += fmt.Sprintf("\n  - %s: %s", err.Field, err.Message)
		}

		return errors.New(errors.ErrCodeValidation, errMsg).
			WithSuggestion("Fix the validation errors in vandor.yaml").
			WithSuggestion("Run 'vandor validate' to check manifest integrity")
	}

	return nil
}

// CheckCompatibility checks if the manifest is compatible with the current CLI version
func CheckCompatibility(manifest *Manifest, cliVersion string) []string {
	warnings := []string{}

	// Check version compatibility
	if manifest.Version != ManifestVersion {
		warnings = append(warnings, fmt.Sprintf("Manifest version '%s' may not be fully compatible with CLI (expected '%s')", manifest.Version, ManifestVersion))
	}

	// Check for deprecated fields (future use)
	// if manifest.OldField != "" {
	//     warnings = append(warnings, "Field 'old_field' is deprecated, use 'new_field' instead")
	// }

	return warnings
}

// DetectConflicts detects potential conflicts in the manifest
func (m *Manifest) DetectConflicts() []string {
	conflicts := []string{}

	// Check for duplicate domain names
	domainNames := make(map[string]bool)
	for _, domain := range m.Domains {
		if domainNames[domain.Name] {
			conflicts = append(conflicts, fmt.Sprintf("Duplicate domain name: %s", domain.Name))
		}
		domainNames[domain.Name] = true
	}

	// Check for duplicate VPKG packages
	packageNames := make(map[string]bool)
	for _, pkg := range m.VPKG.Installed {
		if packageNames[pkg.Name] {
			conflicts = append(conflicts, fmt.Sprintf("Duplicate VPKG package: %s", pkg.Name))
		}
		packageNames[pkg.Name] = true
	}

	// Check for component conflicts within domains
	for _, domain := range m.Domains {
		componentKeys := make(map[string]bool)
		for _, component := range domain.Components {
			key := fmt.Sprintf("%s:%s", component.Type, component.Name)
			if componentKeys[key] {
				conflicts = append(conflicts, fmt.Sprintf("Duplicate component in domain '%s': %s %s", domain.Name, component.Type, component.Name))
			}
			componentKeys[key] = true
		}
	}

	return conflicts
}
