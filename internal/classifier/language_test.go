package classifier

import "testing"

func TestDetect(t *testing.T) {
	cases := []struct{ input, want string }{
		{"A empresa anuncia uma nova ferramenta de segurança para usuários", "pt-BR"},
		{"The company announces a new security tool for users", "en"},
		{"La empresa anuncia una nueva herramienta de seguridad para usuarios", "es"},
		{"OpenAI GPT model", "other"},
	}
	for _, tc := range cases {
		if got := Detect(tc.input); got != tc.want { t.Errorf("Detect(%q)=%q, want %q", tc.input, got, tc.want) }
	}
}
