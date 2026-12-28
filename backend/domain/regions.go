package domain

// RegionQuery defines a localized YouTube search target for one ISO-3166-1 alpha-2 country.
type RegionQuery struct {
	RegionCode string
	Continent  string
	Language   string
	Query      string
}

// GlobalAnimeRegions covers 60+ major anime markets across all 6 inhabited continents.
// Round-robin rotation ensures every continent and language is continuously swept at $0 cost.
var GlobalAnimeRegions = []RegionQuery{
	// Southeast Asia
	{"ID", "ASIA", "id", "anime resmi episode penuh subtitle indonesia"},
	{"MY", "ASIA", "ms", "anime rasmi episod penuh sarikata melayu"},
	{"SG", "ASIA", "en", "official anime full episode english sub"},
	{"PH", "ASIA", "en", "official anime full episode free tagalog english"},
	{"TH", "ASIA", "th", "อนิเมะ ถูกลิขสิทธิ์ ตอนที่ 1"},
	{"VN", "ASIA", "vi", "anime bản quyền tập 1 vietsub"},
	{"KH", "ASIA", "en", "official anime full episode english sub"},
	{"MM", "ASIA", "en", "official anime full episode english sub"},
	{"LA", "ASIA", "th", "อนิเมะ ถูกลิขสิทธิ์ เต็มเรื่อง"},

	// South Asia
	{"IN", "ASIA", "en", "official anime full episode free hindi english"},
	{"PK", "ASIA", "en", "official anime full episode english sub"},
	{"BD", "ASIA", "en", "official anime full episode english sub"},
	{"LK", "ASIA", "en", "official anime full episode english sub"},
	{"NP", "ASIA", "en", "official anime full episode english sub"},

	// East Asia
	{"JP", "ASIA", "ja", "アニメ 公式 全話 無料配信"},
	{"KR", "ASIA", "ko", "애니 공식 전편 무료"},
	{"TW", "ASIA", "zh-Hant", "動畫 官方 全集 免費"},
	{"HK", "ASIA", "zh-Hant", "動畫 官方 全集 免費"},
	{"MO", "ASIA", "zh-Hant", "動畫 官方 全集 免費"},
	{"CN", "ASIA", "zh-Hans", "国漫 官方 完整版 免费"},

	// North America & Oceania
	{"US", "NA", "en", "official anime full episode english sub"},
	{"CA", "NA", "en", "official anime full episode english sub"},
	{"AU", "OCEANIA", "en", "official anime full episode english sub"},
	{"NZ", "OCEANIA", "en", "official anime full episode english sub"},

	// Europe
	{"GB", "EU", "en", "official anime full episode english sub"},
	{"IE", "EU", "en", "official anime full episode english sub"},
	{"FR", "EU", "fr", "anime officiel episode complet vostfr"},
	{"DE", "EU", "de", "anime offiziell ganze folge deutsch"},
	{"AT", "EU", "de", "anime offiziell ganze folge deutsch"},
	{"CH", "EU", "de", "anime offiziell ganze folge deutsch"},
	{"IT", "EU", "it", "anime ufficiale episodio completo ita"},
	{"ES", "EU", "es", "anime oficial capitulo completo español"},
	{"PT", "EU", "pt", "anime oficial episódio completo legendado"},
	{"NL", "EU", "en", "official anime full episode english sub"},
	{"BE", "EU", "fr", "anime officiel episode complet vostfr"},
	{"PL", "EU", "pl", "anime oficjalny cały odcinek"},
	{"SE", "EU", "en", "official anime full episode english sub"},
	{"NO", "EU", "en", "official anime full episode english sub"},
	{"DK", "EU", "en", "official anime full episode english sub"},
	{"FI", "EU", "en", "official anime full episode english sub"},
	{"CZ", "EU", "en", "official anime full episode english sub"},
	{"RO", "EU", "en", "official anime full episode english sub"},
	{"HU", "EU", "en", "official anime full episode english sub"},
	{"GR", "EU", "en", "official anime full episode english sub"},
	{"TR", "EU", "tr", "anime resmi tam bölüm türkçe altyazılı"},

	// Latin America
	{"BR", "LATAM", "pt", "anime oficial episódio completo dublado legendado"},
	{"MX", "LATAM", "es", "anime oficial capitulo completo español"},
	{"AR", "LATAM", "es", "anime oficial capitulo completo español"},
	{"CL", "LATAM", "es", "anime oficial capitulo completo español"},
	{"CO", "LATAM", "es", "anime oficial capitulo completo español"},
	{"PE", "LATAM", "es", "anime oficial capitulo completo español"},
	{"EC", "LATAM", "es", "anime oficial capitulo completo español"},
	{"UY", "LATAM", "es", "anime oficial capitulo completo español"},

	// Middle East & Africa
	{"SA", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"AE", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"EG", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"MA", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"DZ", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"QA", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"KW", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"JO", "MENA", "ar", "انمي رسمي حلقة كاملة مترجم"},
	{"ZA", "AFRICA", "en", "official anime full episode english sub"},
	{"NG", "AFRICA", "en", "official anime full episode english sub"},
	{"KE", "AFRICA", "en", "official anime full episode english sub"},
}

// SelectRegionBatch picks a deterministic round-robin slice of regions for the given day index.
func SelectRegionBatch(dayIndex, batchSize int) []RegionQuery {
	total := len(GlobalAnimeRegions)
	if total == 0 || batchSize <= 0 {
		return nil
	}
	if batchSize >= total {
		out := make([]RegionQuery, total)
		copy(out, GlobalAnimeRegions)
		return out
	}
	if dayIndex < 0 {
		dayIndex = -dayIndex
	}
	start := (dayIndex * batchSize) % total
	out := make([]RegionQuery, 0, batchSize)
	for i := 0; i < batchSize; i++ {
		out = append(out, GlobalAnimeRegions[(start+i)%total])
	}
	return out
}
