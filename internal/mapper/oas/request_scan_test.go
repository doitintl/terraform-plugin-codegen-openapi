// SPDX-License-Identifier: MPL-2.0

package oas_test

import (
	"testing"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/oas"
	"github.com/pb33f/libopenapi"
)

func TestRequestWriteOnlyPath(t *testing.T) {
	t.Parallel()
	// The first branch is cyclic. The other two reuse the same secret under
	// different ignore paths, once through items and once through map values.
	doc, err := libopenapi.NewDocument([]byte(`
openapi: 3.1.0
info: {title: Test, version: "1"}
paths:
  /connections:
    patch:
      requestBody:
        content:
          application/json:
            schema:
              allOf:
                - {$ref: "#/components/schemas/Recursive"}
                - type: object
                  properties:
                    first: {type: array, items: {$ref: "#/components/schemas/Credentials"}}
                    second: {type: object, additionalProperties: {$ref: "#/components/schemas/Credentials"}}
          application/xml:
            schema: {type: string, writeOnly: true}
      responses:
        "200": {description: Updated}
components:
  schemas:
    Recursive:
      type: object
      properties:
        next: {$ref: "#/components/schemas/Recursive"}
    Credentials:
      type: object
      properties:
        token: {anyOf: [{type: string, writeOnly: true}, {type: "null"}]}
`))
	if err != nil {
		t.Fatal(err)
	}
	model, err := doc.BuildV3Model()
	if model == nil {
		t.Fatal(err)
	}
	path, ok := model.Model.Paths.PathItems.Get("/connections")
	if !ok {
		t.Fatal("missing path")
	}
	for _, tc := range []struct {
		ignores []string
		want    string
	}{
		{nil, "first.token"},
		{[]string{"first.token"}, "second.token"},
		{[]string{"first", "second.token"}, ""},
		{[]string{"first.token", "second.token"}, ""},
	} {
		if got := oas.RequestWriteOnlyPath(path.Patch, tc.ignores); got != tc.want {
			t.Errorf("ignoring %v: got %q, want %q", tc.ignores, got, tc.want)
		}
	}
}
