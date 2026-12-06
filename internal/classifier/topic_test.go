package classifier

import "testing"

func TestAnalyzeExpandedCategories(t *testing.T) {
	cases := []struct{ text, fallback, want string }{
		{"New zero-day vulnerability actively exploited in Linux servers", "linux", "cybersecurity"},
		{"OpenAI releases a new large language model", "ai", "ai"},
		{"Go programming language announces new compiler features", "development", "development"},
		{"Kubernetes cloud infrastructure update", "infrastructure", "infrastructure"},
		{"New satellite imagery and remote sensing data", "geotechnology", "geotechnology"},
		{"Apple announces new iPhone and iOS features", "mobile", "mobile"},
		{"Brazilian startup raises a new venture capital funding round", "startups", "startups"},
		{"5G telecom operator expands fiber optic broadband", "telecom", "telecom"},
		{"New privacy regulation and data protection rules", "privacy", "privacy"},
		{"DuckDB adds new SQL analytics features", "data", "data"},
		{"Godot game engine releases new video game development tools", "gaming", "gaming"},
		{"NASA announces a new space mission and satellite launch", "space", "space"},
		{"Industrial robotics and autonomous systems research", "robotics", "robotics"},
		{"Rainbow Six Siege creative director discusses new Operators", "development", "gaming"},
		{"Physical AI System Design for Supply Chain and Logistics", "development", "ai"},
		{"Architecting reliable geofencing for sound profiles", "development", "mobile"},
	}
	for _, tc := range cases {
		got := Analyze(tc.text, tc.fallback)
		if got.Category != tc.want { t.Errorf("Analyze(%q).Category=%q, want %q", tc.text, got.Category, tc.want) }
	}
}

func TestPriorityDoesNotOverreactToRansomwarePolicy(t *testing.T) {
	got := Analyze("UK advances targeted ransomware payment ban", "cybersecurity")
	if got.Priority != "normal" { t.Fatalf("priority=%q, want normal", got.Priority) }
}

func TestCriticalPriorityRequiresActiveThreat(t *testing.T) {
	cases := []string{
		"Critical zero-day vulnerability actively exploited",
		"Attackers exploit critical Veeam vulnerabilities patched in August",
		"Ransomware group hacks pharma companies and threatens to release data",
		"New zero-day flaw exploited in attacks",
	}
	for _, input := range cases {
		if got := Analyze(input, "general"); got.Priority != "critical" { t.Errorf("Analyze(%q).Priority=%q, want critical", input, got.Priority) }
	}
}

func TestDataBreachIsHighNotAutomaticallyCritical(t *testing.T) {
	got := Analyze("Woolworths discloses data breach affecting up to 14 million Australians", "general")
	if got.Priority != "high" { t.Fatalf("priority=%q, want high", got.Priority) }
	if got.Category != "cybersecurity" { t.Fatalf("category=%q, want cybersecurity", got.Category) }
}

func TestSecurityOverridesBroadVendorTerms(t *testing.T) {
	cases := []struct{ text, want string }{
		{"Mercado Livre denies massive customer data leak", "cybersecurity"},
		{"Docker patches Java4Shell and NGINX HTTP/2 security vulnerability", "cybersecurity"},
		{"GitLab helps find and remediate a critical Java flaw", "cybersecurity"},
	}
	for _, tc := range cases {
		got := Analyze(tc.text, "general")
		if got.Category != tc.want { t.Errorf("Analyze(%q).Category=%q, want %q", tc.text, got.Category, tc.want) }
	}
}

func TestGenericSecurityLanguageDoesNotOverridePublisherCategory(t *testing.T) {
	cases := []struct{ text, fallback, want string }{
		{"Four questions to ask before comparing security platforms", "development", "cybersecurity"},
		{"Learn the rules: The hacker mindset", "development", "development"},
		{"Prove your AI agent guardrails work", "development", "development"},
		{"Docker Sandboxes vs. Containers: Choosing the Right Isolation for AI Agents", "development", "infrastructure"},
		{"GitLab named a Leader in The Forrester Wave: DevOps Platforms, Q4 2026", "development", "development"},
		{"A Chart Is Four Systems in a Trench Coat", "development", "development"},
		{"Auto-Narration Without FFmpeg", "development", "ai"},
	}
	for _, tc := range cases {
		got := Analyze(tc.text, tc.fallback)
		if got.Category != tc.want { t.Errorf("Analyze(%q).Category=%q, want %q", tc.text, got.Category, tc.want) }
	}
}

func TestScoreIsNotHardcodedToCriticalValue(t *testing.T) {
	a := Analyze("Ransomware group hacks pharma giants", "general")
	b := Analyze("GitLab named a Leader in The Forrester Wave: DevOps Platforms", "general")
	if a.Score == 98 || b.Score == 98 { t.Fatalf("scores should be calculated from topical evidence, got %d and %d", a.Score, b.Score) }
	if a.Score <= b.Score { t.Fatalf("security incident score=%d should exceed generic corporate score=%d", a.Score, b.Score) }
}
