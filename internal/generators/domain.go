package generators

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alfariiizi/vandor-cli/internal/manifest"
	"github.com/alfariiizi/vandor-cli/internal/utils"
)

type DomainData struct {
	ModuleName string // e.g., "github.com/alfariiizi/vandor-cli"
	Name       string // e.g., "User"
	LowerName  string // e.g., "user"
}

func GenerateDomain(domainName string) error {
	if domainName == "" {
		return fmt.Errorf("domain name cannot be empty")
	}

	// Capitalize first letter
	domainName = strings.ToUpper(domainName[:1]) + domainName[1:]

	data := DomainData{
		ModuleName: utils.GetModuleName(),
		Name:       domainName,
		LowerName:  strings.ToLower(domainName),
	}

	// Check if domain already exists (hexagonal structure: internal/domain/{name}/)
	domainDir := filepath.Join("internal", "domain", data.LowerName)
	if _, err := os.Stat(domainDir); err == nil {
		// Check if it's a hexagonal domain (has core/, port/, application/)
		if isHexagonalDomain(domainDir) {
			return fmt.Errorf("domain %s already exists at %s", domainName, domainDir)
		}
	}

	// Find domain template directory
	templateDir, err := findDomainTemplateDir()
	if err != nil {
		return fmt.Errorf("failed to find domain template: %w", err)
	}

	// Generate hexagonal domain structure from templates
	hexData := HexagonalDomainData{
		ModuleName: data.ModuleName,
		Name:       data.Name,
		LowerName:  data.LowerName,
		TableName:  pluralize(data.LowerName),
	}

	if err := GenerateHexagonalDomain(templateDir, ".", hexData); err != nil {
		return fmt.Errorf("failed to generate hexagonal domain: %w", err)
	}

	// Update manifest
	if err := updateManifestWithDomain(domainName); err != nil {
		// Non-fatal: warn but don't fail
		fmt.Printf("Warning: failed to update manifest: %v\n", err)
	}

	fmt.Printf("Domain %s created successfully at %s\n", domainName, domainDir)
	fmt.Printf("\nHexagonal architecture structure created:\n")
	fmt.Printf("  %s/\n", domainDir)
	fmt.Printf("  ├── module.go              # FX module\n")
	fmt.Printf("  ├── core/\n")
	fmt.Printf("  │   ├── entity/           # Domain entities\n")
	fmt.Printf("  │   └── value/            # Value objects and errors\n")
	fmt.Printf("  ├── port/                 # Interfaces (repository)\n")
	fmt.Printf("  ├── application/          # Use cases\n")
	fmt.Printf("  │   ├── create.go\n")
	fmt.Printf("  │   ├── get.go\n")
	fmt.Printf("  │   ├── update.go\n")
	fmt.Printf("  │   └── delete.go\n")
	fmt.Printf("  └── test/                 # Tests, fixtures, mocks\n")
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("  1. Edit entity fields in: %s/core/entity/%s.go\n", domainDir, data.LowerName)
	fmt.Printf("  2. Implement business logic in application use cases\n")
	fmt.Printf("  3. Create repository adapter: vandor add adapter storage/%s\n", data.LowerName)
	fmt.Printf("  4. Create HTTP handlers: vandor add handler %s/Create\n", data.LowerName)

	return nil
}

// updateManifestWithDomain updates the manifest when a domain is created
func updateManifestWithDomain(domainName string) error {
	return manifest.UpdateWithDomain(domainName, "")
}

// isHexagonalDomain checks if a directory contains hexagonal domain structure
func isHexagonalDomain(domainDir string) bool {
	// Check for core/, port/, application/ subdirectories
	requiredDirs := []string{"core", "port", "application"}
	for _, dir := range requiredDirs {
		path := filepath.Join(domainDir, dir)
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

// findDomainTemplateDir finds the domain template directory
func findDomainTemplateDir() (string, error) {
	// Get executable path
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		// Try relative to executable (for development and installed version)
		exeCandidates := []string{
			filepath.Join(exeDir, "../vandor-template-base/internal/domain"),
			filepath.Join(exeDir, "../../vandor-template-base/internal/domain"),
			filepath.Join(exeDir, "../../../vandor-template-base/internal/domain"),
			filepath.Join(exeDir, "vandor-template-base/internal/domain"),
		}
		for _, candidate := range exeCandidates {
			if info, err := os.Stat(candidate); err == nil && info.IsDir() {
				abs, _ := filepath.Abs(candidate)
				return abs, nil
			}
		}
	}

	// Try relative to current directory (fallback for development)
	candidates := []string{
		"../vandor-template-base/internal/domain",
		"../../vandor-template-base/internal/domain",
		"./vandor-template-base/internal/domain",
	}

	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			abs, _ := filepath.Abs(candidate)
			return abs, nil
		}
	}

	return "", fmt.Errorf("domain template directory not found (searched executable dir and: %v)", candidates)
}

// pluralize converts singular to plural (simple English rules)
func pluralize(s string) string {
	// Handle special cases
	specials := map[string]string{
		"person": "people",
		"child":  "children",
		"mouse":  "mice",
		"goose":  "geese",
	}
	if plural, ok := specials[s]; ok {
		return plural
	}

	// Simple rules
	if strings.HasSuffix(s, "s") || strings.HasSuffix(s, "x") ||
		strings.HasSuffix(s, "ch") || strings.HasSuffix(s, "sh") {
		return s + "es"
	}
	if strings.HasSuffix(s, "y") && len(s) > 1 {
		// consonant + y -> ies
		if !isVowel(rune(s[len(s)-2])) {
			return s[:len(s)-1] + "ies"
		}
	}
	return s + "s"
}

// isVowel checks if a rune is a vowel
func isVowel(r rune) bool {
	vowels := "aeiouAEIOU"
	return strings.ContainsRune(vowels, r)
}
