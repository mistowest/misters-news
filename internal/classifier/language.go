package classifier

import (
	"regexp"
	"strings"
)

var wordRE = regexp.MustCompile(`[\p{L}]+`)

var ptWords = map[string]bool{
	"de":true,"da":true,"do":true,"das":true,"dos":true,"em":true,"um":true,"uma":true,"para":true,"com":true,"por":true,"que":true,"não":true,"mais":true,"como":true,"sobre":true,"entre":true,"novo":true,"nova":true,"tecnologia":true,"empresa":true,"governo":true,"segurança":true,"inteligência":true,"lança":true,"anuncia":true,"brasil":true,"usuários":true,"dados":true,"desenvolvimento":true,"ferramenta":true,"sistema":true,"serviço":true,"aplicativo":true,"vazamento":true,"ataque":true,"pesquisa":true,"agora":true,"pode":true,"após":true,"durante":true,"também":true,"uma":true,"seus":true,"suas":true,"foi":true,"será":true,"está":true,"estão":true,"novo":true,"nova":true,"lançou":true,"descoberta":true,
}
var enWords = map[string]bool{
	"the":true,"and":true,"for":true,"with":true,"from":true,"this":true,"that":true,"are":true,"was":true,"will":true,"new":true,"how":true,"why":true,"what":true,"technology":true,"company":true,"security":true,"research":true,"announces":true,"launches":true,"users":true,"data":true,"software":true,"update":true,"report":true,"after":true,"about":true,"into":true,"its":true,"their":true,"has":true,"have":true,"could":true,"using":true,"ai":true,"open":true,"source":true,"vulnerability":true,"hackers":true,"breach":true,"is":true,"are":true,"was":true,"were":true,"will":true,"new":true,"company":true,"announced":true,"launches":true,"releases":true,"researchers":true,"found":true,
}
var esWords = map[string]bool{
	"el":true,"la":true,"los":true,"las":true,"del":true,"una":true,"uno":true,"un":true,"y":true,"o":true,"en":true,"con":true,"por":true,"para":true,"que":true,"como":true,"sobre":true,"entre":true,"desde":true,"hasta":true,"pero":true,"más":true,"nueva":true,"nuevo":true,"empresa":true,"seguridad":true,"tecnología":true,"investigación":true,"usuarios":true,"datos":true,"software":true,"herramienta":true,"sistema":true,"servicio":true,"aplicación":true,"filtración":true,"ataque":true,"vulnerabilidad":true,"anuncia":true,"lanza":true,"publica":true,"descubre":true,"desarrolla":true,"inteligencia":true,"artificial":true,"después":true,"también":true,"está":true,"están":true,"fue":true,"será":true,"puede":true,"sus":true,"del":true,"ciberseguridad":true,
}

// Detect classifies text locally. Short or ambiguous headlines fall back to other.
func Detect(text string) string {
	words := wordRE.FindAllString(strings.ToLower(text), -1)
	pt, en, es := 0, 0, 0
	for _, w := range words {
		if ptWords[w] { pt++ }
		if enWords[w] { en++ }
		if esWords[w] { es++ }
	}
	if len(words) < 3 { return "other" }
	best, language := 0, "other"
	for _, candidate := range []struct{score int; lang string}{{pt,"pt-BR"},{en,"en"},{es,"es"}} {
		if candidate.score > best { best, language = candidate.score, candidate.lang }
	}
	// Require multiple independent lexical signals to avoid routing ambiguous titles.
	if best < 2 { return "other" }
	for _, candidate := range []struct{score int; lang string}{{pt,"pt-BR"},{en,"en"},{es,"es"}} {
		if candidate.lang != language && candidate.score >= best-1 { return "other" }
	}
	return language
}
