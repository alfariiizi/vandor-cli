package generators

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// HexagonalDomainData holds data for hexagonal domain generation
type HexagonalDomainData struct {
	ModuleName string // e.g., github.com/example/myproject
	Name       string // e.g., Order (PascalCase) - maps to {{.Name}} in templates
	LowerName  string // e.g., order (lowercase) - maps to {{.LowerName}} in templates
	TableName  string // e.g., orders (plural, lowercase)
	// Legacy fields for backwards compatibility (deprecated, use Name/LowerName)
	DomainName string // same as LowerName
	EntityName string // same as Name
}

// HexagonalUseCaseData holds data for use case generation
type HexagonalUseCaseData struct {
	ModuleName  string // e.g., github.com/example/myproject
	DomainName  string // e.g., order
	EntityName  string // e.g., Order
	UseCaseName string // e.g., CreateOrder
}

// HexagonalHandlerData holds data for HTTP handler generation
type HexagonalHandlerData struct {
	ModuleName  string // Module path
	DomainName  string // Domain name (lowercase)
	EntityName  string // Entity name (PascalCase)
	HandlerName string // Handler name (e.g., CreateOrder)
	UseCaseName string // Use case name (e.g., CreateOrder)
	Method      string // HTTP method (Get, Post, Put, Delete)
	Path        string // HTTP path (e.g., /api/v1/orders)
	OperationID string // Operation ID for OpenAPI
	Summary     string // Short summary
	Description string // Detailed description
}

// GenerateHexagonalDomain generates a complete hexagonal domain structure
func GenerateHexagonalDomain(templateDir, projectDir string, data HexagonalDomainData) error {
	// Normalize data - ensure both old and new field names are set
	if data.Name == "" && data.EntityName != "" {
		data.Name = data.EntityName
	}
	if data.LowerName == "" && data.DomainName != "" {
		data.LowerName = data.DomainName
	}
	// Set legacy fields for backwards compatibility
	data.DomainName = data.LowerName
	data.EntityName = data.Name

	// Domain template path
	domainTemplatePath := filepath.Join(templateDir, "domain-template")

	// Target domain path
	domainPath := filepath.Join(projectDir, "internal", "domain", data.LowerName)

	// Create domain directory
	if err := os.MkdirAll(domainPath, 0755); err != nil {
		return fmt.Errorf("failed to create domain directory: %w", err)
	}

	// Process hexagonal domain templates
	return processHexagonalDomainTemplates(domainTemplatePath, domainPath, data)
}

// processHexagonalDomainTemplates processes domain templates with hexagonal-specific data
func processHexagonalDomainTemplates(srcDir, destDir string, data HexagonalDomainData) error {
	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Get relative path
		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}

		// Destination path
		destPath := filepath.Join(destDir, relPath)

		// Handle directories
		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}

		// Process template files
		if strings.HasSuffix(path, ".tmpl") {
			destPath = strings.TrimSuffix(destPath, ".tmpl")
			return processHexagonalTemplate(path, destPath, data)
		}

		// Copy non-template files
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destPath, content, 0644)
	})
}

// processHexagonalTemplate processes a single hexagonal template file
func processHexagonalTemplate(srcPath, destPath string, data HexagonalDomainData) error {
	content, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read template: %w", err)
	}

	// Replace template variables (support both old and new field names)
	result := string(content)
	result = strings.ReplaceAll(result, "{{.ModuleName}}", data.ModuleName)
	result = strings.ReplaceAll(result, "{{.Name}}", data.Name)
	result = strings.ReplaceAll(result, "{{.LowerName}}", data.LowerName)
	result = strings.ReplaceAll(result, "{{.TableName}}", data.TableName)
	// Legacy field names (deprecated but still supported)
	result = strings.ReplaceAll(result, "{{.DomainName}}", data.LowerName)
	result = strings.ReplaceAll(result, "{{.EntityName}}", data.Name)

	// Write to destination
	if err := os.WriteFile(destPath, []byte(result), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// GenerateHexagonalUseCase generates a use case for hexagonal architecture
func GenerateHexagonalUseCase(templateDir, projectDir string, data HexagonalUseCaseData) error {
	// Use case template
	templatePath := filepath.Join(templateDir, "domain-template", "application", "create.go.tmpl")

	// Destination path
	useCaseFileName := strings.ToLower(toSnakeCase(data.UseCaseName)) + ".go"
	destPath := filepath.Join(projectDir, "internal", "domain", data.DomainName, "application", useCaseFileName)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	// Read template
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return err
	}

	// Replace variables
	result := string(content)
	result = strings.ReplaceAll(result, "{{.ModuleName}}", data.ModuleName)
	result = strings.ReplaceAll(result, "{{.DomainName}}", data.DomainName)
	result = strings.ReplaceAll(result, "{{.EntityName}}", data.EntityName)
	result = strings.ReplaceAll(result, "Create{{.EntityName}}", data.UseCaseName)

	return os.WriteFile(destPath, []byte(result), 0644)
}

// GenerateHexagonalHandler generates an HTTP handler
func GenerateHexagonalHandler(templateDir, projectDir string, data HexagonalHandlerData) error {
	templatePath := filepath.Join(templateDir, "adapter-template", "http", "handler.go.tmpl")

	// Destination path
	handlerFileName := strings.ToLower(toSnakeCase(data.HandlerName)) + ".go"
	destPath := filepath.Join(projectDir, "internal", "adapter", "http", data.DomainName, handlerFileName)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	// Read template
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return err
	}

	// Replace variables
	result := string(content)
	result = strings.ReplaceAll(result, "{{.ModuleName}}", data.ModuleName)
	result = strings.ReplaceAll(result, "{{.DomainName}}", data.DomainName)
	result = strings.ReplaceAll(result, "{{.EntityName}}", data.EntityName)
	result = strings.ReplaceAll(result, "{{.HandlerName}}", data.HandlerName)
	result = strings.ReplaceAll(result, "{{.UseCaseName}}", data.UseCaseName)
	result = strings.ReplaceAll(result, "{{.Method}}", data.Method)
	result = strings.ReplaceAll(result, "{{.Path}}", data.Path)
	result = strings.ReplaceAll(result, "{{.OperationID}}", data.OperationID)
	result = strings.ReplaceAll(result, "{{.Summary}}", data.Summary)
	result = strings.ReplaceAll(result, "{{.Description}}", data.Description)

	return os.WriteFile(destPath, []byte(result), 0644)
}

// GenerateHexagonalRepository generates a repository implementation
func GenerateHexagonalRepository(templateDir, projectDir string, data HexagonalDomainData) error {
	templatePath := filepath.Join(templateDir, "adapter-template", "storage", "repository.go.tmpl")

	// Destination path
	repoFileName := strings.ToLower(data.EntityName) + "_repository.go"
	destPath := filepath.Join(projectDir, "internal", "adapter", "storage", data.DomainName, repoFileName)

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	// Read template
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return err
	}

	// Replace variables
	result := string(content)
	result = strings.ReplaceAll(result, "{{.ModuleName}}", data.ModuleName)
	result = strings.ReplaceAll(result, "{{.DomainName}}", data.DomainName)
	result = strings.ReplaceAll(result, "{{.EntityName}}", data.EntityName)
	result = strings.ReplaceAll(result, "{{.TableName}}", data.TableName)

	return os.WriteFile(destPath, []byte(result), 0644)
}

// toSnakeCase converts PascalCase to snake_case
func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return strings.ToLower(string(result))
}
