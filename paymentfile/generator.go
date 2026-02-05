package paymentfile

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Generator generates payment files from JSON input
type Generator struct {
	configProvider *ConfigProvider
}

// NewGenerator creates a new file generator
func NewGenerator() *Generator {
	return &Generator{
		configProvider: NewConfigProvider(),
	}
}

// GenerateFromJSON generates a file from JSON input
func (g *Generator) GenerateFromJSON(jsonData []byte) (*Result, error) {
	var req Request
	if err := json.Unmarshal(jsonData, &req); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	return g.Generate(&req)
}

// Generate generates a file from a Request
func (g *Generator) Generate(req *Request) (*Result, error) {
	// Validate request
	if err := g.validateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get or create bank configuration
	config := g.getBankConfig(req)

	// Convert transactions to internal format
	transactions, err := g.convertTransactions(req.Transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to convert transactions: %w", err)
	}

	// Get formatter
	formatter := g.getFormatter(config.Format)
	if formatter == nil {
		return nil, fmt.Errorf("unsupported format: %s", config.Format)
	}

	// Validate with formatter
	if err := formatter.Validate(req, config); err != nil {
		return nil, fmt.Errorf("formatter validation failed: %w", err)
	}

	// Generate file content lines
	lines, err := formatter.Format(req, config, transactions)
	if err != nil {
		return nil, fmt.Errorf("failed to format file: %w", err)
	}

	// Generate file name
	fileName := g.generateFileName(req, config)

	// Convert lines to bytes with proper line endings
	content := g.linesToBytes(lines, config.LineEnding)

	return &Result{
		Content:     content,
		FileName:    fileName,
		Extension:   config.Extension,
		LineEnding:  string(config.LineEnding),
		Format:      string(config.Format),
		Size:        len(content),
		RecordCount: len(transactions),
	}, nil
}

func (g *Generator) validateRequest(req *Request) error {
	if req.BankOwner.SwiftCode == "" {
		return fmt.Errorf("bank Swift code is required")
	}
	if req.BankOwner.Currency == "" {
		return fmt.Errorf("currency is required")
	}
	if req.BankOwner.AccountIBAN == "" {
		return fmt.Errorf("bank account IBAN is required")
	}
	if len(req.Transactions) == 0 {
		return fmt.Errorf("at least one transaction is required")
	}
	return nil
}

func (g *Generator) getBankConfig(req *Request) *BankConfig {
	// If format is explicitly set, use it
	if req.BankOwner.Format != "" {
		return &BankConfig{
			Format:     Format(req.BankOwner.Format),
			Extension:  g.getExtension(req.BankOwner.Extension, req.BankOwner.Format),
			LineEnding: g.getLineEnding(req.BankOwner.LineEnding),
			BankCode:   g.getBankCode(req),
			BankCodeValue: req.BankOwner.BankCodeValue,
			BankName:    req.BankOwner.BankName,
			InternalUser: req.BankOwner.InternalUser,
		}
	}

	// Otherwise, get config from provider
	config := g.configProvider.GetConfig(req.BankOwner.SwiftCode, req.BankOwner.Currency)
	if config == nil {
		// Default to TXT format
		return &BankConfig{
			Format:     FormatTXT,
			Extension:  "txt",
			LineEnding: LineEndingCRLF,
			BankCode:   g.getBankCode(req),
		}
	}

	// Override with request values if provided
	if req.BankOwner.BankCodeValue != "" {
		config.BankCodeValue = req.BankOwner.BankCodeValue
	}
	if req.BankOwner.BankName != "" {
		config.BankName = req.BankOwner.BankName
	}
	if req.BankOwner.InternalUser != "" {
		config.InternalUser = req.BankOwner.InternalUser
	}
	if req.BankOwner.Extension != "" {
		config.Extension = req.BankOwner.Extension
	}
	if req.BankOwner.LineEnding != "" {
		config.LineEnding = g.getLineEnding(req.BankOwner.LineEnding)
	}

	return config
}

func (g *Generator) getBankCode(req *Request) string {
	if req.BankOwner.BankCode != "" {
		return req.BankOwner.BankCode
	}
	// Extract from Swift code (first 4 chars after country code)
	swift := req.BankOwner.SwiftCode
	if len(swift) >= 8 {
		return swift[4:8]
	}
	return swift
}

func (g *Generator) getExtension(override, format string) string {
	if override != "" {
		return override
	}
	// Default extensions
	switch format {
	case "MT100", "ROI":
		return "txt"
	case "ROIBRCI":
		return "ROI"
	case "ROABRCI":
		return "ROA"
	case "CSV":
		return "csv"
	case "BFER":
		return "txt"
	default:
		return "txt"
	}
}

func (g *Generator) getLineEnding(override string) LineEnding {
	if override == "LF" {
		return LineEndingLF
	}
	return LineEndingCRLF
}

func (g *Generator) getFormatter(format Format) Formatter {
	switch format {
	case FormatMT100:
		return &MT100Formatter{}
	case FormatROI:
		return &ROIFormatter{}
	case FormatROIBRCI:
		return &ROIBRCIFormatter{}
	case FormatROABRCI:
		return &ROABRCIFormatter{}
	case FormatCSV:
		return &CSVFormatter{}
	case FormatBFER:
		return &BFERFormatter{}
	case FormatTXT:
		return &TXTFormatter{}
	default:
		return &TXTFormatter{}
	}
}

func (g *Generator) convertTransactions(transactions []Transaction) ([]TransactionInternal, error) {
	result := make([]TransactionInternal, len(transactions))
	for i, txn := range transactions {
		internal := TransactionInternal{
			ID:          txn.ID,
			BatchID:     txn.BatchID,
			RefType:     txn.RefType,
			RefID:       txn.RefID,
			Amount:      txn.Amount,
			Fee:         txn.Fee,
			Refund:      txn.Refund,
			Currency:    txn.Currency,
			Status:      txn.Status,
			BchdhCount:  txn.BchdhCount,
			Flags:       txn.Flags,
		}

		// Parse dates
		if txn.PayDatetime != "" {
			payDate, err := time.Parse(time.RFC3339, txn.PayDatetime)
			if err != nil {
				// Try other formats
				payDate, err = time.Parse("2006-01-02T15:04:05", txn.PayDatetime)
				if err != nil {
					payDate, _ = time.Parse("2006-01-02", txn.PayDatetime)
				}
			}
			internal.PayDatetime = &payDate
		}

		if txn.RegDatetime != "" {
			regDate, err := time.Parse(time.RFC3339, txn.RegDatetime)
			if err != nil {
				regDate, _ = time.Parse("2006-01-02", txn.RegDatetime)
			}
			internal.RegDatetime = regDate
		} else {
			internal.RegDatetime = time.Now()
		}

		// Set pointers for optional fields
		if txn.DestIBAN != "" {
			internal.DestIBAN = &txn.DestIBAN
		}
		if txn.DestName != "" {
			internal.DestName = &txn.DestName
		}
		if txn.DestDesc != "" {
			internal.DestDesc = &txn.DestDesc
		}
		if txn.SenderDesc != "" {
			internal.SenderDesc = &txn.SenderDesc
		}
		if txn.CmpCode != "" {
			internal.CmpCode = &txn.CmpCode
		}

		result[i] = internal
	}
	return result, nil
}

func (g *Generator) generateFileName(req *Request, config *BankConfig) string {
	if req.BankOwner.FileName != "" {
		return req.BankOwner.FileName
	}

	date := time.Now().Format("20060102")
	bankCode := g.getBankCode(req)

	// ROI BRCI and ROA BRCI formats use different filename structure
	if config.Format == FormatROIBRCI || config.Format == FormatROABRCI {
		return fmt.Sprintf("NFS01%s%s", bankCode, date)
	}

	// Standard format: NFS-{bankCode}-{currency}-{date}
	return fmt.Sprintf("NFS-%s-%s-%s", bankCode, req.BankOwner.Currency, date)
}

func (g *Generator) linesToBytes(lines []string, lineEnding LineEnding) []byte {
	var ending string
	switch lineEnding {
	case LineEndingLF:
		ending = "\n"
	case LineEndingCRLF:
		ending = "\r\n"
	default:
		ending = "\r\n"
	}

	var builder strings.Builder
	for i, line := range lines {
		builder.WriteString(line)
		if i < len(lines)-1 {
			builder.WriteString(ending)
		}
	}
	return []byte(builder.String())
}
