// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"weak"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/util"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

var ErrMultiTypeSchema = errors.New("unsupported multi-type, attribute cannot be created")
var ErrSchemaNotFound = errors.New("no compatible schema found")

// BuildSchemaFromRequest will extract and build the schema from the request body of an operation
//   - Media type will default to "application/json", then continue to the next available media type with a schema
func BuildSchemaFromRequest(op *high.Operation, schemaOpts SchemaOpts, globalOpts GlobalSchemaOpts) (*OASSchema, error) {
	return getSchemaFromMediaType(requestContent(op), schemaOpts, globalOpts)
}

func requestContent(op *high.Operation) *orderedmap.Map[string, *high.MediaType] {
	if op == nil || op.RequestBody == nil {
		return nil
	}
	return op.RequestBody.Content
}

// BuildSchemaFromCreateResponse will extract and build the schema from the response body of a create operation
//   - Response code 201 will be prioritized, then falls back to the order of BuildSchemaFromResponse (200, then the next available 2xx code)
//   - A 200 declared next to a 201 describes an exception to creating the resource, such as a dry-run preview or
//     an idempotent replay, so it must not supply the resource's schema. If the 201 response has no usable schema,
//     ErrSchemaNotFound is returned rather than falling back to the 200 response.
//   - Media type will default to "application/json", then continue to the next available media type with a schema
func BuildSchemaFromCreateResponse(op *high.Operation, schemaOpts SchemaOpts, globalOpts GlobalSchemaOpts) (*OASSchema, error) {
	if op != nil && op.Responses != nil && op.Responses.Codes != nil {
		createdResponse, ok := op.Responses.Codes.Get(util.OAS_response_code_created)
		if ok {
			return getSchemaFromMediaType(createdResponse.Content, schemaOpts, globalOpts)
		}
	}

	return BuildSchemaFromResponse(op, schemaOpts, globalOpts)
}

// BuildSchemaFromResponse will extract and build the schema from the response body of an operation
//   - Response codes of 200 and then 201 will be prioritized, then will continue to the next available 2xx code
//   - Media type will default to "application/json", then continue to the next available media type with a schema
func BuildSchemaFromResponse(op *high.Operation, schemaOpts SchemaOpts, globalOpts GlobalSchemaOpts) (*OASSchema, error) {
	if op == nil || op.Responses == nil || op.Responses.Codes == nil || op.Responses.Codes.Len() == 0 {
		return nil, ErrSchemaNotFound
	}

	okResponse, ok := op.Responses.Codes.Get(util.OAS_response_code_ok)
	if ok {
		return getSchemaFromMediaType(okResponse.Content, schemaOpts, globalOpts)
	}

	createdResponse, ok := op.Responses.Codes.Get(util.OAS_response_code_created)
	if ok {
		return getSchemaFromMediaType(createdResponse.Content, schemaOpts, globalOpts)
	}

	sortedCodes := orderedmap.SortAlpha(op.Responses.Codes)
	for pair := range orderedmap.Iterate(context.TODO(), sortedCodes) {
		responseCode := pair.Value()
		statusCode, err := strconv.Atoi(pair.Key())
		if err != nil {
			continue
		}

		if statusCode >= 200 && statusCode <= 299 {
			return getSchemaFromMediaType(responseCode.Content, schemaOpts, globalOpts)
		}
	}

	return nil, ErrSchemaNotFound
}

func getSchemaFromMediaType(mediaTypes *orderedmap.Map[string, *high.MediaType], schemaOpts SchemaOpts, globalOpts GlobalSchemaOpts) (*OASSchema, error) {
	proxy := mediaSchema(mediaTypes)
	if proxy == nil {
		return nil, ErrSchemaNotFound
	}
	s, err := BuildSchema(proxy, schemaOpts, globalOpts)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Use the same media type for mapping and raw annotation discovery.
func mediaSchema(mediaTypes *orderedmap.Map[string, *high.MediaType]) *base.SchemaProxy {
	if mediaTypes == nil {
		return nil
	}
	if m, ok := mediaTypes.Get(util.OAS_mediatype_json); ok && m != nil && m.Schema != nil {
		return m.Schema
	}
	for _, m := range orderedmap.SortAlpha(mediaTypes).FromOldest() {
		if m != nil && m.Schema != nil {
			return m.Schema
		}
	}
	return nil
}

type exactBound struct {
	rat       *big.Rat // nil only when posInf or negInf is true
	posInf    bool
	negInf    bool
	floatVal  float64
	exclusive bool
	oas31     bool
}

type schemaMeta struct {
	isStringableMultiType bool
	lower                 *exactBound
	upper                 *exactBound
}

var schemaMetaStore sync.Map // map[weak.Pointer[base.Schema]]schemaMeta

func lookupSchemaMeta(s *base.Schema) schemaMeta {
	if s == nil {
		return schemaMeta{}
	}
	if v, ok := schemaMetaStore.Load(weak.Make(s)); ok {
		if meta, ok := v.(schemaMeta); ok {
			return meta
		}
	}
	return schemaMeta{}
}

func storeSchemaMeta(s *base.Schema, meta schemaMeta) {
	if s == nil || (!meta.isStringableMultiType && meta.lower == nil && meta.upper == nil) {
		return
	}
	key := weak.Make(s)
	_, loaded := schemaMetaStore.Swap(key, meta)
	if !loaded {
		runtime.AddCleanup(s, func(k weak.Pointer[base.Schema]) {
			schemaMetaStore.Delete(k)
		}, key)
	}
}

// BuildSchema will build a schema from a schema proxy. It can also handle nullable schemas/types,
// implemented with oneOf/anyOf OAS keywords or an array on the "type" property
func BuildSchema(proxy *base.SchemaProxy, schemaOpts SchemaOpts, globalOpts GlobalSchemaOpts) (*OASSchema, *SchemaError) {
	resp := OASSchema{}

	s, proxyStringable, err := buildSchemaProxy(proxy)
	if err != nil {
		return nil, err
	}

	resp.SchemaOpts = schemaOpts
	resp.GlobalSchemaOpts = globalOpts
	resp.Schema = s

	oasType, typeStringable, err := retrieveType(resp.Schema)
	if err != nil {
		return nil, err
	}

	meta := lookupSchemaMeta(s)
	resp.Type = oasType
	resp.Format = resp.Schema.Format
	resp.isStringableMultiType = proxyStringable || typeStringable || meta.isStringableMultiType
	resp.exactLower = meta.lower
	resp.exactUpper = meta.upper

	return &resp, nil
}

// buildSchemaProxy is a helper function that builds a schema proxy. If needed, it will recursively resolve a specific set of [schema composition] keywords:
//   - allOf: If len == 1, will resolve with that one item.
//   - anyOf: If len == 2, will resolve nullable or stringable types
//   - oneOf: If len == 2, will resolve nullable or stringable types
//
// # Any other combinations of allOf, anyOf, or oneOf will return a SchemaError
//
// [schema composition]: https://json-schema.org/understanding-json-schema/reference/combining
func buildSchemaProxy(proxy *base.SchemaProxy) (*base.Schema, bool, *SchemaError) {
	s, err := proxy.BuildSchema()
	if err != nil {
		return nil, false, SchemaErrorFromProxy(fmt.Errorf("failed to build schema proxy - %w", err), proxy)
	}

	// For an OpenAPI 3.1 $ref with siblings, BuildSchema returns only the
	// siblings. The semantic view puts the reference last in a synthetic allOf.
	// Resolve it before applying annotations from this particular use site.
	if proxy.IsTransformedRefWithSiblings() {
		semantic, err := proxy.BuildTransformedRefSemanticSchema(s)
		if err != nil {
			return nil, false, SchemaErrorFromProxy(err, proxy)
		}
		if semantic == nil || len(semantic.AllOf) == 0 {
			return nil, false, SchemaErrorFromProxy(errors.New("missing reference target"), proxy)
		}
		target, stringable, schemaErr := buildSchemaProxy(semantic.AllOf[len(semantic.AllOf)-1])
		if schemaErr != nil {
			return nil, false, schemaErr
		}
		siblings, siblingStringable, schemaErr := resolveComposition(s)
		if schemaErr != nil {
			return nil, false, schemaErr
		}
		merged, schemaErr := overlaySiblings(siblings, target, overlayTypeInfo)
		return merged, stringable || siblingStringable, schemaErr
	}

	return resolveComposition(s)
}

func resolveComposition(s *base.Schema) (*base.Schema, bool, *SchemaError) {
	// Picking just one of several compositions could discard a write-only branch.
	if (len(s.AllOf) > 0 && (len(s.AnyOf) > 0 || len(s.OneOf) > 0)) || (len(s.AnyOf) > 0 && len(s.OneOf) > 0) {
		return nil, false, SchemaErrorFromNode(errors.New("multiple composition keywords on the same schema are not supported"), s, None)
	}

	// If there are no schema composition keywords, return the schema
	if len(s.AllOf) == 0 && len(s.AnyOf) == 0 && len(s.OneOf) == 0 {
		return s, lookupSchemaMeta(s).isStringableMultiType, nil
	}

	if len(s.AnyOf) > 0 {
		if len(s.AnyOf) == 2 {
			schema, isStringable, err := getMultiTypeSchema(s, s.AnyOf[0], s.AnyOf[1])
			if err != nil {
				return nil, false, err
			}

			return schema, isStringable, nil
		}

		// Dynamic type currently not supported
		return nil, false, SchemaErrorFromNode(fmt.Errorf("found %d anyOf subschema(s), schema composition is currently not supported", len(s.AnyOf)), s, AnyOf)
	}

	if len(s.OneOf) > 0 {
		if len(s.OneOf) == 2 {
			schema, isStringable, err := getMultiTypeSchema(s, s.OneOf[0], s.OneOf[1])
			if err != nil {
				return nil, false, err
			}

			return schema, isStringable, nil
		}

		// Dynamic type currently not supported
		return nil, false, SchemaErrorFromNode(fmt.Errorf("found %d oneOf subschema(s), schema composition is currently not supported", len(s.OneOf)), s, OneOf)
	}

	// If there is just one allOf, we can use it as the schema, with any keywords
	// set alongside the allOf overlaid on top of it.
	if len(s.AllOf) == 1 {
		allOfSchema, isStringable, err := buildSchemaProxy(s.AllOf[0])
		if err != nil {
			return nil, false, err
		}

		overlaid, err := overlaySiblings(s, allOfSchema, overlayTypeInfo)
		return overlaid, isStringable, err
	}

	// Combining multiple allOf schemas and their properties is possible here, but currently not supported
	// See: https://github.com/doitintl/terraform-plugin-codegen-openapi/issues/56
	return nil, false, SchemaErrorFromNode(fmt.Errorf("found %d allOf subschema(s), schema composition is currently not supported", len(s.AllOf)), s, AllOf)
}

// getMultiTypeSchema will check the types of both schemas provided and will return the non-null schema, with any
// keywords set alongside the oneOf/anyOf on the composing schema overlaid on top of it. If a null schema type is not
// detected, an error will be returned as multi-types are not supported
func getMultiTypeSchema(composer *base.Schema, proxyOne *base.SchemaProxy, proxyTwo *base.SchemaProxy) (*base.Schema, bool, *SchemaError) {
	firstSchema, firstProxyStringable, err := buildSchemaProxy(proxyOne)
	if err != nil {
		return nil, false, err
	}

	secondSchema, secondProxyStringable, err := buildSchemaProxy(proxyTwo)
	if err != nil {
		return nil, false, err
	}

	firstType, firstTypeStringable, err := retrieveType(firstSchema)
	if err != nil {
		return nil, false, err
	}

	secondType, secondTypeStringable, err := retrieveType(secondSchema)
	if err != nil {
		return nil, false, err
	}

	// Check for null type, if found, return the other type while preserving any stringable union status
	// from the non-null branch (e.g. anyOf: [null, anyOf(string, integer)]).
	if firstType == util.OAS_type_null {
		overlaid, err := overlaySiblings(composer, secondSchema, dontOverlayTypeInfo)
		return overlaid, secondProxyStringable || secondTypeStringable, err
	} else if secondType == util.OAS_type_null {
		overlaid, err := overlaySiblings(composer, firstSchema, dontOverlayTypeInfo)
		return overlaid, firstProxyStringable || firstTypeStringable, err
	}

	// Check for string type, if the other type can be represented as a string, return the string type.
	// Strip string-branch-only validation keywords (enum, pattern, minLength, maxLength) because they
	// apply only to the string branch and would reject valid values from the numeric/boolean branch;
	// composing-schema siblings overlaid afterward still apply to the whole union.
	if firstType == util.OAS_type_string && isStringableType(secondType) {
		overlaid, err := overlaySiblings(composer, stringableUnion(firstSchema, secondSchema), dontOverlayTypeInfo)
		return overlaid, true, err
	} else if secondType == util.OAS_type_string && isStringableType(firstType) {
		overlaid, err := overlaySiblings(composer, stringableUnion(secondSchema, firstSchema), dontOverlayTypeInfo)
		return overlaid, true, err
	}

	return nil, false, SchemaErrorFromNode(fmt.Errorf("[%s %s] - %w", firstType, secondType, ErrMultiTypeSchema), firstSchema, Type)
}

// Either branch may supply a secret. Protect the entire Terraform value even
// when the annotation belongs to the branch converted to a string.
func stringableUnion(s, other *base.Schema) *base.Schema {
	stripped := *s
	if other.WriteOnly != nil && *other.WriteOnly {
		stripped.WriteOnly = other.WriteOnly
	}
	stripped.Enum = nil
	stripped.Pattern = ""
	stripped.MinLength = nil
	stripped.MaxLength = nil
	storeSchemaMeta(&stripped, lookupSchemaMeta(s))
	return &stripped
}

// Arguments for overlaySiblings' allowTypeInfo parameter.
const (
	// overlayTypeInfo carries `type` and `format` over from the composing schema. Correct for allOf, where the
	// composing schema and the subschema describe the same value.
	overlayTypeInfo = true

	// dontOverlayTypeInfo leaves the resolved subschema's `type` and `format` alone. Correct for oneOf/anyOf, where
	// the composing schema describes the union rather than the branch that was selected from it.
	dontOverlayTypeInfo = false
)

// overlaySiblings applies the keywords set alongside a schema composition keyword ("sibling keys") on the composing
// schema to the subschema that the composition resolved to.
//
// Only keywords this generator actually reads are carried over. Everything else -- nullable, readOnly, title,
// examples, extensions and so on -- is deliberately dropped, because carrying it would have no observable effect.
//
// Merge rules:
//   - description, deprecated, default, enum, pattern and length/size constraints: the composing schema wins
//     when it sets them.
//   - minimum, exclusiveMinimum, maximum, exclusiveMaximum: intersected across resolved and composing schemas.
//     In OpenAPI 3.0 boolean exclusiveMinimum/exclusiveMaximum belong only to the bound declared in the same
//     schema, whereas in OpenAPI 3.1 numeric exclusive bounds are independent endpoints; the stricter lower and
//     upper bounds win without leaking a schema's exclusive boolean onto the other schema's endpoint.
//   - required: unioned, never replaced. Replacing would discard the referenced schema's own required list and
//     silently demote real attributes from required to computed_optional.
//   - properties: merged into a fresh map, with the composing schema winning on key collisions.
//   - type: only fills a gap. `type` selects which attribute kind is generated, and because allOf is an
//     intersection a type declared on both sides has to agree -- so when they disagree the $ref target is the
//     authoritative one and overriding it would generate the wrong kind of attribute.
//   - properties, patternProperties, items, prefixItems and additionalProperties: composed/preserved cleanly
//     rather than dropped or replaced. Replacing properties/items/additionalProperties would discard the referenced
//     schema's nested constraints, and dropping patternProperties or prefixItems would break guards checking them.
//
// overlaySiblings never mutates either argument. libopenapi caches one *base.Schema per $ref target and hands the
// same pointer to every reference site, so writing through resolved would leak these keywords into unrelated
// attributes elsewhere in the document.
func overlaySiblings(composer *base.Schema, resolved *base.Schema, allowTypeInfo bool) (*base.Schema, *SchemaError) {
	if composer == nil || resolved == nil || composer == resolved {
		return resolved, nil
	}

	merged := *resolved

	// A false annotation must never negate protection on the referenced schema.
	if composer.WriteOnly != nil && *composer.WriteOnly {
		merged.WriteOnly = composer.WriteOnly
	}

	// Annotations.
	if composer.Description != "" {
		merged.Description = composer.Description
	}
	if composer.Deprecated != nil {
		merged.Deprecated = composer.Deprecated
	}
	if composer.Default != nil {
		merged.Default = composer.Default
	}

	// Type information.
	if allowTypeInfo {
		if len(merged.Type) == 0 && len(composer.Type) > 0 {
			merged.Type = composer.Type
		}
		if composer.Format != "" {
			merged.Format = composer.Format
		}
	}

	// Structure.
	if orderedmap.Len(composer.Properties) > 0 {
		mergedProperties, err := mergeProperties(resolved.Properties, composer.Properties)
		if err != nil {
			return nil, err
		}

		merged.Properties = mergedProperties
	}
	if orderedmap.Len(composer.PatternProperties) > 0 {
		mergedPatternProperties := orderedmap.New[string, *base.SchemaProxy]()
		for pattern, proxy := range resolved.PatternProperties.FromOldest() {
			mergedPatternProperties.Set(pattern, proxy)
		}
		for pattern, proxy := range composer.PatternProperties.FromOldest() {
			mergedPatternProperties.Set(pattern, proxy)
		}

		merged.PatternProperties = mergedPatternProperties
	}
	if len(composer.Required) > 0 {
		merged.Required = unionRequired(resolved.Required, composer.Required)
	}
	if composer.AdditionalProperties != nil {
		mergedAdditionalProperties, err := mergeDynamicValue(resolved.AdditionalProperties, composer.AdditionalProperties)
		if err != nil {
			return nil, err
		}

		merged.AdditionalProperties = mergedAdditionalProperties
	}
	if composer.Items != nil {
		mergedItems, err := mergeDynamicValue(resolved.Items, composer.Items)
		if err != nil {
			return nil, err
		}

		merged.Items = mergedItems
	}
	if len(composer.PrefixItems) > 0 {
		mergedPrefixItems := make([]*base.SchemaProxy, max(len(resolved.PrefixItems), len(composer.PrefixItems)))
		copy(mergedPrefixItems, resolved.PrefixItems)
		copy(mergedPrefixItems, composer.PrefixItems)
		merged.PrefixItems = mergedPrefixItems
	}

	mergedMeta := lookupSchemaMeta(resolved)
	if lookupSchemaMeta(composer).isStringableMultiType {
		mergedMeta.isStringableMultiType = true
	}

	// Validation.
	if len(composer.Enum) > 0 {
		merged.Enum = composer.Enum
	}
	if composer.Pattern != "" {
		merged.Pattern = composer.Pattern
	}
	if composer.Minimum != nil || composer.ExclusiveMinimum != nil {
		bestLower := mergeExactBounds(extractExactLowerBounds(resolved), extractExactLowerBounds(composer), false)
		merged.Minimum, merged.ExclusiveMinimum = exactBoundToSchemaFields(bestLower)
		mergedMeta.lower = bestLower
	}
	if composer.Maximum != nil || composer.ExclusiveMaximum != nil {
		bestUpper := mergeExactBounds(extractExactUpperBounds(resolved), extractExactUpperBounds(composer), true)
		merged.Maximum, merged.ExclusiveMaximum = exactBoundToSchemaFields(bestUpper)
		mergedMeta.upper = bestUpper
	}
	if composer.MinLength != nil {
		merged.MinLength = composer.MinLength
	}
	if composer.MaxLength != nil {
		merged.MaxLength = composer.MaxLength
	}
	if composer.MinItems != nil {
		merged.MinItems = composer.MinItems
	}
	if composer.MaxItems != nil {
		merged.MaxItems = composer.MaxItems
	}
	if composer.UniqueItems != nil {
		merged.UniqueItems = composer.UniqueItems
	}
	if composer.MinProperties != nil {
		merged.MinProperties = composer.MinProperties
	}
	if composer.MaxProperties != nil {
		merged.MaxProperties = composer.MaxProperties
	}

	storeSchemaMeta(&merged, mergedMeta)

	return &merged, nil
}

func extractExactLowerBounds(s *base.Schema) []exactBound {
	if s == nil {
		return nil
	}
	if meta := lookupSchemaMeta(s); meta.lower != nil {
		return []exactBound{*meta.lower}
	}

	lowSchema := s.GoLow()
	var bounds []exactBound

	if s.Minimum != nil {
		lowNode, lowVal, hasLow := lowMinFloat(lowSchema)
		if b, ok := makeExactBound(*s.Minimum, lowNode, lowVal, hasLow, s.ExclusiveMinimum != nil && s.ExclusiveMinimum.IsA() && s.ExclusiveMinimum.A, false); ok {
			bounds = append(bounds, b)
		}
	}
	if s.ExclusiveMinimum != nil && s.ExclusiveMinimum.IsB() {
		lowNode, lowVal, hasLow := lowExclusiveMinFloat(lowSchema)
		if b, ok := makeExactBound(s.ExclusiveMinimum.B, lowNode, lowVal, hasLow, true, true); ok {
			bounds = append(bounds, b)
		}
	}

	return bounds
}

func extractExactUpperBounds(s *base.Schema) []exactBound {
	if s == nil {
		return nil
	}
	if meta := lookupSchemaMeta(s); meta.upper != nil {
		return []exactBound{*meta.upper}
	}

	lowSchema := s.GoLow()
	var bounds []exactBound

	if s.Maximum != nil {
		lowNode, lowVal, hasLow := lowMaxFloat(lowSchema)
		if b, ok := makeExactBound(*s.Maximum, lowNode, lowVal, hasLow, s.ExclusiveMaximum != nil && s.ExclusiveMaximum.IsA() && s.ExclusiveMaximum.A, false); ok {
			bounds = append(bounds, b)
		}
	}
	if s.ExclusiveMaximum != nil && s.ExclusiveMaximum.IsB() {
		lowNode, lowVal, hasLow := lowExclusiveMaxFloat(lowSchema)
		if b, ok := makeExactBound(s.ExclusiveMaximum.B, lowNode, lowVal, hasLow, true, true); ok {
			bounds = append(bounds, b)
		}
	}

	return bounds
}

func makeExactBound(highVal float64, lowNode *yaml.Node, lowVal float64, hasLow bool, exclusive, oas31 bool) (exactBound, bool) {
	r, posInf, negInf := ratFromBound(highVal, lowNode, lowVal, hasLow)
	if !posInf && !negInf && r == nil {
		return exactBound{}, false
	}
	return exactBound{
		rat:       r,
		posInf:    posInf,
		negInf:    negInf,
		floatVal:  highVal,
		exclusive: exclusive,
		oas31:     oas31,
	}, true
}

func compareExactBoundVal(a, b exactBound) int {
	aRank := 0
	if a.negInf {
		aRank = -1
	} else if a.posInf {
		aRank = 1
	}
	bRank := 0
	if b.negInf {
		bRank = -1
	} else if b.posInf {
		bRank = 1
	}
	if aRank != bRank {
		if aRank < bRank {
			return -1
		}
		return 1
	}
	if aRank != 0 {
		return 0
	}
	return a.rat.Cmp(b.rat)
}

func mergeExactBounds(a, b []exactBound, isUpper bool) *exactBound {
	var best exactBound
	hasBest := false

	for _, bounds := range [][]exactBound{a, b} {
		for _, cand := range bounds {
			if !hasBest {
				best = cand
				hasBest = true
				continue
			}
			cmpVal := compareExactBoundVal(cand, best)
			stricter := (isUpper && cmpVal < 0) || (!isUpper && cmpVal > 0)
			if stricter || (cmpVal == 0 && cand.exclusive && !best.exclusive) {
				best = cand
			}
		}
	}

	if !hasBest {
		return nil
	}
	return &best
}

func exactBoundToSchemaFields(b *exactBound) (*float64, *base.DynamicValue[bool, float64]) {
	if b == nil {
		return nil, nil
	}
	if !b.exclusive {
		return new(b.floatVal), nil
	}
	if b.oas31 {
		return nil, &base.DynamicValue[bool, float64]{N: 1, B: b.floatVal}
	}
	return new(b.floatVal), &base.DynamicValue[bool, float64]{N: 0, A: true}
}

// mergeProperties returns a new ordered map holding the resolved subschema's properties followed by the composing
// schema's own properties. A key defined on both sides is composed, not replaced: the composing schema's keywords
// are overlaid onto the resolved schema's property, so a composing schema can refine one property -- deprecate it,
// tighten a bound -- without restating the type and constraints the $ref already supplies. Neither input is mutated.
func mergeProperties(resolved *orderedmap.Map[string, *base.SchemaProxy], composer *orderedmap.Map[string, *base.SchemaProxy]) (*orderedmap.Map[string, *base.SchemaProxy], *SchemaError) {
	merged := orderedmap.New[string, *base.SchemaProxy]()

	for name, proxy := range resolved.FromOldest() {
		merged.Set(name, proxy)
	}

	for name, proxy := range composer.FromOldest() {
		resolvedProxy, collides := merged.Get(name)
		if !collides {
			merged.Set(name, proxy)
			continue
		}

		composedProxy, err := composeProxies(proxy, resolvedProxy)
		if err != nil {
			return nil, err
		}

		merged.Set(name, composedProxy)
	}

	return merged, nil
}

// mergeDynamicValue composes the `items` or `additionalProperties` of a composing schema with the resolved
// subschema's. Both sides have to be carrying a schema for that to mean anything; when either is the boolean form,
// or the resolved subschema has none, the composing schema's value is taken as-is.
func mergeDynamicValue(resolved *base.DynamicValue[*base.SchemaProxy, bool], composer *base.DynamicValue[*base.SchemaProxy, bool]) (*base.DynamicValue[*base.SchemaProxy, bool], *SchemaError) {
	if resolved == nil || !resolved.IsA() || !composer.IsA() {
		return composer, nil
	}

	composedProxy, err := composeProxies(composer.A, resolved.A)
	if err != nil {
		return nil, err
	}

	return &base.DynamicValue[*base.SchemaProxy, bool]{A: composedProxy}, nil
}

// composeProxies overlays the keywords of one schema proxy onto another, returning a proxy over the result. Used
// for the nested schemas -- colliding properties, items, additionalProperties -- where a composing schema refines
// the $ref target rather than replacing it wholesale.
func composeProxies(composerProxy *base.SchemaProxy, resolvedProxy *base.SchemaProxy) (*base.SchemaProxy, *SchemaError) {
	composerSchema, composerStringable, err := buildSchemaProxy(composerProxy)
	if err != nil {
		return nil, err
	}

	resolvedSchema, resolvedStringable, err := buildSchemaProxy(resolvedProxy)
	if err != nil {
		return nil, err
	}

	composedSchema, err := overlaySiblings(composerSchema, resolvedSchema, overlayTypeInfo)
	if err != nil {
		return nil, err
	}

	if composerStringable || resolvedStringable {
		meta := lookupSchemaMeta(composedSchema)
		if composedSchema == resolvedSchema || composedSchema == composerSchema {
			cloned := *composedSchema
			composedSchema = &cloned
		}
		meta.isStringableMultiType = true
		storeSchemaMeta(composedSchema, meta)
	}

	return base.CreateSchemaProxy(composedSchema), nil
}

// unionRequired returns a new slice containing every name in either list, in resolved-then-composer order. A new
// slice is always allocated: appending onto resolved could write into the shared *base.Schema's backing array.
func unionRequired(resolved []string, composer []string) []string {
	merged := make([]string, 0, len(resolved)+len(composer))
	merged = append(merged, resolved...)

	for _, name := range composer {
		if !slices.Contains(merged, name) {
			merged = append(merged, name)
		}
	}

	return merged
}

// retrieveType will return the JSON schema type. Support for multi-types is restricted to combinations of "null" and another type, i.e. ["null", "string"],
// or "string" paired with a stringable primitive type.
func retrieveType(schema *base.Schema) (string, bool, *SchemaError) {
	switch len(schema.Type) {
	case 0:
		// Properties are only valid applying to objects, it's possible tools might omit the type
		// https://github.com/doitintl/terraform-plugin-codegen-openapi/issues/79
		if schema.Properties != nil && schema.Properties.Len() > 0 {
			return util.OAS_type_object, false, nil
		}

		return "", false, SchemaErrorFromProxy(errors.New("no 'type' array or supported allOf, oneOf, anyOf constraint - attribute cannot be created"), schema.ParentProxy)
	case 1:
		return schema.Type[0], false, nil
	case 2:
		// Check for null type, if found, return the other type
		if schema.Type[0] == util.OAS_type_null {
			return schema.Type[1], false, nil
		} else if schema.Type[1] == util.OAS_type_null {
			return schema.Type[0], false, nil
		}

		// Check for string type, if the other type can be represented as a string, return the string type
		if schema.Type[0] == util.OAS_type_string && isStringableType(schema.Type[1]) {
			return schema.Type[0], true, nil
		} else if schema.Type[1] == util.OAS_type_string && isStringableType(schema.Type[0]) {
			return schema.Type[1], true, nil
		}
	}

	return "", false, SchemaErrorFromNode(fmt.Errorf("%v - %w", schema.Type, ErrMultiTypeSchema), schema, Type)
}

func isStringableType(t string) bool {
	switch t {
	case util.OAS_type_integer:
		return true
	case util.OAS_type_number:
		return true
	case util.OAS_type_boolean:
		return true
	default:
		return false
	}
}
