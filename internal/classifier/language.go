package classifier

import (
	"regexp"
	"strings"
)

var wordRE = regexp.MustCompile(`[\p{L}]+`)

var ptWords = map[string]bool{
	"de":true, "da":true, "do":true, "das":true, "dos":true, "em":true,
	"um":true, "uma":true, "para":true, "com":true, "por":true, "que":true,
	"não":true, "mais":true, "como":true, "sobre":true, "entre":true,
	"novo":true, "nova":true, "tecnologia":true, "empresa":true, "governo":true,
	"segurança":true, "inteligência":true, "lança":true, "anuncia":true,
	"brasil":true, "usuários":true, "dados":true, "desenvolvimento":true,
	"ferramenta":true, "sistema":true, "serviço":true, "aplicativo":true,
	"vazamento":true, "ataque":true, "pesquisa":true, "agora":true, "pode":true,
	"após":true, "durante":true, "também":true, "seus":true, "suas":true,
	"foi":true, "será":true, "está":true, "estão":true, "lançou":true,
	"descoberta":true, "para":true, "nas":true, "nos":true, "pela":true,
	"pelos":true, "uma":true, "dos":true, "das":true,
}
var enWords = map[string]bool{
	"the":true, "and":true, "for":true, "with":true, "from":true,
	"this":true, "that":true, "are":true, "was":true, "will":true,
	"new":true, "how":true, "why":true, "what":true, "technology":true,
	"company":true, "security":true, "research":true, "announces":true,
	"launches":true, "users":true, "data":true, "software":true,
	"update":true, "report":true, "after":true, "about":true, "into":true,
	"its":true, "their":true, "has":true, "have":true, "could":true,
	"using":true, "ai":true, "open":true, "source":true,
	"vulnerability":true, "hackers":true, "breach":true, "were":true,
	"announced":true, "releases":true, "researchers":true, "found":true,
	"how":true, "which":true, "who":true, "your":true, "their":true,
}
var esWords = map[string]bool{
	"el":true, "la":true, "los":true, "las":true, "del":true, "una":true,
	"uno":true, "un":true, "y":true, "o":true, "en":true, "con":true,
	"por":true, "para":true, "que":true, "como":true, "sobre":true,
	"entre":true, "desde":true, "hasta":true, "pero":true, "más":true,
	"nueva":true, "nuevo":true, "empresa":true, "seguridad":true,
	"tecnología":true, "investigación":true, "usuarios":true, "datos":true,
	"software":true, "herramienta":true, "sistema":true, "servicio":true,
	"aplicación":true, "filtración":true, "ataque":true, "vulnerabilidad":true,
	"anuncia":true, "lanza":true, "publica":true, "descubre":true,
	"desarrolla":true, "inteligencia":true, "artificial":true,
	"después":true, "también":true, "está":true, "están":true, "fue":true,
	"será":true, "puede":true, "sus":true, "ciberseguridad":true,
	"una":true, "este":true, "esta":true, "estos":true, "estas":true,
}

// Detect classifies text locally. Short or ambiguous headlines fall back to other.
func Detect(text string) string {
	words := wordRE.FindAllString(strings.ToLower(text), -1)
	if len(words) < 3 { return "other" }
	scores := map[string]int{"pt-BR":0, "en":0, "es":0}
	for _, word := range words {
		if ptWords[word] { scores["pt-BR"]++ }
		if enWords[word] { scores["en"]++ }
		if esWords[word] { scores["es"]++ }
	}
	bestLanguage, bestScore, secondScore := "other", 0, 0
	for _, language := range []string{"pt-BR", "en", "es"} {
		score := scores[language]
		if score > bestScore {
			secondScore = bestScore
			bestScore = score
			bestLanguage = language
		} else if score > secondScore {
			secondScore = score
		}
	}
	if bestScore < 2 || bestScore-secondScore < 2 { return "other" }
	return bestLanguage
}
