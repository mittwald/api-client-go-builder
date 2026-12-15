package generator

import "testing"

// Subtype file names are derived from property names. Some suffixes are treated
// specially by the Go toolchain ("_test.go", or GOOS/GOARCH names), and "_test.go"
// also collides with the parent type's generated test file; see e.g. the "test"
// property of de.mittwald.v1.container.Healthcheck.
func TestSchemaNameForSubtypeAvoidsReservedFileSuffixes(t *testing.T) {
	parent := SchemaName{
		StructName:  "Healthcheck",
		PackageKey:  "containerv2",
		PackagePath: "schemas/containerv2/healthcheck.go",
	}

	cases := map[string]string{
		"test":     "schemas/containerv2/healthcheck_test_type.go",
		"linux":    "schemas/containerv2/healthcheck_linux_type.go",
		"arm64":    "schemas/containerv2/healthcheck_arm64_type.go",
		"interval": "schemas/containerv2/healthcheck_interval.go",
		"testCmd":  "schemas/containerv2/healthcheck_testcmd.go",
	}

	for subtype, want := range cases {
		got := parent.ForSubtype(subtype)
		if got.PackagePath != want {
			t.Errorf("ForSubtype(%q).PackagePath = %q, want %q", subtype, got.PackagePath, want)
		}
		if got.PackagePath == parent.ForTestcase().PackagePath {
			t.Errorf("ForSubtype(%q) collides with the parent's test file %q", subtype, got.PackagePath)
		}
	}

	if got, want := parent.ForSubtype("test").StructName, "HealthcheckTest"; got != want {
		t.Errorf("ForSubtype(\"test\").StructName = %q, want %q", got, want)
	}
}
