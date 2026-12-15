package generator

import (
	"testing"
)

// OpenAPI 3.2 marks nullable schemas with "null" in the type list, a null enum value or
// `anyOf: [<composition>, {type: "null"}]` where OpenAPI 3.0 had `nullable: true`. The
// generated types must be the same for both spec versions.
func TestBuildTypeFromOpenAPI32NullableSchemas(t *testing.T) {
	spec := []byte(`{
  "openapi": "3.2.0",
  "info": {"title": "test", "version": "1.0.0"},
  "paths": {},
  "components": {
    "schemas": {
      "de.mittwald.v1.example.Target": {"type": "object", "properties": {"id": {"type": "string"}}},
      "de.mittwald.v1.example.NullableString": {"type": ["string", "null"]},
      "de.mittwald.v1.example.NullableEnum": {"type": ["string", "null"], "enum": ["a", "b", null]},
      "de.mittwald.v1.example.NullableAllOf": {
        "anyOf": [{"allOf": [{"$ref": "#/components/schemas/de.mittwald.v1.example.Target"}]}, {"type": "null"}]
      },
      "de.mittwald.v1.example.NullableRef": {
        "anyOf": [{"$ref": "#/components/schemas/de.mittwald.v1.example.Target"}, {"type": "null"}]
      }
    }
  }
}`)

	doc, err := buildSpec(spec)
	if err != nil {
		t.Fatalf("buildSpec failed: %v", err)
	}

	store := NewTypeStore()
	sg := SchemaGenerator{SchemaNamingStrategy: MittwaldAPIVersionSchemaStrategy("v2")}
	built := map[string]Type{}
	for schemaName, schema := range doc.Model.Components.Schemas.FromOldest() {
		typ, err := sg.Build(schemaName, schema, store)
		if err != nil {
			t.Fatalf("building %s failed: %v", schemaName, err)
		}
		built[schemaName] = typ
	}

	if _, ok := built["de.mittwald.v1.example.NullableString"].(*StringType); !ok {
		t.Errorf("NullableString: want *StringType, got %T", built["de.mittwald.v1.example.NullableString"])
	}

	enumType, ok := built["de.mittwald.v1.example.NullableEnum"].(*StringEnumType)
	if !ok {
		t.Fatalf("NullableEnum: want *StringEnumType, got %T", built["de.mittwald.v1.example.NullableEnum"])
	}
	if len(enumType.Cases) != 2 || enumType.Cases[0] != "a" || enumType.Cases[1] != "b" {
		t.Errorf("NullableEnum: want cases [a b], got %v", enumType.Cases)
	}

	nullableAllOf, ok := built["de.mittwald.v1.example.NullableAllOf"].(*ExplicitlyNullableType)
	if !ok {
		t.Fatalf("NullableAllOf: want *ExplicitlyNullableType, got %T", built["de.mittwald.v1.example.NullableAllOf"])
	}
	if _, ok := nullableAllOf.InnerType.(*ReferenceType); !ok {
		t.Errorf("NullableAllOf: want a *ReferenceType inside, got %T", nullableAllOf.InnerType)
	}

	if _, ok := built["de.mittwald.v1.example.NullableRef"].(*ReferenceType); !ok {
		t.Errorf("NullableRef: want *ReferenceType, got %T", built["de.mittwald.v1.example.NullableRef"])
	}
}

func TestHTTPMethodExpression(t *testing.T) {
	cases := map[string]string{
		"get":   "http.MethodGet",
		"patch": "http.MethodPatch",
		"query": `"QUERY"`,
	}
	for operationKey, want := range cases {
		if got := httpMethodExpression(operationKey); got != want {
			t.Errorf("httpMethodExpression(%q) = %s, want %s", operationKey, got, want)
		}
	}
}

// A path item's `query` operation (OpenAPI 3.2) is collected like any other operation.
func TestCollectQueryOperations(t *testing.T) {
	spec := []byte(`{
  "openapi": "3.2.0",
  "info": {"title": "test", "version": "1.0.0"},
  "tags": [{"name": "Example"}],
  "paths": {
    "/v2/examples": {
      "query": {"operationId": "example-query-examples", "tags": ["Example"], "responses": {"200": {"description": "ok"}}}
    }
  }
}`)

	doc, err := buildSpec(spec)
	if err != nil {
		t.Fatalf("buildSpec failed: %v", err)
	}

	clientSet := ClientSet{spec: &doc.Model}
	operations := clientSet.collectOperationsWithTag("Example")
	if len(operations) != 1 || operations[0].Method != "query" {
		t.Fatalf("want one query operation, got %+v", operations)
	}
}
