package season

// Nations: riders' nationality codes (IOC-style; the WorldDB mod spells a
// few differently) and how the game names them and their champions.

type nation struct{ name, adj string }

var nationAliases = map[string]string{"SWI": "SUI", "SWD": "SWE", "CHI": "CHL", "SAR": "RSA", "SER": "SRB"}

var nations = map[string]nation{
	"ITA": {"Italy", "Italian"}, "FRA": {"France", "French"}, "BEL": {"Belgium", "Belgian"},
	"ESP": {"Spain", "Spanish"}, "NED": {"Netherlands", "Dutch"}, "GBR": {"Great Britain", "British"},
	"GER": {"Germany", "German"}, "AUS": {"Australia", "Australian"}, "NOR": {"Norway", "Norwegian"},
	"DEN": {"Denmark", "Danish"}, "USA": {"United States", "American"}, "COL": {"Colombia", "Colombian"},
	"NZL": {"New Zealand", "New Zealand"}, "SUI": {"Switzerland", "Swiss"}, "SLO": {"Slovenia", "Slovenian"},
	"AUT": {"Austria", "Austrian"}, "CZE": {"Czechia", "Czech"}, "IRL": {"Ireland", "Irish"},
	"POL": {"Poland", "Polish"}, "POR": {"Portugal", "Portuguese"}, "LUX": {"Luxembourg", "Luxembourg"},
	"CAN": {"Canada", "Canadian"}, "HUN": {"Hungary", "Hungarian"}, "ERI": {"Eritrea", "Eritrean"},
	"ECU": {"Ecuador", "Ecuadorian"}, "RUS": {"Russia", "Russian"}, "KAZ": {"Kazakhstan", "Kazakh"},
	"ISR": {"Israel", "Israeli"}, "SVK": {"Slovakia", "Slovak"}, "PAN": {"Panama", "Panamanian"},
	"LAT": {"Latvia", "Latvian"}, "VEN": {"Venezuela", "Venezuelan"}, "UZB": {"Uzbekistan", "Uzbek"},
	"URU": {"Uruguay", "Uruguayan"}, "SRB": {"Serbia", "Serbian"}, "RSA": {"South Africa", "South African"},
	"MLT": {"Malta", "Maltese"}, "MEX": {"Mexico", "Mexican"}, "JPN": {"Japan", "Japanese"},
	"SWE": {"Sweden", "Swedish"}, "LTU": {"Lithuania", "Lithuanian"}, "EST": {"Estonia", "Estonian"},
	"CRO": {"Croatia", "Croatian"}, "CHN": {"China", "Chinese"}, "CHL": {"Chile", "Chilean"},
	"ARG": {"Argentina", "Argentinian"}, "GRE": {"Greece", "Greek"}, "MNG": {"Mongolia", "Mongolian"},
	"TWN": {"Chinese Taipei", "Taiwanese"}, "GTM": {"Guatemala", "Guatemalan"}, "MUS": {"Mauritius", "Mauritian"},
	"MON": {"Monaco", "Monegasque"}, "UKR": {"Ukraine", "Ukrainian"}, "FIN": {"Finland", "Finnish"},
	"ROU": {"Romania", "Romanian"}, "BRA": {"Brazil", "Brazilian"}, "CRC": {"Costa Rica", "Costa Rican"},
}

// nationOf is a nationality code as the game uses it ("" stays "").
func nationOf(code string) string {
	if a, ok := nationAliases[code]; ok {
		return a
	}
	return code
}

// NationName is a nation's name (its code if the game doesn't know it).
func NationName(code string) string {
	if n, ok := nations[nationOf(code)]; ok {
		return n.name
	}
	return code
}

// nationAdj is a nation's adjective ("Belgian"; the name if unknown).
func nationAdj(code string) string {
	if n, ok := nations[nationOf(code)]; ok {
		return n.adj
	}
	return NationName(code)
}
