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

// Category terms are deliberately specific: generic words such as "system",
// "data", "API", "security" and "agent" must not dominate classification.
var topicTerms = map[string][]string{
	"cybersecurity": {
		"cybersecurity", "cibersegurança", "ciberseguranca", "cyber attack", "cyberattack",
		"security platform", "security operations", "security advisory", "security bulletin",
		"vulnerability", "vulnerabilities", "vulnerabilidade", "vulnerabilidades",
		"cve-", "zero-day", "zero day", "ransomware", "malware", "phishing",
		"exploit", "exploited", "botnet", "spyware", "trojan", "credential theft",
		"data breach", "data leak", "vazamento de dados", "privilege escalation",
		"remote code execution", "incident response", "threat intelligence", "java flaw",
		"falha de segurança", "ataque cibernético", "ataque hacker", "critical flaw",
	},
	"ai": {
		"artificial intelligence", "inteligência artificial", "inteligencia artificial",
		"machine learning", "deep learning", "large language model", "llm",
		"generative ai", "ia generativa", "neural network", "rede neural",
		"foundation model", "ai model", "modelo de ia", "modelo de linguagem",
		"speech synthesis", "text-to-speech", "voice cloning", "video dubbing",
		"image generation", "computer vision", "inference", "hugging face",
		"transformer model", "physical ai", "auto-narration",
	},
	"development": {
		"software engineering", "engenharia de software", "programming", "programação",
		"developer", "desenvolvedor", "golang", "rust language", "python", "javascript",
		"typescript", "compiler", "compilador", "open source", "open-source",
		"developer tools", "software development", "web development", "sdk",
		"framework", "code editor", "code review", "git repository", "devops platforms",
	},
	"infrastructure": {
		"kubernetes", "docker", "container", "devops", "cloud infrastructure",
		"cloud computing", "server", "servidor", "datacenter", "data center",
		"postgresql", "redis", "terraform", "cdn", "dns", "network infrastructure",
		"infraestrutura", "observability", "observabilidade", "cloud native",
		"virtualization", "virtualização", "managed lustre",
	},
	"linux": {
		"linux", "ubuntu", "debian", "fedora", "arch linux", "freebsd", "kernel",
		"gnu", "software livre", "wayland", "gnome", "kde", "nixos", "systemd",
		"linux distribution", "distribuição linux",
	},
	"hardware": {
		"gpu", "cpu", "processor", "processador", "semiconductor", "semicondutor",
		"nvidia", "amd", "intel", "qualcomm", "memory chip", "ssd", "hardware",
		"motherboard", "placa de vídeo", "placa de video", "silicon", "silício",
		"chromebook", "nova lake", "graphics card", "placa gráfica",
	},
	"geotechnology": {
		"gis", "geospatial", "geoespacial", "geographic information", "geoinformation",
		"geoprocessamento", "satellite imagery", "imagem de satélite", "remote sensing",
		"sensoriamento remoto", "earth observation", "observação da terra", "qgis",
		"arcgis", "sentinel-2", "landsat", "cartography", "cartografia",
		"copernicus", "spatial data", "dados espaciais",
	},
	"science": {
		"scientific research", "scientific paper", "science", "ciência", "científico",
		"quantum computing", "computação quântica", "physics", "física", "astronomy",
		"astronomia", "research paper", "peer-reviewed",
	},
	"mobile": {
		"iphone", "ipad", "ios", "android", "smartphone", "mobile device", "celular",
		"mobile app", "aplicativo móvel", "macos", "watchos", "app store", "google play",
		"one ui", "pixel phone", "geofencing",
	},
	"startups": {
		"startup", "startups", "venture capital", "funding round", "seed round",
		"series a", "series b", "investment round", "rodada de investimento",
		"unicorn", "unicórnio", "founder", "founders", "acquisition", "aquisição",
		"merger", "fusão",
	},
	"telecom": {
		"telecom", "telecommunications", "telecomunicações", "5g", "6g",
		"broadband", "banda larga", "fiber optic", "fibra óptica", "mobile network",
		"operadora", "carrier", "spectrum auction", "leilão de espectro",
	},
	"privacy": {
		"privacy", "privacidade", "data protection", "proteção de dados", "gdpr",
		"lgpd", "surveillance", "vigilância", "tracking", "rastreamento",
		"encryption", "criptografia", "digital rights", "direitos digitais",
		"personal data", "identity verification",
	},
	"data": {
		"data engineering", "engenharia de dados", "data lake", "data warehouse",
		"lakehouse", "analytics", "analítica", "big data", "database", "banco de dados",
		"sql", "nosql", "duckdb", "clickhouse", "mysql", "mongodb", "dbt",
	},
	"gaming": {
		"video game", "videogame", "gaming", "gameplay", "game developer",
		"game development", "game engine", "motor gráfico", "godot", "unity engine",
		"unreal engine", "steam", "playstation", "xbox", "nintendo", "pc gamer",
		"rainbow six", "rainbow six siege", "esports", "e-sports",
	},
	"space": {
		"space science", "space mission", "missão espacial", "spacecraft",
		"satellite launch", "satélite", "nasa", "esa", "rocket", "foguete",
		"orbit", "órbita", "launch vehicle",
	},
	"robotics": {
		"robot", "robotics", "robótica", "robotica", "autonomous systems",
		"sistemas autônomos", "industrial automation", "automação industrial",
		"drone", "drones", "robot operating system", "mechatronics", "mecatrônica",
	},
}

var activeExploitSignals = []string{
	"actively exploited", "exploited in the wild", "exploited in attacks",
	"being exploited", "attackers exploit", "attackers exploiting",
	"hackers exploit", "hackers exploiting", "exploração ativa",
	"explorada ativamente", "em exploração",
}

var incidentActionSignals = []string{
	"hacks", "hacked", "breach", "data breach", "data leak", "leaked",
	"vazamento", "invade", "invaded", "attack", "attacks", "cyberattack",
	"cyber attack", "compromised", "exposed", "stolen",
}

var vulnerabilitySignals = []string{
	"vulnerability", "vulnerabilities", "vulnerabilidade", "vulnerabilidades",
	"zero-day", "zero day", "cve-", "remote code execution", "rce",
	"security flaw", "security bug", "falha de segurança", "critical flaw",
}

var highPrioritySignals = []string{
	"cve-", "vulnerability", "vulnerabilities", "vulnerabilidade",
	"security advisory", "security bulletin", "alerta de segurança",
	"data breach", "data leak", "vazamento de dados", "exploited", "exploit",
	"outage", "indisponibilidade", "credential theft", "cyberattack",
	"cyber attack", "remote code execution", "zero-day", "zero day",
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
				scores[category] += 3
				hits[category]++
			}
		}
	}

	// Strong incident/vulnerability evidence can override a publisher's broad
	// category. Generic mentions of "security" are intentionally insufficient.
	if containsAny(lower, topicTerms["cybersecurity"]) {
		scores["cybersecurity"] += 5
		hits["cybersecurity"]++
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

	// Relevance measures topical evidence, not incident severity.
	score := 30 + hits[best]*12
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
