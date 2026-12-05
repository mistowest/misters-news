package classifier

import (
 "sort"
 "strings"
)

type Analysis struct { Category string; Tags []string; Priority string; Score int }

var topicTerms = map[string][]string{
 "cybersecurity":{"cve","vulnerability","vulnerabilidade","security","seguranca","ransomware","malware","phishing","exploit","zero-day","zero day","breach","vazamento","hacker","cyber","ciberseguranca","botnet","spyware","trojan","privilege escalation","security advisory","patch Tuesday","incident response"},
 "ai":{"artificial intelligence","inteligencia artificial","machine learning","deep learning","llm","large language model","neural","modelo de linguagem","generative ai","ia generativa","openai","hugging face","inference","inferencia","transformer","agentic","ai model","modelo de ia","arxiv","foundation model"},
 "development":{"github","gitlab","programming","programacao","developer","desenvolvedor","software engineering","engenharia de software","golang","rust","python","javascript","typescript","api","framework","compiler","compilador","database","banco de dados","open source","open-source","dev community","developer tools","sdk"},
 "infrastructure":{"cloud","kubernetes","docker","container","devops","server","servidor","datacenter","data center","postgresql","redis","terraform","cdn","dns","network","infraestrutura","observability","observabilidade","linux server","virtualization","virtualizacao","cloud native"},
 "linux":{"linux","ubuntu","debian","fedora","arch linux","kernel","gnu","freebsd","open source","open-source","software livre","distribution","distribuicao","wayland","gnome","kde","nixos","systemd"},
 "hardware":{"gpu","cpu","processor","processador","chip","semiconductor","semicondutor","nvidia","amd","intel","qualcomm","memory","memoria","ssd","hardware","benchmark","motherboard","placa de video","silicon","silicio"},
 "geotechnology":{"gis","geospatial","geoespacial","geographic information","geoinformation","geoprocessamento","satellite imagery","imagem de satelite","remote sensing","sensoriamento remoto","earth observation","observacao da terra","qgis","arcgis","sentinel-2","landsat","cartography","cartografia","copernicus","spatial data","dados espaciais"},
 "science":{"research","pesquisa","scientific","cientifico","science","ciencia","quantum","quantica","robotics","robotica","physics","fisica","astronomy","astronomia","engineering","engenharia","scientific paper","paper científico"},
 "mobile":{"iphone","ipad","ios","android","smartphone","mobile device","celular","telefone","macos","watchos","app store","google play","one ui","pixel phone"},
 "startups":{"startup","startups","venture capital","funding round","seed round","series a","series b","investment round","rodada de investimento","unicórnio","unicorn","founder","founders","acquisition","aquisição","merger","fusao"},
 "telecom":{"telecom","telecommunications","telecomunicações","5g","6g","broadband","banda larga","fiber optic","fibra optica","mobile network","operadora","carrier","spectrum auction","leilão de espectro"},
 "privacy":{"privacy","privacidade","data protection","proteção de dados","gdpr","lgpd","surveillance","vigilancia","tracking","rastreamento","encryption","criptografia","digital rights","direitos digitais","personal data"},
 "data":{"data engineering","engenharia de dados","data lake","data warehouse","lakehouse","analytics","analítica","big data","database","banco de dados","sql","nosql","duckdb","clickhouse","postgresql","mysql","mongodb","dbt"},
 "gaming":{"video game","videogame","gaming","games","game developer","game development","game engine","motor gráfico","godot","unity engine","unreal engine","steam","playstation","xbox","nintendo","pc gamer"},
 "space":{"space science","space mission","missão espacial","spacecraft","satellite","satélite","nasa","esa","rocket","foguete","orbit","órbita","astronomy","astronomia","launch vehicle"},
 "robotics":{"robot","robotics","robótica","robotica","autonomous systems","sistemas autonomos","industrial automation","automação industrial","drone","drones","ros","robot operating system","mechatronics","mecatrônica"},
}
var criticalTerms=[]string{"zero-day","zero day","actively exploited","exploração ativa","ransomware","data breach","vazamento de dados","critical vulnerability","vulnerabilidade crítica","remote code execution","execução remota de código"}
var highTerms=[]string{"cve-","vulnerability","vulnerabilidade","security advisory","alerta de segurança","breach","exploit","outage","indisponibilidade","actively exploited"}

func Analyze(text,fallbackCategory string) Analysis {
 lower:=strings.ToLower(text); scores:=map[string]int{}; best,bestScore:="general",0
 for category,terms:=range topicTerms { for _,term:=range terms { if strings.Contains(lower,term) { scores[category]++ } }; if scores[category]>bestScore { best,bestScore=category,scores[category] } }
 if bestScore==0&&fallbackCategory!="" { best=fallbackCategory }
 tags:=[]string{}; for category,score:=range scores { if score>0&&category!=best { tags=append(tags,category) } }; sort.Strings(tags)
 priority,score:="normal",35+bestScore*8
 for _,term:=range criticalTerms { if strings.Contains(lower,term) { priority,score="critical",98; break } }
 if priority!="critical" { for _,term:=range highTerms { if strings.Contains(lower,term) { priority="high"; if score<75 { score=75 }; break } } }
 if score>100 { score=100 }
 return Analysis{Category:best,Tags:tags,Priority:priority,Score:score}
}
