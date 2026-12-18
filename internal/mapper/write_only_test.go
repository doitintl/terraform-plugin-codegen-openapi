// SPDX-License-Identifier: MPL-2.0

package mapper_test

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/config"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/explorer"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper"
	"github.com/doitintl/terraform-plugin-codegen-spec/resource"
	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

func requestObject(props map[string]*base.SchemaProxy, required ...string) *base.SchemaProxy {
	return base.CreateSchemaProxy(&base.Schema{
		Type: []string{"object"}, Properties: orderedmap.ToOrderedMap(props), Required: required,
	})
}

func writeOnlyResource(create, update, response *base.SchemaProxy, opts explorer.SchemaOptions) (resource.Attributes, error) {
	m := mapper.NewResourceMapper(map[string]explorer.Resource{
		"connection": {
			CreateOp:      createTestCreateOp(create, response, nil),
			UpdateOp:      createTestUpdateOp(update),
			ReadOp:        createTestReadOp(response, nil),
			SchemaOptions: opts,
		},
	}, config.Config{})
	result, err := m.MapToIR(slog.Default())
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil
	}
	return result[0].Schema.Attributes, nil
}

func TestWriteOnlyRequestMerge(t *testing.T) {
	t.Parallel()
	secret := base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}, WriteOnly: new(true)})
	ordinary := base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}, WriteOnly: new(false)})
	password := base.CreateSchemaProxy(&base.Schema{
		Type: []string{"string"}, Format: "password",
		Default: &yaml.Node{Kind: yaml.ScalarNode, Value: "discard"},
	})
	create := requestObject(map[string]*base.SchemaProxy{
		"apiKey": password, "token": secret, "ignored": secret, "ordinary": ordinary,
	}, "apiKey")
	update := requestObject(map[string]*base.SchemaProxy{
		"apiKey": secret, "token": ordinary, "patchOnly": secret,
	}, "patchOnly")
	response := requestObject(map[string]*base.SchemaProxy{
		"apiKey": ordinary, "token": ordinary, "output": secret,
	})
	opts := explorer.SchemaOptions{Ignores: []string{"ignored"}, AttributeOptions: explorer.AttributeOptions{
		Overrides: map[string]explorer.Override{"apiKey": {Description: "custom description"}},
	}}
	attrs, err := writeOnlyResource(create, update, response, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(attrs) != 8 {
		t.Fatalf("unexpected attributes: %+v", attrs)
	}
	for i, want := range []string{"api_key", "api_key_version", "ordinary", "token", "token_version", "patch_only", "patch_only_version", "output"} {
		if attrs[i].Name != want {
			t.Errorf("got %q at %d, want %q", attrs[i].Name, i, want)
		}
	}
	for _, i := range []int{0, 3, 5} {
		a, v := attrs[i], attrs[i+1]
		want := schema.Optional
		if i == 0 {
			want = schema.Required
		}
		if !a.IsWriteOnly() || a.Computability() != want || a.String.Default != nil {
			t.Errorf("incorrect write-only attribute: %+v", a.String)
		}
		if v.Int64 == nil || v.IsWriteOnly() || v.Computability() != want || v.Int64.Default != nil || v.Int64.Sensitive != nil ||
			len(v.Int64.Validators) != 1 || v.Int64.Validators[0].Custom.SchemaDefinition != "int64validator.AtLeast(1)" {
			t.Errorf("incorrect companion: %+v", v.Int64)
		}
	}
	if a := attrs[0].String; a.Sensitive == nil || !*a.Sensitive || a.Description == nil || *a.Description != "custom description" {
		t.Errorf("lost create sensitivity or override: %+v", a)
	}
	if attrs[3].String.Sensitive != nil || attrs[2].String.WriteOnly != nil || attrs[2].Computability() != schema.ComputedOptional ||
		attrs[7].String.WriteOnly != nil || attrs[7].Computability() != schema.Computed {
		t.Fatal("write-only status leaked to sensitivity, an ordinary field or a response")
	}
}

func TestWriteOnlyNestedCompanion(t *testing.T) {
	t.Parallel()
	child := requestObject(map[string]*base.SchemaProxy{
		"apiKey": base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}, WriteOnly: new(true)}),
	})
	attrs, err := writeOnlyResource(requestObject(map[string]*base.SchemaProxy{"config": child}, "config"), nil, nil, explorer.SchemaOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(attrs) != 1 || attrs[0].SingleNested == nil {
		t.Fatalf("unexpected root: %+v", attrs)
	}
	nested := attrs[0].SingleNested.Attributes
	if len(nested) != 2 || !nested[0].IsWriteOnly() || nested[1].Name != "api_key_version" || nested[1].Computability() != schema.Optional {
		t.Fatalf("unexpected nested attributes: %+v", nested)
	}
}

func TestWriteOnlyInvalidMappings(t *testing.T) {
	t.Parallel()
	secret := base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}, WriteOnly: new(true)})
	container := requestObject(map[string]*base.SchemaProxy{"key": secret})
	integer := base.CreateSchemaProxy(&base.Schema{Type: []string{"integer"}})
	set := base.CreateSchemaProxy(&base.Schema{
		Type: []string{"array"}, Format: "set", Items: &base.DynamicValue[*base.SchemaProxy, bool]{A: container},
	})
	itemsOnly := base.CreateSchemaProxy(&base.Schema{
		Type: []string{"array"}, Items: &base.DynamicValue[*base.SchemaProxy, bool]{A: secret},
	})
	for name, tc := range map[string]struct {
		create, update *base.SchemaProxy
		reason         string
	}{
		"items only":          {itemsOnly, nil, "write-only elements"},
		"computed ancestor":   {container, nil, "inside a computed attribute"},
		"nested set":          {set, nil, "inside a set"},
		"incompatible parent": {integer, container, "incompatible"},
		"incompatible secret": {secret, integer, "incompatible"},
		"incompatible child":  {requestObject(map[string]*base.SchemaProxy{"key": integer}), container, "credentials.key"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var update *base.SchemaProxy
			if tc.update != nil {
				update = requestObject(map[string]*base.SchemaProxy{"credentials": tc.update})
			}
			create := requestObject(map[string]*base.SchemaProxy{"credentials": tc.create})
			_, err := writeOnlyResource(create, update, nil, explorer.SchemaOptions{})
			if err == nil || !strings.Contains(err.Error(), "connection") || !strings.Contains(err.Error(), "credentials") || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("expected path and %q, got %v", tc.reason, err)
			}
		})
	}
}

func TestWriteOnlyComposition(t *testing.T) {
	t.Parallel()
	shared := base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}})
	null := base.CreateSchemaProxy(&base.Schema{Type: []string{"null"}})
	secret := base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}, WriteOnly: new(true)})
	secretInt := base.CreateSchemaProxy(&base.Schema{Type: []string{"integer"}, WriteOnly: new(true)})
	create := requestObject(map[string]*base.SchemaProxy{
		"a": base.CreateSchemaProxy(&base.Schema{AllOf: []*base.SchemaProxy{shared}, WriteOnly: new(true)}),
		"b": base.CreateSchemaProxy(&base.Schema{AnyOf: []*base.SchemaProxy{null, shared}, WriteOnly: new(true)}),
		"c": base.CreateSchemaProxy(&base.Schema{OneOf: []*base.SchemaProxy{secret, null}, WriteOnly: new(false)}),
		"d": base.CreateSchemaProxy(&base.Schema{OneOf: []*base.SchemaProxy{secretInt, shared}}),
		"e": shared,
	})
	attrs, err := writeOnlyResource(create, nil, nil, explorer.SchemaOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(attrs) != 9 || attrs[8].IsWriteOnly() || shared.Schema().WriteOnly != nil {
		t.Fatalf("unexpected composition: %+v", attrs)
	}
	for _, i := range []int{0, 2, 4, 6} {
		if !attrs[i].IsWriteOnly() || attrs[i+1].Name != attrs[i].Name+"_version" {
			t.Errorf("missing annotation for %s", attrs[i].Name)
		}
	}
}

func TestWriteOnlyResourceKinds(t *testing.T) {
	t.Parallel()
	value := base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}})
	nested := requestObject(map[string]*base.SchemaProxy{
		"key": base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}, WriteOnly: new(true)}),
	})
	for name, field := range map[string]*base.Schema{
		"bool":        {Type: []string{"boolean"}},
		"int64":       {Type: []string{"integer"}},
		"number":      {Type: []string{"number"}},
		"float64":     {Type: []string{"number"}, Format: "double"},
		"freeform":    {Type: []string{"object"}},
		"list":        {Type: []string{"array"}, Items: &base.DynamicValue[*base.SchemaProxy, bool]{A: value}},
		"map":         {Type: []string{"object"}, AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{A: value}},
		"list nested": {Type: []string{"array"}, Items: &base.DynamicValue[*base.SchemaProxy, bool]{A: nested}},
		"map nested":  {Type: []string{"object"}, AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{A: nested}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			field.WriteOnly = new(true)
			create := requestObject(map[string]*base.SchemaProxy{"secret": base.CreateSchemaProxy(field)})
			attrs, err := writeOnlyResource(create, nil, nil, explorer.SchemaOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if len(attrs) != 2 || !attrs[0].IsWriteOnly() || attrs[0].Computability() != schema.Optional ||
				attrs[1].Name != "secret_version" || attrs[1].IsWriteOnly() {
				t.Fatalf("unexpected attributes: %+v", attrs)
			}
			if children := attrs[0].NestedAttributes(); children != nil && (len(*children) != 1 || !(*children)[0].IsWriteOnly()) {
				t.Errorf("unexpected children: %+v", *children)
			}
		})
	}
}

func TestWriteOnlyReferenceSiblings(t *testing.T) {
	t.Parallel()
	doc, err := libopenapi.NewDocument([]byte(`
openapi: 3.1.0
info: {title: Test, version: "1"}
paths: {}
components:
  schemas:
    Identifier: {type: string}
    Request:
      type: object
      properties:
        first: {$ref: "#/components/schemas/Identifier", writeOnly: true}
        second: {$ref: "#/components/schemas/Identifier"}
`))
	if err != nil {
		t.Fatal(err)
	}
	model, err := doc.BuildV3Model()
	if err != nil {
		t.Fatal(err)
	}
	create, ok := model.Model.Components.Schemas.Get("Request")
	if !ok {
		t.Fatal("missing request schema")
	}
	attrs, err := writeOnlyResource(create, nil, nil, explorer.SchemaOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(attrs) != 3 || !attrs[0].IsWriteOnly() || attrs[1].Name != "first_version" || attrs[2].IsWriteOnly() {
		t.Fatalf("expected only the annotated reference to be write-only: %+v", attrs)
	}
}

func TestWriteOnlyPartialUpdateFailure(t *testing.T) {
	t.Parallel()
	create := requestObject(map[string]*base.SchemaProxy{
		"token": base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
	})
	update := requestObject(map[string]*base.SchemaProxy{
		"bad":   base.CreateSchemaProxy(&base.Schema{}),
		"token": base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}, WriteOnly: new(true)}),
	})
	if _, err := writeOnlyResource(create, update, nil, explorer.SchemaOptions{}); err == nil || !strings.Contains(err.Error(), "bad") || !strings.Contains(err.Error(), "connection") {
		t.Fatalf("skipping PATCH would expose token in state, got %v", err)
	}
}
