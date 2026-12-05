package classifier

import "testing"

func TestAnalyzeExpandedCategories(t *testing.T) {
 cases:=[]struct{text,fallback,want string}{
  {"New zero-day vulnerability actively exploited in Linux servers","cybersecurity","cybersecurity"},
  {"OpenAI releases a new large language model","ai","ai"},
  {"Go programming language announces new compiler features","development","development"},
  {"Kubernetes cloud infrastructure update","infrastructure","infrastructure"},
  {"New satellite imagery and remote sensing data","geotechnology","geotechnology"},
  {"Apple announces new iPhone and iOS features","mobile","mobile"},
  {"Brazilian startup raises a new venture capital funding round","startups","startups"},
  {"5G telecom operator expands fiber optic broadband","telecom","telecom"},
  {"New privacy regulation and data protection rules","privacy","privacy"},
  {"DuckDB adds new SQL analytics features","data","data"},
  {"Godot game engine releases new video game development tools","gaming","gaming"},
  {"NASA announces a new space mission and satellite launch","space","space"},
  {"Industrial robotics and autonomous systems research","robotics","robotics"},
 }
 for _,tc:=range cases { got:=Analyze(tc.text,tc.fallback); if got.Category!=tc.want { t.Errorf("Analyze(%q).Category=%q, want %q",tc.text,got.Category,tc.want) } }
}
func TestCriticalPriority(t *testing.T) { got:=Analyze("Critical zero-day vulnerability actively exploited","cybersecurity"); if got.Priority!="critical" { t.Fatalf("priority=%q, want critical",got.Priority) } }
