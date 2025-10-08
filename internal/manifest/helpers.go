package manifest

import "fmt"

// UpdateWithVPKGInstall updates the manifest when a VPKG package is installed
func UpdateWithVPKGInstall(packageName, version, pkgType string, tags []string) error {
	if !ExistsInCwd() {
		// No manifest, skip update
		return nil
	}

	return UpdateInCwd(func(m *Manifest) error {
		// Check if package already exists
		if m.HasVPKGPackage(packageName) {
			// Update version if different
			pkg := m.GetVPKGPackage(packageName)
			if pkg != nil && pkg.Version != version {
				m.RemoveVPKGPackage(packageName)
				m.AddVPKGPackage(packageName, version, pkgType, tags)
			}
			return nil
		}

		// Add new package
		m.AddVPKGPackage(packageName, version, pkgType, tags)
		return nil
	})
}

// UpdateWithVPKGRemove updates the manifest when a VPKG package is removed
func UpdateWithVPKGRemove(packageName string) error {
	if !ExistsInCwd() {
		// No manifest, skip update
		return nil
	}

	return UpdateInCwd(func(m *Manifest) error {
		m.RemoveVPKGPackage(packageName)
		return nil
	})
}

// UpdateWithComponent updates the manifest when a component is created
func UpdateWithComponent(domainName, componentType, componentName, path string) error {
	if !ExistsInCwd() {
		// No manifest, skip update
		return nil
	}

	return UpdateInCwd(func(m *Manifest) error {
		// Ensure domain exists
		if !m.HasDomain(domainName) {
			return fmt.Errorf("domain '%s' not found in manifest", domainName)
		}

		// Add component
		if !m.AddComponent(domainName, componentType, componentName, path) {
			return fmt.Errorf("failed to add component to domain '%s'", domainName)
		}

		return nil
	})
}

// UpdateWithDomain updates the manifest when a domain is created
func UpdateWithDomain(domainName, description string) error {
	if !ExistsInCwd() {
		// No manifest, skip update
		return nil
	}

	return UpdateInCwd(func(m *Manifest) error {
		// Check if domain already exists
		if m.HasDomain(domainName) {
			return nil // Already exists, skip
		}

		// Add domain
		m.AddDomain(domainName, description)
		return nil
	})
}
