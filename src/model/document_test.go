package model

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDocumentJSONHasFile(t *testing.T) {
	key := "1-abc.pdf"

	for _, tc := range []struct {
		key  *string
		want string
	}{{nil, `"HasFile":false`}, {&key, `"HasFile":true`}} {
		out, err := json.Marshal(Document{Id: 1, FileKey: tc.key})
		if err != nil {
			t.Fatal(err)
		}
		s := string(out)
		if !strings.Contains(s, tc.want) || !strings.Contains(s, `"Id":1`) || strings.Contains(s, "abc") {
			t.Fatalf("json = %s", s)
		}
	}
}
