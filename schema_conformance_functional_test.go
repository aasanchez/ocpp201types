//go:build !unit && !integration

package ocpp201types

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The schema conformance tests check the package against the official OCPP
// 2.0.1 JSON schemas (Part 3). The schemas in testdata/schemas are the 128
// files of the 2020-03-31 edition, copied unchanged from
// spec.d/2.0.1/OCPP-2.0.1_part3_JSON_schemas of github.com/aasanchez/ocpp.md.
//
// Each schema repeats, under "definitions", the datatypes and enumerations
// that its message uses. The tests collect these definitions and check:
//
//   - that a definition says the same in every schema that holds it;
//   - that the enumerations of the schemas and of the package are the same
//     88 types, with the same values;
//   - that the classes of the schemas and the <Class>Fields structs of the
//     package are the same 55 types;
//   - for each field of a class: its name, its Go type (the string length,
//     integer, decimal, dateTime, boolean, enumeration, class or list), and
//     the cardinality that its godoc states (required, optional, minItems,
//     maxItems), and the bounds (minimum, maximum) that its godoc states.
//
// The tests do not check "default": a default says what an absent field
// means to the reader of a JSON message, which the OCPP-J library handles.
// They do not check the messages either: those belong to the messages
// library.

const (
	// schemaDir holds the official schemas.
	schemaDir = "testdata/schemas"
	// schemaPattern matches the file name of every schema.
	schemaPattern = "*.json"
	// schemaCount is the number of schemas: a request and a response for
	// each of the 64 messages.
	schemaCount = 128
	// schemaEnumCount is the number of enumerations in the schemas.
	schemaEnumCount = 88
	// schemaClassCount is the number of classes in the schemas:
	// CustomDataType and the 54 datatypes of Part 2.
	schemaClassCount = 55
	// enumSuffix ends the name of an enumeration.
	enumSuffix = "EnumType"
	// refPrefix starts a reference to a definition.
	refPrefix = "#/definitions/"
	// propertiesField holds the properties of a CustomDataType beyond
	// vendorId.
	propertiesField = "Properties"
	// propertiesType is the Go type of propertiesField.
	propertiesType = "map[string]json.RawMessage"
	// optionalPrefix starts the Go type of an optional field.
	optionalPrefix = "*"
	// listPrefix starts the Go type of a list.
	listPrefix = "[]"
	// manyItems is the upper cardinality of a list with no maxItems.
	manyItems = "*"
	// JSON types and formats of the schemas.
	jsonArray      = "array"
	jsonString     = "string"
	jsonInteger    = "integer"
	jsonNumber     = "number"
	jsonBoolean    = "boolean"
	formatDateTime = "date-time"
	// Go types of the primitives.
	goDateTime = "DateTime"
	goInteger  = "Integer"
	goDecimal  = "Decimal"
	goBoolean  = "bool"
	// Doc spellings of the string types, before "[0..N]".
	docString           = "string"
	docIdentifierString = "identifierString"
	// Go names of the string types, before N.
	goString           = "String"
	goIdentifierString = "IdentifierString"
	// Indexes of the submatches of fieldDocPattern.
	docGoName      = 1
	docJSONName    = 2
	docType        = 3
	docCardinality = 4
	// stringDocLength is the index of the length in stringDocPattern.
	stringDocLength = 2
	// stringDocKind is the index of the kind in stringDocPattern.
	stringDocKind = 1
	// requiredLower and optionalLower are the lower cardinality of a
	// field.
	requiredLower = "1"
	optionalLower = "0"
	// singleUpper is the upper cardinality of a field that is not a list.
	singleUpper = "1"
	// cardinalitySeparator joins the lower and the upper cardinality.
	cardinalitySeparator = ".."
	// oneVersion is the number of versions of a definition that agrees in
	// every schema.
	oneVersion = 1
	// shortestFloat and floatBits format a bound in as few digits as
	// needed.
	shortestFloat = -1
	floatBits     = 64
)

// fieldDocPattern matches the start of the godoc of a class field, for
// example "Limit is limit, decimal, 1..1." It captures the Go name, the
// spec name, the type and the cardinality.
var fieldDocPattern = regexp.MustCompile(
	`^(\w+) is (\w+), (.+?), (\d+\.\.(?:\d+|\*))(?:[ .]|$)`,
)

// stringDocPattern matches the type of a string field in its godoc, for
// example "identifierString[0..36]". It captures the kind and the length.
var stringDocPattern = regexp.MustCompile(`^(\w+)\[0\.\.(\d+)\]$`)

// schemaFile is the part of an OCPP 2.0.1 schema that the tests read.
type schemaFile struct {
	Definitions map[string]json.RawMessage `json:"definitions"`
}

// schemaNode is the part of a draft-06 definition or property that the
// OCPP 2.0.1 schemas use, without description, javaType and default.
type schemaNode struct {
	Ref                  string                 `json:"$ref"`
	Type                 string                 `json:"type"`
	Format               string                 `json:"format"`
	Enum                 []string               `json:"enum"`
	Properties           map[string]*schemaNode `json:"properties"`
	Required             []string               `json:"required"`
	AdditionalProperties *bool                  `json:"additionalProperties"`
	Items                *schemaNode            `json:"items"`
	AdditionalItems      *bool                  `json:"additionalItems"`
	MinItems             *int                   `json:"minItems"`
	MaxItems             *int                   `json:"maxItems"`
	MaxLength            *int                   `json:"maxLength"`
	Minimum              *float64               `json:"minimum"`
	Maximum              *float64               `json:"maximum"`
}

// goField is one field of a <Class>Fields struct, as the source states it.
type goField struct {
	name   string
	goType string
	doc    string
}

// fieldDoc is what the start of the godoc of a class field states.
type fieldDoc struct {
	goName      string
	jsonName    string
	ocppType    string
	cardinality string
}

// schemaField is one property of a class, and whether the class requires
// it.
type schemaField struct {
	property *schemaNode
	required bool
}

// definitionVersions holds, for each definition name, the schemas that
// hold each text of the definition.
type definitionVersions map[string]map[string][]string

// loadDefinitions reads every schema. It returns each definition by name,
// and the versions of each definition.
func loadDefinitions(
	t *testing.T,
) (map[string]*schemaNode, definitionVersions) {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(schemaDir, schemaPattern))
	if err != nil {
		t.Fatalf("filepath.Glob: %v", err)
	}

	if len(files) != schemaCount {
		t.Fatalf("schemas = %d, want %d", len(files), schemaCount)
	}

	definitions := map[string]*schemaNode{}
	versions := definitionVersions{}

	for _, file := range files {
		for name, raw := range readDefinitions(t, file) {
			node := decodeNode(t, file, raw)
			definitions[name] = node
			versions.add(name, encodeNode(t, node), filepath.Base(file))
		}
	}

	return definitions, versions
}

// add records that file holds the definition name with the given text.
func (versions definitionVersions) add(name, text, file string) {
	if versions[name] == nil {
		versions[name] = map[string][]string{}
	}

	versions[name][text] = append(versions[name][text], file)
}

// readDefinitions returns the raw definitions of one schema file.
func readDefinitions(t *testing.T, file string) map[string]json.RawMessage {
	t.Helper()

	data, err := os.ReadFile(file) //nolint:gosec // A file of testdata.
	if err != nil {
		t.Fatalf("os.ReadFile(%s): %v", file, err)
	}

	var schema schemaFile

	err = json.Unmarshal(data, &schema)
	if err != nil {
		t.Fatalf("json.Unmarshal(%s): %v", file, err)
	}

	return schema.Definitions
}

// decodeNode decodes one definition.
func decodeNode(t *testing.T, file string, raw json.RawMessage) *schemaNode {
	t.Helper()

	var node schemaNode

	err := json.Unmarshal(raw, &node)
	if err != nil {
		t.Fatalf("json.Unmarshal(%s): %v", file, err)
	}

	return &node
}

// encodeNode returns the JSON text of a definition without description,
// javaType and default, so that two definitions compare as text.
func encodeNode(t *testing.T, node *schemaNode) string {
	t.Helper()

	data, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	return string(data)
}

// loadTypeSpecs parses the non-test Go files of the package and returns
// their type declarations.
func loadTypeSpecs(t *testing.T) []*ast.TypeSpec {
	t.Helper()

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("filepath.Glob: %v", err)
	}

	fileSet := token.NewFileSet()

	var specs []*ast.TypeSpec

	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}

		specs = append(specs, fileTypeSpecs(t, fileSet, file)...)
	}

	return specs
}

// fileTypeSpecs parses one Go file and returns its type declarations.
func fileTypeSpecs(
	t *testing.T,
	fileSet *token.FileSet,
	file string,
) []*ast.TypeSpec {
	t.Helper()

	parsed, err := parser.ParseFile(fileSet, file, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parser.ParseFile(%s): %v", file, err)
	}

	specs := make([]*ast.TypeSpec, noLength, len(parsed.Decls))

	for _, decl := range parsed.Decls {
		specs = append(specs, declTypeSpecs(decl)...)
	}

	return specs
}

// declTypeSpecs returns the type declarations of one declaration.
func declTypeSpecs(decl ast.Decl) []*ast.TypeSpec {
	general, ok := decl.(*ast.GenDecl)
	if !ok || general.Tok != token.TYPE {
		return nil
	}

	var specs []*ast.TypeSpec

	for _, spec := range general.Specs {
		if typeSpec, isType := spec.(*ast.TypeSpec); isType {
			specs = append(specs, typeSpec)
		}
	}

	return specs
}

// sourceClasses returns the fields of each <Class>Fields struct, by class
// name.
func sourceClasses(specs []*ast.TypeSpec) map[string][]goField {
	classes := map[string][]goField{}

	for _, spec := range specs {
		structType, ok := spec.Type.(*ast.StructType)
		if ok && strings.HasSuffix(spec.Name.Name, fieldsSuffix) {
			name := strings.TrimSuffix(spec.Name.Name, fieldsSuffix)
			classes[name] = structFields(structType)
		}
	}

	return classes
}

// sourceEnums returns the names of the enumeration types, sorted.
func sourceEnums(specs []*ast.TypeSpec) []string {
	var enums []string

	for _, spec := range specs {
		if strings.HasSuffix(spec.Name.Name, enumSuffix) {
			enums = append(enums, spec.Name.Name)
		}
	}

	slices.Sort(enums)

	return enums
}

// structFields returns the fields of a struct with their Go type and their
// godoc on one line.
func structFields(structType *ast.StructType) []goField {
	var fields []goField

	for _, field := range structType.Fields.List {
		for _, name := range field.Names {
			fields = append(fields, goField{
				name:   name.Name,
				goType: types.ExprString(field.Type),
				doc:    strings.Join(strings.Fields(field.Doc.Text()), " "),
			})
		}
	}

	return fields
}

// TestSchemas_DefinitionsAgree checks that each definition says the same in
// every schema that holds it, apart from description, javaType and default.
func TestSchemas_DefinitionsAgree(t *testing.T) {
	t.Parallel()

	_, versions := loadDefinitions(t)

	for name, texts := range versions {
		if len(texts) != oneVersion {
			t.Errorf("%s differs between schemas: %q",
				name, slices.Sorted(maps.Keys(texts)))
		}
	}
}

// schemaEnums returns the sorted values of each enumeration of the
// schemas, by name.
func schemaEnums(definitions map[string]*schemaNode) map[string][]string {
	enums := map[string][]string{}

	for name, node := range definitions {
		if node.Enum != nil {
			enums[name] = slices.Sorted(slices.Values(node.Enum))
		}
	}

	return enums
}

// sourceEnumValues returns the sorted values of each enumeration of the
// package, by name: the string constants that the package source declares
// with each enumeration type.
func sourceEnumValues(t *testing.T) map[string][]string {
	t.Helper()

	values := map[string][]string{}

	for _, valueSpec := range constSpecs(parsePackageFiles(t)) {
		typeName, ok := valueSpec.Type.(*ast.Ident)
		if !ok || !isEnumerationValue(valueSpec) {
			continue
		}

		value := constantText(t, valueSpec.Values[astFirst])
		for range valueSpec.Names {
			values[typeName.Name] = append(values[typeName.Name], value)
		}
	}

	for name := range values {
		slices.Sort(values[name])
	}

	return values
}

// constantText returns the text of the string literal expr, optionally in
// parentheses.
func constantText(t *testing.T, expr ast.Expr) string {
	t.Helper()

	if paren, ok := expr.(*ast.ParenExpr); ok {
		expr = paren.X
	}

	lit, ok := expr.(*ast.BasicLit)
	if !ok {
		t.Fatalf("%T is not a string literal", expr)
	}

	text, err := strconv.Unquote(lit.Value)
	if err != nil {
		t.Fatalf("strconv.Unquote(%s): %v", lit.Value, err)
	}

	return text
}

// TestSchemas_Enumerations checks that the schemas and the package have
// the same enumerations, each with the same values.
func TestSchemas_Enumerations(t *testing.T) {
	t.Parallel()

	definitions, _ := loadDefinitions(t)
	enums := schemaEnums(definitions)
	names := slices.Sorted(maps.Keys(enums))

	if len(names) != schemaEnumCount {
		t.Errorf("schema enumerations = %d, want %d",
			len(names), schemaEnumCount)
	}

	got := sourceEnums(loadTypeSpecs(t))
	if !slices.Equal(got, names) {
		t.Errorf("enumeration types = %q, want %q", got, names)
	}

	values := sourceEnumValues(t)

	for _, name := range names {
		if !slices.Equal(values[name], enums[name]) {
			t.Errorf("%s values = %q, want %q",
				name, values[name], enums[name])
		}
	}
}

// TestSchemas_Classes checks that the schemas and the package have the
// same classes, and that every class has the same fields.
func TestSchemas_Classes(t *testing.T) {
	t.Parallel()

	definitions, _ := loadDefinitions(t)
	classes := sourceClasses(loadTypeSpecs(t))
	enums := schemaEnums(definitions)

	var names []string

	for name := range definitions {
		if enums[name] == nil {
			names = append(names, name)
		}
	}

	slices.Sort(names)

	if len(names) != schemaClassCount {
		t.Errorf("schema classes = %d, want %d", len(names), schemaClassCount)
	}

	if got := slices.Sorted(maps.Keys(classes)); !slices.Equal(got, names) {
		t.Errorf("classes = %q, want %q", got, names)
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkClass(t, definitions[name], classes[name])
		})
	}
}

// checkClass checks the fields of one class against its definition. Only
// a class whose schema does not set additionalProperties to false has the
// Properties field, which holds the properties the schema does not list.
func checkClass(t *testing.T, node *schemaNode, fields []goField) {
	t.Helper()

	closed := node.AdditionalProperties != nil && !*node.AdditionalProperties
	seen := map[string]bool{}
	extension := false

	for _, field := range fields {
		if field.name == propertiesField {
			extension = true

			checkExtension(t, field)

			continue
		}

		seen[checkClassField(t, node, field)] = true
	}

	if closed == extension {
		t.Errorf("additionalProperties = %v, but Properties field = %v",
			!closed, extension)
	}

	checkPropertiesSeen(t, node, seen)
}

// checkPropertiesSeen checks that every property of a class has a field.
func checkPropertiesSeen(t *testing.T, node *schemaNode, seen map[string]bool) {
	t.Helper()

	for jsonName := range node.Properties {
		if !seen[jsonName] {
			t.Errorf("property %s has no field", jsonName)
		}
	}
}

// checkExtension checks the Go type of the Properties field.
func checkExtension(t *testing.T, field goField) {
	t.Helper()

	if field.goType != propertiesType {
		t.Errorf("%s type = %s, want %s",
			field.name, field.goType, propertiesType)
	}
}

// checkClassField checks one field of a class against the property that
// its godoc names, and returns the name of that property.
func checkClassField(t *testing.T, node *schemaNode, field goField) string {
	t.Helper()

	doc := parseFieldDoc(field.doc)
	if doc == nil {
		t.Errorf("%s godoc %q has no \"Name is name, type, m..n\"",
			field.name, field.doc)

		return ""
	}

	property := node.Properties[doc.jsonName]
	if doc.goName != field.name || property == nil {
		t.Errorf("%s godoc names %s %s, not a property of the schema",
			field.name, doc.goName, doc.jsonName)

		return doc.jsonName
	}

	checkField(t, field, doc, schemaField{
		property: property,
		required: slices.Contains(node.Required, doc.jsonName),
	})

	return doc.jsonName
}

// parseFieldDoc reads the start of the godoc of a class field. It returns
// nil when the godoc does not start as fieldDocPattern says.
func parseFieldDoc(text string) *fieldDoc {
	match := fieldDocPattern.FindStringSubmatch(text)
	if match == nil {
		return nil
	}

	return &fieldDoc{
		goName:      match[docGoName],
		jsonName:    match[docJSONName],
		ocppType:    match[docType],
		cardinality: match[docCardinality],
	}
}

// checkField checks the Go type, the cardinality and the bounds of one
// field.
func checkField(t *testing.T, field goField, doc *fieldDoc, want schemaField) {
	t.Helper()

	if got := cardinality(want); doc.cardinality != got {
		t.Errorf("%s godoc cardinality = %s, want %s",
			field.name, doc.cardinality, got)
	}

	goType := goTypeOf(want.property, doc.ocppType)
	if want.property.Type != jsonArray && !want.required {
		goType = optionalPrefix + goType
	}

	if field.goType != goType {
		t.Errorf("%s type = %s, want %s", field.name, field.goType, goType)
	}

	checkBounds(t, field.name, want.property, doc.ocppType)
}

// cardinality returns the cardinality of a property, as Part 2 writes it:
// 1..1 or 0..1 for one value, and for a list 1 or 0, then the maximum
// number of items or *.
func cardinality(field schemaField) string {
	lower := optionalLower
	if field.required {
		lower = requiredLower
	}

	upper := singleUpper

	switch {
	case field.property.Type != jsonArray:
	case field.property.MaxItems == nil:
		upper = manyItems
	default:
		upper = strconv.Itoa(*field.property.MaxItems)
	}

	return lower + cardinalitySeparator + upper
}

// goTypeOf returns the Go type of a required property. ocppType is the
// type that the godoc of the field states; it tells a string from an
// identifierString, which the schemas do not.
func goTypeOf(property *schemaNode, ocppType string) string {
	switch {
	case property.Ref != "":
		return strings.TrimPrefix(property.Ref, refPrefix)
	case property.Type == jsonArray:
		return listPrefix + goTypeOf(property.Items, ocppType)
	case property.Type == jsonString && property.Format == formatDateTime:
		return goDateTime
	case property.Type == jsonString:
		return stringType(property, ocppType)
	case property.Type == jsonInteger:
		return goInteger
	case property.Type == jsonNumber:
		return goDecimal
	case property.Type == jsonBoolean:
		return goBoolean
	default:
		return "unknown schema type " + property.Type
	}
}

// stringType returns the Go type of a string property with maxLength.
func stringType(property *schemaNode, ocppType string) string {
	if property.MaxLength == nil {
		return "string with no maxLength"
	}

	length := strconv.Itoa(*property.MaxLength)

	match := stringDocPattern.FindStringSubmatch(ocppType)
	if match == nil || match[stringDocLength] != length {
		return "godoc type " + ocppType + " with maxLength " + length
	}

	switch match[stringDocKind] {
	case docString:
		return goString + length
	case docIdentifierString:
		return goIdentifierString + length
	default:
		return "unknown string kind " + match[stringDocKind]
	}
}

// checkBounds checks that the godoc of a field states the minimum and the
// maximum of the property, as "0 <= val" and "val <= 100". The unit tests
// of each class check that the constructor enforces them.
func checkBounds(
	t *testing.T,
	name string,
	property *schemaNode,
	ocppType string,
) {
	t.Helper()

	if property.Minimum != nil {
		bound := formatBound(*property.Minimum) + " <= val"
		if !strings.Contains(ocppType, bound) {
			t.Errorf("%s godoc type %q lacks %q", name, ocppType, bound)
		}
	}

	if property.Maximum != nil {
		bound := "val <= " + formatBound(*property.Maximum)
		if !strings.Contains(ocppType, bound) {
			t.Errorf("%s godoc type %q lacks %q", name, ocppType, bound)
		}
	}
}

// formatBound writes a bound of the schemas, which are whole numbers.
func formatBound(bound float64) string {
	return strconv.FormatFloat(bound, 'f', shortestFloat, floatBits)
}
