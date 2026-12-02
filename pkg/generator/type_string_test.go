package generator

import "testing"

// A string component schema is emitted as a named type (e.g. "type HashPrefix
// string"), so converting it to a string (e.g. for use in url.PathEscape) needs
// an explicit conversion. Inline string schemas are plain strings and need none.
func TestStringTypeEmitToString(t *testing.T) {
	named := &StringType{BaseType: BaseType{Names: SchemaName{StructName: "HashPrefix", ForceNamedType: true}}}
	if got, want := named.EmitToString("r.HashPrefix", nil), "string(r.HashPrefix)"; got != want {
		t.Errorf("named string type: got %q, want %q", got, want)
	}

	inline := &StringType{BaseType: BaseType{Names: SchemaName{StructName: "HashPrefix"}}}
	if got, want := inline.EmitToString("r.HashPrefix", nil), "r.HashPrefix"; got != want {
		t.Errorf("inline string type: got %q, want %q", got, want)
	}
}
