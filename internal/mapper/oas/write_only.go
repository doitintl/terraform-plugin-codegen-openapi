// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"fmt"
	"reflect"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/util"
	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

// RequestProperties tracks the first request attribute at each OpenAPI path.
// Create owns a shared attribute even when only PATCH marks it write-only.
// Keep the original mode because mapping a default can demote a required field.
type RequestProperties struct {
	children         map[string]*RequestProperties
	owner            attrmapper.ResourceAttribute
	mode             schema.ComputedOptionalRequired
	writeOnly        bool
	elementWriteOnly bool
	incompatible     bool
}

func (p *RequestProperties) property(name string) *RequestProperties {
	if p.children == nil {
		p.children = make(map[string]*RequestProperties)
	}
	if p.children[name] == nil {
		p.children[name] = &RequestProperties{}
	}
	return p.children[name]
}

func (p *RequestProperties) observe(s *base.Schema) {
	if s != nil && s.WriteOnly != nil && *s.WriteOnly {
		p.writeOnly = true
	}
}

func (p *RequestProperties) record(a attrmapper.ResourceAttribute, mode schema.ComputedOptionalRequired) {
	if p.owner == nil {
		p.owner, p.mode = a, mode
		return
	}

	if reflect.TypeOf(p.owner) != reflect.TypeOf(a) {
		p.incompatible = true
		return
	}
	switch first := p.owner.(type) {
	case *attrmapper.ResourceListAttribute:
		if other, ok := a.(*attrmapper.ResourceListAttribute); ok {
			p.incompatible = !first.ElementType.Equal(other.ElementType)
		}
	case *attrmapper.ResourceMapAttribute:
		if other, ok := a.(*attrmapper.ResourceMapAttribute); ok {
			p.incompatible = !first.ElementType.Equal(other.ElementType)
		}
	}
}

// HasWriteOnly detects a partially mapped request that cannot safely be skipped.
func (p *RequestProperties) HasWriteOnly() bool {
	if p.writeOnly || p.elementWriteOnly {
		return true
	}
	for _, child := range p.children {
		if child.HasWriteOnly() {
			return true
		}
	}
	return false
}

// ApplyWriteOnly combines annotations before merging the request and response attributes.
// It reports whether the resource needs the write-only IR extension.
func (p *RequestProperties) ApplyWriteOnly() (bool, error) {
	if !p.HasWriteOnly() {
		return false, nil
	}
	return p.apply("")
}

func (p *RequestProperties) apply(path string) (bool, error) {
	if p.elementWriteOnly && !p.writeOnly {
		return false, fmt.Errorf("%s: write-only elements require writeOnly on the collection", path)
	}
	found := p.writeOnly
	for _, name := range util.SortedKeys(p.children) {
		childPath := util.TerraformIdentifier(name)
		if path != "" {
			childPath = path + "." + childPath
		}
		hasSecret, err := p.children[name].apply(childPath)
		if err != nil {
			return false, err
		}
		found = found || hasSecret
	}
	if found && p.incompatible {
		return false, fmt.Errorf("%s: incompatible create and update types for write-only input", path)
	}
	if p.writeOnly {
		if err := p.markWriteOnly(); err != nil {
			return false, fmt.Errorf("%s: %w", path, err)
		}
	}
	return found, nil
}

func (p *RequestProperties) markWriteOnly() error {
	mode := schema.Optional
	if p.mode == schema.Required {
		mode = schema.Required
	}

	switch a := p.owner.(type) {
	case *attrmapper.ResourceBoolAttribute:
		a.WriteOnly, a.ComputedOptionalRequired, a.Default = new(true), mode, nil
	case *attrmapper.ResourceFloat64Attribute:
		a.WriteOnly, a.ComputedOptionalRequired, a.Default = new(true), mode, nil
	case *attrmapper.ResourceInt64Attribute:
		a.WriteOnly, a.ComputedOptionalRequired, a.Default = new(true), mode, nil
	case *attrmapper.ResourceNumberAttribute:
		a.WriteOnly, a.ComputedOptionalRequired, a.Default = new(true), mode, nil
	case *attrmapper.ResourceStringAttribute:
		a.WriteOnly, a.ComputedOptionalRequired, a.Default = new(true), mode, nil
	case *attrmapper.ResourceListAttribute:
		a.WriteOnly, a.ComputedOptionalRequired = new(true), mode
	case *attrmapper.ResourceMapAttribute:
		a.WriteOnly, a.ComputedOptionalRequired = new(true), mode
	case *attrmapper.ResourceListNestedAttribute:
		a.WriteOnly, a.ComputedOptionalRequired = new(true), mode
	case *attrmapper.ResourceMapNestedAttribute:
		a.WriteOnly, a.ComputedOptionalRequired = new(true), mode
	case *attrmapper.ResourceSingleNestedAttribute:
		a.WriteOnly, a.ComputedOptionalRequired = new(true), mode
	case *attrmapper.ResourceSetAttribute, *attrmapper.ResourceSetNestedAttribute:
		return fmt.Errorf("sets cannot be write-only")
	default:
		return fmt.Errorf("cannot map write-only attribute")
	}
	return nil
}

// Element types have no independent Terraform attribute on which to set WriteOnly.
func (s *OASSchema) checkWriteOnlyElement() {
	if p := s.GlobalSchemaOpts.RequestProperties; p != nil && s.Schema.WriteOnly != nil && *s.Schema.WriteOnly {
		p.elementWriteOnly = true
	}
}
