package strictjson

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type policy struct {
	Label    string `json:"label"`
	Decimals int    `json:"decimals"`
}

// TestDecodeRefusesASecondTopLevelValue pins down that a document holding more
// than one top-level value is refused. Two concatenated objects are what an
// editor or a careless merge produces, and silently honouring only the first one
// means the second half of somebody's policy never takes effect.
func TestDecodeRefusesASecondTopLevelValue(t *testing.T) {
	cases := map[string]string{
		"two objects":          `{"label":"first"}{"label":"second"}`,
		"two objects on lines": "{\"label\":\"first\"}\n{\"label\":\"second\"}\n",
		"object then array":    `{"label":"first"} [1,2,3]`,
		"object then scalar":   `{"label":"first"} 7`,
		"object then null":     `{"label":"first"} null`,
		"three objects":        `{"label":"a"}{"label":"b"}{"label":"c"}`,
	}
	for name, body := range cases {
		var target policy
		err := Decode([]byte(body), &target)
		if err == nil {
			t.Errorf("%s: a document with a second top-level value must be refused, decoded %+v",
				name, target)
			continue
		}
		if !strings.Contains(err.Error(), "second top-level value") &&
			!strings.Contains(err.Error(), "trailing content") {
			t.Errorf("%s: the error must describe the trailing value, got %v", name, err)
		}
	}
}

// TestDecodeFileRefusesASecondTopLevelValue is the same rule reached through the
// file entry point every document loader uses.
func TestDecodeFileRefusesASecondTopLevelValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "policy.json")
	body := "{\"label\":\"first\",\"decimals\":3}\n{\"label\":\"second\",\"decimals\":9}\n"
	if err := os.WriteFile(path, []byte(body), 0o640); err != nil {
		t.Fatalf("write: %v", err)
	}
	var target policy
	err := DecodeFile(path, &target)
	if err == nil {
		t.Fatalf("a duplicated document must be refused, decoded %+v", target)
	}
	if !strings.Contains(err.Error(), "policy.json") {
		t.Errorf("the error must name the file, got %v", err)
	}
}

// TestDecodeStillAcceptsASingleValueWithSurroundingWhitespace guards the fix from
// being applied too broadly: trailing whitespace and a trailing newline are not
// a second value.
func TestDecodeStillAcceptsASingleValueWithSurroundingWhitespace(t *testing.T) {
	for _, body := range []string{
		`{"label":"only","decimals":3}`,
		"  {\"label\":\"only\",\"decimals\":3}  \n",
		"{\"label\":\"only\",\"decimals\":3}\n\n\n",
	} {
		var target policy
		if err := Decode([]byte(body), &target); err != nil {
			t.Fatalf("a single document must decode (%q): %v", body, err)
		}
		if target.Label != "only" || target.Decimals != 3 {
			t.Fatalf("decoded %+v", target)
		}
	}
}
