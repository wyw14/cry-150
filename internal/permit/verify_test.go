package permit

import "testing"

func TestPermitBuildCannotMutateZonePrerequisiteTemplate(t *testing.T) {
	builder := NewBuilder()
	if err := builder.Register("suite-b", []string{"pressure:stable"}); err != nil {
		t.Fatal(err)
	}
	if _, err := builder.Build("suite-b", "door:a:closed"); err != nil {
		t.Fatal(err)
	}
	second, err := builder.Build("suite-b", "door:b:closed")
	if err != nil {
		t.Fatal(err)
	}
	for _, condition := range second {
		if condition == "door:a:closed" {
			t.Fatalf("second permit inherited a previous dynamic condition: %v", second)
		}
	}
	if template := builder.Template("suite-b"); len(template) != 1 || template[0] != "pressure:stable" {
		t.Fatalf("registered template changed: %v", template)
	}
}
