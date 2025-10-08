package main

import (
	"fmt"
	"os"

	"github.com/alfariiizi/vandor-cli/internal/generators"
)

func main() {
	// Paths - use absolute paths
	hexagonalTemplatePath := "/home/alfarizi/dev/golang/vandor/alfariiizi-vandor/vandor-new-ddd/vandor-template-hexagonal"
	templateBasePath := "/home/alfarizi/dev/golang/vandor/alfariiizi-vandor/vandor-new-ddd/vandor-template-base"
	testProjectPath := "/home/alfarizi/dev/golang/vandor/alfariiizi-vandor/vandor-new-ddd/vandor/test-output-hexagonal"

	// Clean up
	os.RemoveAll(testProjectPath)

	// First, create a minimal project
	fmt.Println("🚀 Creating minimal project...")

	initOpts := generators.InitProjectOptions{
		ProjectName:      "hexagonal-test",
		ModuleName:       "github.com/example/hexagonal-test",
		Architecture:     "hexagonal",
		TemplateBasePath: templateBasePath,
		TargetDir:        testProjectPath,
	}

	if err := generators.InitProject(initOpts); err != nil {
		fmt.Printf("❌ Failed to init project: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Minimal project created\n")

	// Generate Order domain
	fmt.Println("📦 Generating Order domain...")
	orderData := generators.HexagonalDomainData{
		ModuleName: "github.com/example/hexagonal-test",
		DomainName: "order",
		EntityName: "Order",
		TableName:  "orders",
	}

	if err := generators.GenerateHexagonalDomain(hexagonalTemplatePath, testProjectPath, orderData); err != nil {
		fmt.Printf("❌ Failed to generate Order domain: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Order domain generated\n")

	// Generate repository implementation
	fmt.Println("💾 Generating Order repository...")
	if err := generators.GenerateHexagonalRepository(hexagonalTemplatePath, testProjectPath, orderData); err != nil {
		fmt.Printf("❌ Failed to generate repository: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Order repository generated\n")

	// Generate HTTP handler
	fmt.Println("🌐 Generating CreateOrder HTTP handler...")
	handlerData := generators.HexagonalHandlerData{
		ModuleName:  "github.com/example/hexagonal-test",
		DomainName:  "order",
		EntityName:  "Order",
		HandlerName: "CreateOrder",
		UseCaseName: "CreateOrder",
		Method:      "Post",
		Path:        "/api/v1/orders",
		OperationID: "createOrder",
		Summary:     "Create a new order",
		Description: "Creates a new order in the system",
	}

	if err := generators.GenerateHexagonalHandler(hexagonalTemplatePath, testProjectPath, handlerData); err != nil {
		fmt.Printf("❌ Failed to generate handler: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ CreateOrder handler generated\n")

	// Summary
	fmt.Println("===================================================")
	fmt.Println("🎉 Hexagonal project structure generated successfully!")
	fmt.Println("📁 Location:", testProjectPath)
	fmt.Println("\nGenerated structure:")
	fmt.Println("  internal/domain/order/")
	fmt.Println("    ├── core/entity/")
	fmt.Println("    ├── core/value/")
	fmt.Println("    ├── port/")
	fmt.Println("    ├── application/")
	fmt.Println("    └── test/")
	fmt.Println("  internal/adapter/")
	fmt.Println("    ├── storage/order/")
	fmt.Println("    └── http/order/")
	fmt.Println("===================================================")
}
