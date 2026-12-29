package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryUsesGeneratedTypes(t *testing.T) {
	dir := t.TempDir()
	gen := filepath.Join(dir, "generator")
	types := filepath.Join(dir, "types")
	for _, path := range []string{gen, types} {
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	// Match the declarations emitted by gogen-avro for records and collection wrappers.
	cases := []struct{ file, key, typ string }{
		{"my_name", "my_name", "My_name"},
		{"map_of_my_city", "map_of_my_city", "Map_of_my_city"},
		{"array_of_events", "array_of_events", "Array_of_events"},
		{"map_string", "map_string_wrapper", "MapStringWrapper"},
		{"array_string", "array_string_wrapper", "ArrayStringWrapper"},
	}
	for _, tc := range cases {
		src := "package types\ntype " + tc.typ + " struct{}\n"
		if err := os.WriteFile(filepath.Join(types, tc.file+".go"), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(dir, "registry.exe")
	if out, err := exec.Command("go", "build", "-o", bin, "generateRegistry.go").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	cmd := exec.Command(bin)
	cmd.Dir = gen
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generate: %v\n%s", err, out)
	}
	out, err := os.ReadFile(filepath.Join(types, "registry.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		if !strings.Contains(string(out), "var "+tc.key+" "+tc.typ+"\n") || !strings.Contains(string(out), "case \""+tc.key+"\":") {
			t.Errorf("missing registration for %s as %s", tc.key, tc.typ)
		}
	}
}
