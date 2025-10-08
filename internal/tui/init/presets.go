package init

// GetPresets returns the list of available presets for v0.1
func GetPresets() []Preset {
	return []Preset{
		{
			Name:          "web-api",
			DisplayName:   "Web API",
			Description:   "REST API with business logic and database",
			Architecture:  "hexagonal",
			Components:    []string{"transport/http", "storage/postgres", "migration/atlas"},
			ExampleDomain: "user",
		},
		{
			Name:          "microservice",
			DisplayName:   "Microservice",
			Description:   "Full-stack microservice with multiple adapters",
			Architecture:  "hexagonal",
			Components:    []string{"transport/http", "transport/grpc", "storage/postgres", "cache/redis", "messaging/kafka"},
			ExampleDomain: "order",
		},
		{
			Name:          "minimal",
			DisplayName:   "Minimal",
			Description:   "Empty domain/adapter structure (add components via vpkg)",
			Architecture:  "hexagonal",
			Components:    []string{},
			ExampleDomain: "",
		},
	}
}

// GetPresetByName returns a preset by its name
func GetPresetByName(name string) *Preset {
	for _, p := range GetPresets() {
		if p.Name == name {
			return &p
		}
	}
	return nil
}

// GetDefaultPreset returns the default preset (Web API)
func GetDefaultPreset() *Preset {
	preset := GetPresetByName("web-api")
	return preset
}
