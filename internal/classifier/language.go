package classifier

import (
	"regexp"
	"strings"
	"unicode"
)

var wordRE = regexp.MustCompile(`[\p{L}]+`)

var ptWords = map[string]bool{
	"de":true,"da":true,"do":true,"das":true,"dos":true,"em":true,"um":true,"uma":true,"para":true,"com":true,"por":true,"que":true,"não":true,"mais":true,"como":true,"sobre":true,"entre":true,"novo":true,"nova":true,"tecnologia":true,"empresa":true,"governo":true,"segurança":true,"inteligência":true,"lança":true,"anuncia":true,"brasil":true,"usuários":true,"dados":true,"desenvolvimento":true,"ferramenta":true,"sistema":true,"serviço":true,"aplicativo":true,"vazamento":true,"ataque":true,"pesquisa":true,"agora":true,"pode":true,"após":true,"durante":true,"também":true,
}
var enWords = map[string]bool{
	"the":true,"and":true,"for":true,"with":true,"from":true,"this":true,"that":true,"are":true,"was":true,"will":true,"new":true,"how":true,"why":true,"what":true,"technology":true,"company":true,"security":true,"research":true,"announces":true,"launches":true,"users":true,"data":true,"software":true,"update":true,"report":true,"after":true,"about":true,"into":true,"its":true,"their":true,"has":true,"have":true,"could":true,"using":true,"ai":true,"open":true,"source":true,"vulnerability":true,"hackers":true,"breach":true,
}

// Detect returns pt-BR, en or other. This is a lightweight heuristic, not a
// statistical language model; short headlines may be classified as other.
func Detect(text string) string {
	words := wordRE.FindAllString(strings.ToLower(text), -1)
	pt, en := 0, 0
	for _, w := range words {
		if ptWords[w] { pt++ }
		if enWords[w] { en++ }
		for _, r := range w { if unicode.Is(unicode.Mn, r) { pt++ ; break } }
	}
	if len(words) < 3 { return "other" }
	if pt >= 2 && pt >= en+1 { return "pt-BR" }
	if en >= 2 && en >= pt+1 { return "en" }
	return "other"
}

func Allowed(language, filter string) bool {
	switch filter {
	case "all": return true
	case "pt-br": return language == "pt-BR"
	case "en": return language == "en"
	default: return false
	}
}
