package classifier

import "testing"

func TestAnalyzeCategories(t *testing.T){
 cases:=[]struct{text,fallback,want string}{
  {"New zero-day vulnerability actively exploited in Linux servers","cybersecurity","cybersecurity"},
  {"OpenAI releases a new large language model","ai","ai"},
  {"Go programming language announces new compiler features","development","development"},
  {"Kubernetes cloud infrastructure update","infrastructure","infrastructure"},
  {"New satellite imagery and remote sensing data","geotechnology","geotechnology"},
  {"A technology company announces quarterly results","general","general"},
 }
 for _,tc:=range cases{got:=Analyze(tc.text,tc.fallback);if got.Category!=tc.want{t.Errorf("Analyze(%q).Category=%q, want %q",tc.text,got.Category,tc.want)}}
}
func TestCriticalPriority(t *testing.T){got:=Analyze("Critical zero-day vulnerability actively exploited","cybersecurity");if got.Priority!="critical"{t.Fatalf("priority=%q, want critical",got.Priority)}}
