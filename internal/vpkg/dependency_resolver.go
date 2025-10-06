package vpkg

import (
	"fmt"
	"sort"
)

// DependencyResolver handles vpkg dependency resolution
type DependencyResolver struct {
	registryClient *RegistryClient
	installer      *Installer
}

// NewDependencyResolver creates a new dependency resolver
func NewDependencyResolver(registryURL string) *DependencyResolver {
	return &DependencyResolver{
		registryClient: NewRegistryClient(registryURL),
		installer:      NewInstaller(registryURL),
	}
}

// ResolveDependencies builds a dependency graph and creates an installation plan
func (dr *DependencyResolver) ResolveDependencies(packageName string) (*InstallPlan, error) {
	// Build dependency graph
	graph, err := dr.buildDependencyGraph(packageName)
	if err != nil {
		return nil, fmt.Errorf("failed to build dependency graph: %w", err)
	}

	// Check for conflicts
	conflicts := dr.detectConflicts(graph)
	if len(conflicts) > 0 {
		return nil, fmt.Errorf("dependency conflicts detected: %v", conflicts)
	}

	// Create installation plan
	plan := dr.createInstallationPlan(graph)

	return plan, nil
}

// InstallWithDependencies installs a package and all its dependencies
func (dr *DependencyResolver) InstallWithDependencies(packageName string, opts InstallOptions) error {
	// Check if package is already installed
	installed, err := dr.installer.ListInstalled()
	if err != nil {
		return fmt.Errorf("failed to list installed packages: %w", err)
	}

	if dr.isPackageInstalled(packageName, installed) && !opts.Force {
		fmt.Printf("Package %s is already installed (use --force to reinstall)\n", packageName)
		return nil
	}

	// Resolve dependencies
	plan, err := dr.ResolveDependencies(packageName)
	if err != nil {
		return err
	}

	// Show installation plan
	if !opts.DryRun {
		dr.printInstallationPlan(plan)
	}

	// Install packages in dependency order
	for _, pkgName := range plan.InstallOrder {
		// Skip if already installed (unless force)
		if dr.isPackageInstalled(pkgName, installed) && !opts.Force {
			fmt.Printf("Skipping %s (already installed)\n", pkgName)
			continue
		}

		fmt.Printf("Installing %s...\n", pkgName)

		// Find package in plan
		var targetPkg *PackageWithRepo
		for _, pkg := range plan.Packages {
			if pkg.Package.Name == pkgName {
				targetPkg = pkg
				break
			}
		}

		if targetPkg == nil {
			return fmt.Errorf("package %s not found in installation plan", pkgName)
		}

		// Install the package
		if err := dr.installer.Install(pkgName, opts); err != nil {
			return fmt.Errorf("failed to install %s: %w", pkgName, err)
		}
	}

	fmt.Printf("\n✅ Successfully installed %s and %d dependencies\n", packageName, len(plan.InstallOrder)-1)
	return nil
}

// buildDependencyGraph builds the complete dependency graph for a package
func (dr *DependencyResolver) buildDependencyGraph(packageName string) (*DependencyGraph, error) {
	graph := &DependencyGraph{
		Nodes: make(map[string]*DependencyNode),
		Root:  packageName,
	}

	visited := make(map[string]bool)

	if err := dr.buildNodeRecursive(packageName, graph, visited, 0); err != nil {
		return nil, err
	}

	return graph, nil
}

// buildNodeRecursive recursively builds dependency nodes
func (dr *DependencyResolver) buildNodeRecursive(packageName string, graph *DependencyGraph, visited map[string]bool, depth int) error {
	// Prevent infinite loops
	if visited[packageName] {
		return nil
	}
	visited[packageName] = true

	// Find package
	packageWithRepo, err := dr.registryClient.FindPackage(packageName)
	if err != nil {
		return fmt.Errorf("failed to find package %s: %w", packageName, err)
	}

	// Create node
	node := &DependencyNode{
		Package:      packageWithRepo,
		Dependencies: []*DependencyNode{},
		Dependents:   []*DependencyNode{},
		Status:       StatusPending,
		Depth:        depth,
	}

	graph.Nodes[packageName] = node

	// Process vpkg dependencies
	for _, depName := range packageWithRepo.Package.VpkgDependencies {
		// Recursively build dependency
		if err := dr.buildNodeRecursive(depName, graph, visited, depth+1); err != nil {
			return err
		}

		// Link dependencies
		depNode := graph.Nodes[depName]
		node.Dependencies = append(node.Dependencies, depNode)
		depNode.Dependents = append(depNode.Dependents, node)
	}

	return nil
}

// detectConflicts detects version conflicts in the dependency graph
func (dr *DependencyResolver) detectConflicts(graph *DependencyGraph) []DependencyConflict {
	var conflicts []DependencyConflict
	packageVersions := make(map[string]map[string][]string) // package -> version -> requestors

	// Collect all package versions and their requestors
	for nodeName, node := range graph.Nodes {
		pkg := node.Package.Package
		if packageVersions[pkg.Name] == nil {
			packageVersions[pkg.Name] = make(map[string][]string)
		}
		if packageVersions[pkg.Name][pkg.Version] == nil {
			packageVersions[pkg.Name][pkg.Version] = []string{}
		}
		packageVersions[pkg.Name][pkg.Version] = append(packageVersions[pkg.Name][pkg.Version], nodeName)
	}

	// Check for conflicts
	for pkgName, versions := range packageVersions {
		if len(versions) > 1 {
			var versionList []string
			var requestors []string

			for version, reqs := range versions {
				versionList = append(versionList, version)
				requestors = append(requestors, reqs...)
			}

			conflicts = append(conflicts, DependencyConflict{
				Package:    pkgName,
				Versions:   versionList,
				Requestors: requestors,
			})
		}
	}

	return conflicts
}

// createInstallationPlan creates an ordered installation plan
func (dr *DependencyResolver) createInstallationPlan(graph *DependencyGraph) *InstallPlan {
	var packages []*PackageWithRepo
	var installOrder []string

	// Collect all packages
	for _, node := range graph.Nodes {
		packages = append(packages, node.Package)
	}

	// Topological sort for installation order
	installOrder = dr.topologicalSort(graph)

	return &InstallPlan{
		Packages:     packages,
		InstallOrder: installOrder,
		TotalCount:   len(packages),
	}
}

// topologicalSort performs topological sort to determine installation order
func (dr *DependencyResolver) topologicalSort(graph *DependencyGraph) []string {
	var result []string
	visited := make(map[string]bool)
	tempVisited := make(map[string]bool)

	var visit func(string) error
	visit = func(nodeName string) error {
		if tempVisited[nodeName] {
			return fmt.Errorf("circular dependency detected involving %s", nodeName)
		}
		if visited[nodeName] {
			return nil
		}

		tempVisited[nodeName] = true
		node := graph.Nodes[nodeName]

		// Visit all dependencies first
		for _, dep := range node.Dependencies {
			if err := visit(dep.Package.Package.Name); err != nil {
				return err
			}
		}

		tempVisited[nodeName] = false
		visited[nodeName] = true
		result = append(result, nodeName)
		return nil
	}

	// Start with root node
	if err := visit(graph.Root); err != nil {
		// If there's a circular dependency, fall back to depth-based sorting
		return dr.depthBasedSort(graph)
	}

	return result
}

// depthBasedSort fallback sorting by dependency depth
func (dr *DependencyResolver) depthBasedSort(graph *DependencyGraph) []string {
	type nodeDepth struct {
		name  string
		depth int
	}

	var nodes []nodeDepth
	for name, node := range graph.Nodes {
		nodes = append(nodes, nodeDepth{name: name, depth: node.Depth})
	}

	// Sort by depth (deepest dependencies first)
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].depth > nodes[j].depth
	})

	var result []string
	for _, node := range nodes {
		result = append(result, node.name)
	}

	return result
}

// isPackageInstalled checks if a package is already installed
func (dr *DependencyResolver) isPackageInstalled(packageName string, installed []InstalledPackage) bool {
	for _, pkg := range installed {
		if pkg.Name == packageName {
			return true
		}
	}
	return false
}

// printInstallationPlan prints the installation plan to the user
func (dr *DependencyResolver) printInstallationPlan(plan *InstallPlan) {
	fmt.Printf("\n📦 Installation Plan (%d packages):\n\n", plan.TotalCount)

	for i, pkgName := range plan.InstallOrder {
		// Find package details
		var pkg *PackageWithRepo
		for _, p := range plan.Packages {
			if p.Package.Name == pkgName {
				pkg = p
				break
			}
		}

		if pkg != nil {
			prefix := "├─"
			if i == len(plan.InstallOrder)-1 {
				prefix = "└─"
			}

			fmt.Printf("  %s %s (%s) - %s\n", prefix, pkg.Package.Name, pkg.Package.Version, pkg.Package.Title)
		}
	}

	fmt.Printf("\nDependencies will be installed in the order shown above.\n")
}

// RemoveWithDependents removes a package and optionally its dependents
func (dr *DependencyResolver) RemoveWithDependents(packageName string, removeDependents bool, backup bool) error {
	installed, err := dr.installer.ListInstalled()
	if err != nil {
		return fmt.Errorf("failed to list installed packages: %w", err)
	}

	if !dr.isPackageInstalled(packageName, installed) {
		return fmt.Errorf("package %s is not installed", packageName)
	}

	// Find dependents
	dependents, err := dr.findDependents(packageName, installed)
	if err != nil {
		return fmt.Errorf("failed to find dependents: %w", err)
	}

	if len(dependents) > 0 && !removeDependents {
		fmt.Printf("Cannot remove %s because it has dependents:\n", packageName)
		for _, dep := range dependents {
			fmt.Printf("  - %s\n", dep)
		}
		fmt.Printf("\nUse --with-dependents to remove all packages that depend on this one.\n")
		return fmt.Errorf("package has dependents")
	}

	// Remove dependents first (reverse topological order)
	if removeDependents {
		for i := len(dependents) - 1; i >= 0; i-- {
			fmt.Printf("Removing dependent: %s\n", dependents[i])
			if err := dr.installer.Remove(dependents[i], backup); err != nil {
				return fmt.Errorf("failed to remove dependent %s: %w", dependents[i], err)
			}
		}
	}

	// Remove the main package
	fmt.Printf("Removing: %s\n", packageName)
	return dr.installer.Remove(packageName, backup)
}

// findDependents finds all packages that depend on the given package
func (dr *DependencyResolver) findDependents(packageName string, installed []InstalledPackage) ([]string, error) {
	var dependents []string

	for _, pkg := range installed {
		for _, dep := range pkg.Meta.VpkgDependencies {
			if dep == packageName {
				dependents = append(dependents, pkg.Name)
				break
			}
		}
	}

	return dependents, nil
}

// ShowDependencyTree shows the dependency tree for a package
func (dr *DependencyResolver) ShowDependencyTree(packageName string) error {
	graph, err := dr.buildDependencyGraph(packageName)
	if err != nil {
		return fmt.Errorf("failed to build dependency graph: %w", err)
	}

	fmt.Printf("Dependency tree for %s:\n\n", packageName)
	dr.printDependencyTree(graph.Nodes[packageName], "", true, make(map[string]bool))
	return nil
}

// printDependencyTree recursively prints the dependency tree
func (dr *DependencyResolver) printDependencyTree(node *DependencyNode, prefix string, isLast bool, visited map[string]bool) {
	if visited[node.Package.Package.Name] {
		fmt.Printf("%s%s %s (%s) [already shown]\n",
			prefix, dr.getTreePrefix(isLast),
			node.Package.Package.Name, node.Package.Package.Version)
		return
	}

	visited[node.Package.Package.Name] = true

	fmt.Printf("%s%s %s (%s) - %s\n",
		prefix, dr.getTreePrefix(isLast),
		node.Package.Package.Name, node.Package.Package.Version,
		node.Package.Package.Title)

	newPrefix := prefix + dr.getTreeIndent(isLast)
	for i, dep := range node.Dependencies {
		isLastDep := i == len(node.Dependencies)-1
		dr.printDependencyTree(dep, newPrefix, isLastDep, visited)
	}
}

// getTreePrefix returns the appropriate tree prefix
func (dr *DependencyResolver) getTreePrefix(isLast bool) string {
	if isLast {
		return "└── "
	}
	return "├── "
}

// getTreeIndent returns the appropriate tree indentation
func (dr *DependencyResolver) getTreeIndent(isLast bool) string {
	if isLast {
		return "    "
	}
	return "│   "
}
