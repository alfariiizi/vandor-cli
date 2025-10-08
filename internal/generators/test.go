package generators

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alfariiizi/vandor-cli/internal/utils"
)

// TestType represents the type of test to generate
type TestType string

const (
	TestTypeUnit        TestType = "unit"
	TestTypeIntegration TestType = "integration"
	TestTypeBDD         TestType = "bdd"
)

// TestGeneratorOptions configures test generation
type TestGeneratorOptions struct {
	DomainName    string   // e.g., "order"
	ComponentName string   // e.g., "CreateOrder" (for usecase) or "Order" (for entity)
	ComponentType string   // "entity", "usecase", "service", etc.
	TestTypes     []TestType // Types of tests to generate
	ModuleName    string   // Go module name
}

// GenerateTest generates test files for a component
func GenerateTest(opts TestGeneratorOptions) error {
	if opts.ModuleName == "" {
		opts.ModuleName = utils.GetModuleName()
	}

	// Default to unit tests if no types specified
	if len(opts.TestTypes) == 0 {
		opts.TestTypes = []TestType{TestTypeUnit}
	}

	for _, testType := range opts.TestTypes {
		switch testType {
		case TestTypeUnit:
			if err := generateUnitTest(opts); err != nil {
				return fmt.Errorf("failed to generate unit test: %w", err)
			}
		case TestTypeIntegration:
			if err := generateIntegrationTest(opts); err != nil {
				return fmt.Errorf("failed to generate integration test: %w", err)
			}
		case TestTypeBDD:
			if err := generateBDDTest(opts); err != nil {
				return fmt.Errorf("failed to generate BDD test: %w", err)
			}
		default:
			return fmt.Errorf("unknown test type: %s", testType)
		}
	}

	return nil
}

// generateUnitTest creates a unit test file
func generateUnitTest(opts TestGeneratorOptions) error {
	var testPath string
	var testContent string

	switch opts.ComponentType {
	case "entity":
		testPath = filepath.Join("internal", "domain", opts.DomainName, "core", "entity", opts.ComponentName+"_test.go")
		testContent = generateEntityUnitTest(opts)
	case "usecase":
		testPath = filepath.Join("internal", "domain", opts.DomainName, "application", opts.ComponentName+"_test.go")
		testContent = generateUseCaseUnitTest(opts)
	case "service":
		// Services are in internal/core/service/{group}/
		parts := strings.Split(opts.ComponentName, "/")
		if len(parts) != 2 {
			return fmt.Errorf("service component must be in format 'group/ServiceName'")
		}
		group := parts[0]
		serviceName := parts[1]
		testPath = filepath.Join("internal", "core", "service", group, serviceName+"_test.go")
		testContent = generateServiceUnitTest(opts, group, serviceName)
	default:
		return fmt.Errorf("unsupported component type for unit tests: %s", opts.ComponentType)
	}

	return writeTestFile(testPath, testContent)
}

// generateIntegrationTest creates an integration test file
func generateIntegrationTest(opts TestGeneratorOptions) error {
	testPath := filepath.Join("internal", "domain", opts.DomainName, "test", "integration", opts.ComponentName+"_integration_test.go")
	testContent := generateIntegrationTestContent(opts)
	return writeTestFile(testPath, testContent)
}

// generateBDDTest creates a BDD spec test file
func generateBDDTest(opts TestGeneratorOptions) error {
	// Create both feature file and step definitions
	featurePath := filepath.Join("internal", "domain", opts.DomainName, "test", "features", opts.ComponentName+".feature")
	stepsPath := filepath.Join("internal", "domain", opts.DomainName, "test", "features", opts.ComponentName+"_steps_test.go")

	featureContent := generateFeatureFile(opts)
	stepsContent := generateStepsFile(opts)

	if err := writeTestFile(featurePath, featureContent); err != nil {
		return err
	}
	return writeTestFile(stepsPath, stepsContent)
}

// generateEntityUnitTest generates unit test content for an entity
func generateEntityUnitTest(opts TestGeneratorOptions) string {
	lowerName := strings.ToLower(opts.ComponentName)
	return fmt.Sprintf(`package entity

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test%s_Creation(t *testing.T) {
	// Arrange
	id := uuid.New()
	now := time.Now()

	// Act
	%s := &%s{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Assert
	assert.NotNil(t, %s)
	assert.Equal(t, id, %s.ID)
	assert.Equal(t, now, %s.CreatedAt)
	assert.Equal(t, now, %s.UpdatedAt)
}

func Test%s_Validation(t *testing.T) {
	tests := []struct {
		name    string
		%s  *%s
		wantErr bool
	}{
		{
			name: "valid %s",
			%s: &%s{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			wantErr: false,
		},
		// TODO: Add more test cases
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: Implement validation logic
			// err := tt.%s.Validate()
			// if tt.wantErr {
			// 	require.Error(t, err)
			// } else {
			// 	require.NoError(t, err)
			// }
		})
	}
}
`,
		opts.ComponentName,
		lowerName, opts.ComponentName,
		lowerName, lowerName, lowerName, lowerName,
		opts.ComponentName,
		lowerName, opts.ComponentName,
		lowerName,
		lowerName, opts.ComponentName,
		lowerName,
	)
}

// generateUseCaseUnitTest generates unit test content for a use case
func generateUseCaseUnitTest(opts TestGeneratorOptions) string {
	_ = strings.ToLower(opts.ComponentName) // lowerName - reserved for future use
	_ = opts.ComponentName + "Test"         // testName - reserved for future use

	return fmt.Sprintf(`package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"%s/internal/domain/%s/test/mock"
)

func Test%s_Execute(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*mock.%sRepository)
		wantErr bool
	}{
		{
			name: "success",
			setup: func(repo *mock.%sRepository) {
				// TODO: Setup mock expectations
			},
			wantErr: false,
		},
		{
			name: "repository error",
			setup: func(repo *mock.%sRepository) {
				// TODO: Setup mock expectations for error case
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := new(mock.%sRepository)
			if tt.setup != nil {
				tt.setup(mockRepo)
			}

			// TODO: Create use case instance
			// useCase := New%s(mockRepo)

			// Act
			ctx := context.Background()
			// TODO: Execute use case
			// err := useCase.Execute(ctx)

			// Assert
			// if tt.wantErr {
			// 	require.Error(t, err)
			// } else {
			// 	require.NoError(t, err)
			// }

			// Verify mock expectations
			mockRepo.AssertExpectations(t)
		})
	}
}
`,
		opts.ModuleName, opts.DomainName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
	)
}

// generateServiceUnitTest generates unit test content for a service
func generateServiceUnitTest(opts TestGeneratorOptions, group, serviceName string) string {
	packageName := group + "_service"
	return fmt.Sprintf(`package %s

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test%s_Execute(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			name:    "success",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			// TODO: Setup dependencies

			// service := New%s(/* dependencies */)

			// Act
			ctx := context.Background()
			// TODO: Execute service method
			// err := service.Execute(ctx)

			// Assert
			// if tt.wantErr {
			// 	require.Error(t, err)
			// } else {
			// 	require.NoError(t, err)
			// }
		})
	}
}
`,
		packageName,
		serviceName,
		serviceName,
	)
}

// generateIntegrationTestContent generates integration test content
func generateIntegrationTestContent(opts TestGeneratorOptions) string {
	return fmt.Sprintf(`package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"%s/internal/domain/%s/test/fixture"
)

type %sIntegrationTestSuite struct {
	suite.Suite
	ctx context.Context
	// TODO: Add testcontainers and dependencies
}

func (suite *%sIntegrationTestSuite) SetupSuite() {
	suite.ctx = context.Background()
	// TODO: Initialize testcontainers
	// TODO: Setup database, redis, etc.
}

func (suite *%sIntegrationTestSuite) TearDownSuite() {
	// TODO: Cleanup testcontainers
}

func (suite *%sIntegrationTestSuite) SetupTest() {
	// TODO: Clean database before each test
}

func (suite *%sIntegrationTestSuite) Test%s_FullWorkflow() {
	// Arrange
	// TODO: Use fixture builder
	// entity := fixture.New%sBuilder().Build()

	// Act
	// TODO: Execute full workflow

	// Assert
	// TODO: Verify results
}

func Test%sIntegrationTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	suite.Run(t, new(%sIntegrationTestSuite))
}
`,
		opts.ModuleName, opts.DomainName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
	)
}

// generateFeatureFile generates a Gherkin feature file
func generateFeatureFile(opts TestGeneratorOptions) string {
	return fmt.Sprintf(`Feature: %s
  As a user
  I want to %s
  So that I can achieve my goal

  Scenario: Successful %s
    Given a valid request
    When I execute %s
    Then the operation should succeed
    And the result should be correct

  Scenario: Failed %s
    Given an invalid request
    When I execute %s
    Then the operation should fail
    And an appropriate error should be returned
`,
		opts.ComponentName,
		strings.ToLower(opts.ComponentName),
		strings.ToLower(opts.ComponentName),
		strings.ToLower(opts.ComponentName),
		strings.ToLower(opts.ComponentName),
		strings.ToLower(opts.ComponentName),
	)
}

// generateStepsFile generates Godog step definitions
func generateStepsFile(opts TestGeneratorOptions) string {
	packageName := "features"
	return fmt.Sprintf(`package %s

import (
	"context"

	"github.com/cucumber/godog"
)

type %sContext struct {
	ctx    context.Context
	result interface{}
	err    error
}

func (c *%sContext) aValidRequest() error {
	// TODO: Setup valid request
	return nil
}

func (c *%sContext) anInvalidRequest() error {
	// TODO: Setup invalid request
	return nil
}

func (c *%sContext) iExecute%s() error {
	// TODO: Execute the operation
	return nil
}

func (c *%sContext) theOperationShouldSucceed() error {
	if c.err != nil {
		return c.err
	}
	return nil
}

func (c *%sContext) theResultShouldBeCorrect() error {
	// TODO: Verify result
	return nil
}

func (c *%sContext) theOperationShouldFail() error {
	if c.err == nil {
		return godog.ErrPending
	}
	return nil
}

func (c *%sContext) anAppropriateErrorShouldBeReturned() error {
	// TODO: Verify error type
	return nil
}

func Initialize%sScenario(ctx *godog.ScenarioContext) {
	c := &%sContext{
		ctx: context.Background(),
	}

	ctx.Step(` + "`" + `^a valid request$` + "`" + `, c.aValidRequest)
	ctx.Step(` + "`" + `^an invalid request$` + "`" + `, c.anInvalidRequest)
	ctx.Step(` + "`" + `^I execute %s$` + "`" + `, c.iExecute%s)
	ctx.Step(` + "`" + `^the operation should succeed$` + "`" + `, c.theOperationShouldSucceed)
	ctx.Step(` + "`" + `^the result should be correct$` + "`" + `, c.theResultShouldBeCorrect)
	ctx.Step(` + "`" + `^the operation should fail$` + "`" + `, c.theOperationShouldFail)
	ctx.Step(` + "`" + `^an appropriate error should be returned$` + "`" + `, c.anAppropriateErrorShouldBeReturned)
}
`,
		packageName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName, opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		opts.ComponentName,
		strings.ToLower(opts.ComponentName), opts.ComponentName,
	)
}

// writeTestFile writes test content to file
func writeTestFile(path, content string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Check if file already exists
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("test file already exists: %s", path)
	}

	// Write file
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write test file %s: %w", path, err)
	}

	fmt.Printf("✅ Generated test file: %s\n", path)
	return nil
}
