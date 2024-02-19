package project

import (
	"davidallendj/clide/internal/path"
	"davidallendj/clide/resource"
	"fmt"
)

type ResourceType int

const (
	ResourceType_HeaderFile ResourceType = iota
	ResourceType_SourceFile ResourceType = iota
)

type NewResourceParams struct {
	Name   string /* required arg */
	Type   ResourceType
	Kwargs map[string]any
}

// factory method for creating new resources (projects, headers, sources, assets)
func (p *Project) NewResource(params *NewResourceParams) error {
	// check if path is valid
	isValidPath := path.IsValid(p.Path)
	if !isValidPath {
		return fmt.Errorf("invalid path")
	}

	// make sure that the repo has been initialized first
	switch params.Type {
	case ResourceType_HeaderFile:
		resource.NewHeaderFile(params.Name, p.Path, params.Kwargs)
	case ResourceType_SourceFile:
		resource.NewSourceFile(params.Name, p.Path, params.Kwargs)
	}
	return nil
}
