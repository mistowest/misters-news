package classifier

import (
	"sort"
	"strings"
)

type Analysis struct {
	Category string
	Tags     []string
	Priority string
	Score    int
}

var topicTerms = map[string][]string{
	"cybersecurity": {"cve", "vulnerability", "vulnerabilities", "vulnerabilidade", "security", "seguranca", "ransomware", "malware", "phishing", "exploit", "exploited", "zero-day", "zero day", "breach", "vazamento", "hacker", "hackers", "hacked", "cyber", "ciberseguranca", "botnet", "spyware", "trojan", "privilege escalation", "security advisory", "patch tuesday", "incident response", "remote code execution", "rce", "data leak", "data breach", "credential theft", "cyberattack", "cyber attack"},
	"ai": {"artificial intelligence", "inteligencia artificial", "machine learning", "deep learning", "llm", "large language model", "neural", "modelo de linguagem", "generative ai", "ia generativa", "hugging face", "inference", "inferencia", "transformer", "agentic", "ai model", "modelo de ia", "foundation model", "ai agent", "agente de ia"},
	"development": {"programming", "programacao", "developer", "desenvolvedor", "software engineering", "engenharia de software", "golang", "rust", "python", "javascript", "typescript", "api", "framework", "compiler", "compilador", "open source", "open-source", "dev community", "developer tools", "sdk", "web serial", "web development"},
	"infrastructure": {"cloud", "kubernetes", "docker", "container", "devops", "server", "servidor", "datacenter", "data center", "postgresql", "redis", "terraform", "cdn", "dns", "network", "infraestrutura", "observability", "observabilidade", "linux server", "virtualization", "virtualizacao", "cloud native", "managed lustre"},
	"linux": {"linux", "ubuntu", "debian", "fedora", "arch linux", "kernel", "gnu", "freebsd", "software livre", "distribution", "distribuicao", "wayland", "gnome", "kde", "nixos", "systemd"},
	"hardware": {"gpu", "cpu", "processor", "processador", "chip", "semiconductor", "semicondutor", "nvidia", "amd", "intel", "qualcomm", "memory", "memoria", "ssd", "hardware", "benchmark", "motherboard", "placa de video", "silicon", "silicio", "chromebook", "nova lake"},
	"geotechnology": {"gis", "geospatial", "geoespacial", "geographic information", "geoinformation", "geoprocessamento", "satellite imagery", "imagem de satelite", "remote sensing", "sensoriamento remoto", "earth observation", "observacao da terra", "qgis", "arcgis", "sentinel-2", "landsat", "cartography", "cartografia", "copernicus", "spatial data", "dados espaciais"},
	"science": {"research", "pesquisa", "scientific", "cientifico", "science", "ciencia", "quantum", "quantica", "physics", "fisica", "astronomy", "astronomia", "scientific paper", "paper científico"},
	"mobile": {"iphone", "ipad", "ios", "android", "smartphone", "mobile device", "celular", "telefone", "macos", "watchos", "app store", "google play", "one ui", "pixel phone"},
	"startups": {"startup", "startups", "venture capital", "funding round", "seed round", "series a", "series b", "investment round", "rodada de investimento", "unicórnio", "unicorn", "founder", "founders", "acquisition", "aquisição", "merger", "fusao"},
	"telecom": {"telecom", "telecommunications", "telecomunicações", "5g", "6g", "broadband", "banda larga", "fiber optic", "fibra optica", "mobile network", "operadora", "carrier", "spectrum auction", "leilão de espectro"},
	"privacy": {"privacy", "privacidade", "data protection", "proteção de dados", "gdpr", "lgpd", "surveillance", "vigilancia", "tracking", "rastreamento", "encryption", "criptografia", "digital rights", "direitos digitais", "personal data", "identity verification"},
	"data": {"data engineering", "engenharia de dados", "data lake", "data warehouse", "lakehouse", "analytics", "analítica", "big data", "database", "banco de dados", "sql", "nosql", "duckdb", "clickhouse", "mysql", "mongodb", "dbt", "managed lustre"},
	"gaming": {"video game", "videogame", "gaming", "games", "game developer", "game development", "game engine", "motor gráfico", "godot", "unity engine", "unreal engine", "steam", "playstation", "xbox", "nintendo", "pc gamer"},
	"space": {"space science", "space mission", "missão espacial", "spacecraft", "satellite", "satélite", "nasa", "esa", "rocket", "foguete", "orbit", "órbita", "launch vehicle"},
	"robotics": {"robot", "robotics", "robótica", "robotica", "autonomous systems", "sistemas autonomos", "industrial automation", "automação industrial", "drone", "drones", "ros", "robot operating system", "mechatronics", "mecatrônica"},
}

var securitySignals = []string{
	"cyberattack", "cyber attack", "hacked", "hackers", "hacker", "ransomware",
	"data breach", "data leak", "vazamento de dados", "ataque cibernético",
	"falha de segurança", "security flaw", "security vulnerability", "vulnerability",
	"vulnerabilities", "zero-day", "zero day", "actively exploited", "exploit",
	"exploited", "remote code execution", "rce", "credential theft", "flaw", "flaws", "java flaw", "critical flaw",
}

var activeExploitSignals = []string{
	"actively exploited", "exploited in the wild", "exploited in attacks",
	"being exploited", "attackers exploit", "attackers exploiting",
	"hackers exploit", "hackers exploiting", "exploração ativa",
	"explorada ativamente", "em exploração",
}

var incidentActionSignals = []string{
	"hacks", "hacked", "breach", "data breach", "data leak", "leaked",
	"vazamento", "invade", "invad", "attack", "attacks", "cyberattack",
	"cyber attack", "compromised", "exposed", "stolen",
}

var vulnerabilitySignals = []string{
	"vulnerability", "vulnerabilities", "vulnerability", "vulnerabilidade",
	"zero-day", "zero day", "cve-", "remote code execution", "rce",
	"security flaw", "falha de segurança", "security bug", "flaw", "flaws",
}

var highPrioritySignals = []string{
	"cve-", "vulnerability", "vulnerabilities", "vulnerabilidade",
	"security advisory", "alerta de segurança", "data breach", "data leak",
	"vazamento de dados", "exploited", "exploit", "outage", "indisponibilidade",
	"credential theft", "cyberattack", "cyber attack", "flaw", "flaws", "java flaw", "critical flaw",
}

func containsAny(text string, terms []string) bool {
	for _, term := range terms {
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func classifyPriority(text string) string {
	hasVulnerability := containsAny(text, vulnerabilitySignals)
	hasActiveExploit := containsAny(text, activeExploitSignals)
	hasRansomware := strings.Contains(text, "ransomware")
	hasIncidentAction := containsAny(text, incidentActionSignals)

	// Critical is reserved for concrete, high-impact incidents or vulnerabilities
	// with evidence of active exploitation. Merely discussing ransomware or policy
	// proposals about it is not enough.
	if (hasVulnerability && hasActiveExploit) ||
		(hasRansomware && hasIncidentAction) ||
		(strings.Contains(text, "zero-day") && hasIncidentAction) {
		return "critical"
	}
	if containsAny(text, highPrioritySignals) {
		return "high"
	}
	return "normal"
}

func Analyze(text, fallbackCategory string) Analysis {
	lower := strings.ToLower(text)
	scores := make(map[string]int)
	hits := make(map[string]int)

	for category, terms := range topicTerms {
		for _, term := range terms {
			if strings.Contains(lower, term) {
				scores[category] += 1
				hits[category]++
			}
		}
	}

	// Security incidents take precedence over broad terms such as "AI",
	// "GitLab", or "Docker" that may also appear in the same article.
	if containsAny(lower, securitySignals) {
		scores["cybersecurity"] += 4
		hits["cybersecurity"] += 4
	}

	categories := make([]string, 0, len(scores))
	for category := range scores {
		categories = append(categories, category)
	}
	sort.Strings(categories)

	best, bestScore := "general", 0
	for _, category := range categories {
		if scores[category] > bestScore {
			best, bestScore = category, scores[category]
		}
	}
	if bestScore == 0 && fallbackCategory != "" {
		best = fallbackCategory
	}

	tags := make([]string, 0)
	for category, score := range scores {
		if score > 0 && category != best {
			tags = append(tags, category)
		}
	}
	sort.Strings(tags)

	// Relevance measures topical evidence, not severity. This avoids assigning
	// almost every security headline a score of 98.
	score := 30 + hits[best]*9
	if score > 95 {
		score = 95
	}
	if bestScore == 0 {
		score = 30
	}

	return Analysis{
		Category: best,
		Tags:     tags,
		Priority: classifyPriority(lower),
		Score:    score,
	}
}
