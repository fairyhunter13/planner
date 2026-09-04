package agent

import "testing"

func TestExtractJSON(t *testing.T) {
	cases := []struct {
		name, in, want string
		wantErr        bool
	}{
		{name: "bare object", in: `{"a":1}`, want: `{"a":1}`},
		{name: "prose before", in: `Sure! Here is the plan: {"a":1}`, want: `{"a":1}`},
		{name: "prose after", in: `{"a":1} Let me know if you want changes.`, want: `{"a":1}`},
		{name: "fenced", in: "```json\n{\"a\":1}\n```", want: `{"a":1}`},
		{name: "nested", in: `x {"a":{"b":2}} y`, want: `{"a":{"b":2}}`},
		{name: "brace inside string", in: `{"note":"a } is not the end"}`, want: `{"note":"a } is not the end"}`},
		{name: "escaped quote", in: `{"note":"he said \"go\" }"}`, want: `{"note":"he said \"go\" }"}`},
		{name: "no object", in: `I cannot help with that.`, wantErr: true},
		{name: "unclosed", in: `{"a":1`, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ExtractJSON(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatalf("want an error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
