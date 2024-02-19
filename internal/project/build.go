package project

type BuildGenerator struct {
	GeneratorType string
}

type BuildParams struct {
}

// Build the project with the parameters
func (p *Project) Build(params *BuildParams) error {
	return nil
}
