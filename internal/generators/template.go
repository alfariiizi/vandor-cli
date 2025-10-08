package generators

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// TemplateData holds data for template processing
type TemplateData struct {
	ProjectName      string
	ModuleName       string
	ArchitectureType string
	License          string
}

// TemplateProcessor processes template files
type TemplateProcessor struct {
	data TemplateData
}

// NewTemplateProcessor creates a new template processor
func NewTemplateProcessor(data TemplateData) *TemplateProcessor {
	return &TemplateProcessor{data: data}
}

// ProcessDirectory copies and processes a template directory
func (tp *TemplateProcessor) ProcessDirectory(srcDir, destDir string) error {
	// Create destination directory
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Walk through source directory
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

		// Process files
		return tp.processFile(path, destPath)
	})
}

// processFile processes a single template file
func (tp *TemplateProcessor) processFile(srcPath, destPath string) error {
	// Check if file needs template processing
	if strings.HasSuffix(srcPath, ".tmpl") {
		// Remove .tmpl extension from destination
		destPath = strings.TrimSuffix(destPath, ".tmpl")
		return tp.processTemplateFile(srcPath, destPath)
	}

	// Files to skip template processing (they have their own template syntax)
	skipFiles := []string{
		"taskfile.yaml",
		"Taskfile.yaml",
		"taskfile.yml",
		"Taskfile.yml",
	}

	baseName := filepath.Base(srcPath)
	for _, skip := range skipFiles {
		if baseName == skip {
			return tp.copyFile(srcPath, destPath)
		}
	}

	// For non-template files, check if they contain template markers
	content, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", srcPath, err)
	}

	// If file contains template markers, process it
	if strings.Contains(string(content), "{{.") {
		return tp.processTemplateContent(content, destPath)
	}

	// Otherwise, just copy the file
	return tp.copyFile(srcPath, destPath)
}

// processTemplateFile processes a .tmpl file
func (tp *TemplateProcessor) processTemplateFile(srcPath, destPath string) error {
	content, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read template file %s: %w", srcPath, err)
	}

	return tp.processTemplateContent(content, destPath)
}

// processTemplateContent processes template content and writes to destination
func (tp *TemplateProcessor) processTemplateContent(content []byte, destPath string) error {
	// Parse template
	tmpl, err := template.New("file").Parse(string(content))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// Create destination file
	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file %s: %w", destPath, err)
	}
	defer destFile.Close()

	// Execute template
	if err := tmpl.Execute(destFile, tp.data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

// copyFile copies a file from src to dest
func (tp *TemplateProcessor) copyFile(srcPath, destPath string) error {
	content, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", srcPath, err)
	}

	if err := os.WriteFile(destPath, content, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", destPath, err)
	}

	return nil
}

// GenerateFromTemplate generates a project from a template directory
func GenerateFromTemplate(templateDir, projectDir string, data TemplateData) error {
	processor := NewTemplateProcessor(data)
	return processor.ProcessDirectory(templateDir, projectDir)
}
