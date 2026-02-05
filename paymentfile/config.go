package paymentfile

// Format represents a file format type
type Format string

const (
	FormatMT100   Format = "MT100"
	FormatROI     Format = "ROI"
	FormatROIBRCI Format = "ROIBRCI"
	FormatROABRCI Format = "ROABRCI"
	FormatCSV     Format = "CSV"
	FormatBFER    Format = "BFER"
	FormatTXT     Format = "TXT"
)

// LineEnding represents line ending type
type LineEnding string

const (
	LineEndingLF   LineEnding = "LF"
	LineEndingCRLF LineEnding = "CRLF"
)

// BankConfig holds bank-specific configuration
type BankConfig struct {
	BankCode      string
	Format        Format
	Extension     string
	LineEnding    LineEnding
	BankCodeValue string
	BankName      string
	InternalUser  string
	CurrencyCode  string
	CountryCode   string
}

// ConfigProvider provides bank configuration
type ConfigProvider struct {
	configs map[string]*BankConfig
}

// NewConfigProvider creates a new config provider with default configurations
func NewConfigProvider() *ConfigProvider {
	provider := &ConfigProvider{
		configs: make(map[string]*BankConfig),
	}
	provider.initDefaultConfigs()
	return provider
}

func (p *ConfigProvider) initDefaultConfigs() {
	// UGBI (Garanti Bank) - MT100 format
	p.configs["UGBIROBUXXX_RON"] = &BankConfig{
		BankCode:      "UGBI",
		Format:        FormatMT100,
		Extension:     "txt",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "348410007",
		InternalUser:  "17271",
	}
	p.configs["UGBIROBUXXX_EUR"] = &BankConfig{
		BankCode:      "UGBI",
		Format:        FormatMT100,
		Extension:     "txt",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "UGBIROBU",
		InternalUser:  "17271",
	}
	p.configs["UGBIROBUXXX_USD"] = &BankConfig{
		BankCode:      "UGBI",
		Format:        FormatMT100,
		Extension:     "txt",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "UGBIROBU",
		InternalUser:  "17271",
	}

	// BTRL (Banca Transilvania) - CSV format
	p.configs["BTRLRO22XXX_RON"] = &BankConfig{
		BankCode:     "BTRL",
		Format:       FormatCSV,
		Extension:    "csv",
		LineEnding:   LineEndingCRLF,
		BankCodeValue: "BTRL",
		CurrencyCode: "RON",
		CountryCode:  "RO",
	}
	p.configs["BTRLRO22XXX_EUR"] = &BankConfig{
		BankCode:     "BTRL",
		Format:       FormatCSV,
		Extension:    "csv",
		LineEnding:   LineEndingCRLF,
		BankCodeValue: "BTRLRO22",
		CurrencyCode: "EUR",
		CountryCode:  "RO",
	}
	p.configs["BTRLRO22XXX_USD"] = &BankConfig{
		BankCode:     "BTRL",
		Format:       FormatCSV,
		Extension:    "csv",
		LineEnding:   LineEndingCRLF,
		BankCodeValue: "BTRLRO22",
		CurrencyCode: "USD",
		CountryCode:  "RO",
	}

	// INGB (ING Bank) - CSV format
	p.configs["INGBROBUXXX_RON"] = &BankConfig{
		BankCode:   "INGB",
		Format:     FormatCSV,
		Extension:  "csv",
		LineEnding: LineEndingCRLF,
	}

	// BACX (Unicredit Bank) - ROI format
	p.configs["BACXROBUXXX_RON"] = &BankConfig{
		BankCode:      "BACX",
		Format:        FormatROI,
		Extension:     "roi",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "BACXROBU",
		BankName:      "UNICREDIT ROMANIA",
	}

	// RZBR (Raiffeisen Bank) - ROI format
	p.configs["RZBRROBUXXX_RON"] = &BankConfig{
		BankCode:      "RZBR",
		Format:        FormatROI,
		Extension:     "roi",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "RZBRROBU",
		BankName:      "RAIFFEISEN BANK",
	}

	// BRDE (BRD Societe Generale) - ROI format
	p.configs["BRDEROBUXXX_RON"] = &BankConfig{
		BankCode:      "BRDE",
		Format:        FormatROI,
		Extension:     "roi",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "",
		BankName:      "BRD SOCIETE GENERALE",
	}

	// MIND (BRCI) - ROI BRCI format
	p.configs["MINDROBUXXX_RON"] = &BankConfig{
		BankCode:      "MIND",
		Format:        FormatROIBRCI,
		Extension:     "ROI",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "MIND",
		BankName:      "BANCA ROMANA DE CREDITE SI INVESTITII",
		InternalUser:  "NETOPIA.Finance.Dept",
	}
	p.configs["MINDROBUXXX_EUR"] = &BankConfig{
		BankCode:      "MIND",
		Format:        FormatROABRCI,
		Extension:     "ROA",
		LineEnding:    LineEndingCRLF,
		BankCodeValue: "MIND",
		BankName:      "BANCA ROMANA DE CREDITE SI INVESTITII",
		InternalUser:  "NETOPIA.Finance.Dept",
	}

	// BFER (Techventures Bank) - BFER format
	p.configs["BFERROBUXXX_RON"] = &BankConfig{
		BankCode:   "BFER",
		Format:     FormatBFER,
		Extension:  "txt",
		LineEnding: LineEndingLF,
	}
	p.configs["BFERROBUXXX_EUR"] = &BankConfig{
		BankCode:   "BFER",
		Format:     FormatBFER,
		Extension:  "txt",
		LineEnding: LineEndingLF,
	}
	p.configs["BFERROBUXXX_USD"] = &BankConfig{
		BankCode:   "BFER",
		Format:     FormatBFER,
		Extension:  "txt",
		LineEnding: LineEndingLF,
	}
}

// GetConfig returns the configuration for a specific bank Swift Code and currency
func (p *ConfigProvider) GetConfig(bankSwiftCode, currency string) *BankConfig {
	key := bankSwiftCode + "_" + currency
	return p.configs[key]
}
