package paymentfile

import "time"

// Request represents the JSON input for file generation
type Request struct {
	BankOwner    BankOwner     `json:"bankOwner"`
	Transactions []Transaction `json:"transactions"`
}

// BankOwner contains bank and account information
type BankOwner struct {
	SwiftCode      string `json:"swiftCode"`      // e.g., "UGBIROBUXXX"
	Currency       string `json:"currency"`       // e.g., "RON", "EUR", "USD"
	AccountIBAN    string `json:"accountIBAN"`    // Full IBAN
	Account        string `json:"account"`        // Short account code (optional)
	LegalName      string `json:"legalName"`      // Bank legal name (optional)
	BankCode       string `json:"bankCode"`       // Bank code (optional, auto-detected)
	BankCodeValue  string `json:"bankCodeValue"`  // Bank code value for MT100 (optional)
	BankName       string `json:"bankName"`       // Bank name (optional)
	InternalUser   string `json:"internalUser"`   // Internal user for MT100 (optional)
	Format         string `json:"format"`         // Format override: "MT100", "CSV", "BFER", etc. (optional)
	Extension      string `json:"extension"`       // File extension override (optional)
	LineEnding     string `json:"lineEnding"`     // "LF" or "CRLF" (optional, default: CRLF)
	FileName       string `json:"fileName"`       // Custom file name (optional)
}

// Transaction represents a single payment transaction
type Transaction struct {
	ID          uint64     `json:"id"`
	BatchID     uint64     `json:"batchID"`
	RefType     uint64     `json:"refType,omitempty"`
	RefID       uint64     `json:"refID,omitempty"`
	Amount      float64    `json:"amount"`
	Fee         float64    `json:"fee,omitempty"`
	Refund      float64    `json:"refund,omitempty"`
	Currency    string     `json:"currency"`
	DestIBAN    string     `json:"destIBAN,omitempty"`
	DestName    string     `json:"destName,omitempty"`
	DestDesc    string     `json:"destDesc,omitempty"`
	SenderDesc  string     `json:"senderDesc,omitempty"`
	Status      uint64     `json:"status,omitempty"`
	PayDatetime string     `json:"payDatetime,omitempty"` // ISO 8601 format: "2006-01-02T15:04:05Z"
	BchdhCount  uint64     `json:"bchdhCount,omitempty"`
	RegDatetime string     `json:"regDatetime,omitempty"` // ISO 8601 format
	Flags       uint64     `json:"flags,omitempty"`
	CmpCode     string     `json:"cmpCode,omitempty"` // Company registration code (CUI)
}

// Result contains the generated file content and metadata
type Result struct {
	Content    []byte `json:"-"`              // File content (not in JSON output)
	FileName   string `json:"fileName"`       // Generated file name
	Extension  string `json:"extension"`      // File extension
	LineEnding string `json:"lineEnding"`      // Line ending used
	Format     string `json:"format"`         // Format identifier
	Size       int    `json:"size"`           // File size in bytes
	RecordCount int   `json:"recordCount"`    // Number of transactions
}

// TransactionInternal is the internal representation with parsed dates
type TransactionInternal struct {
	ID          uint64
	BatchID     uint64
	RefType     uint64
	RefID       uint64
	Amount      float64
	Fee         float64
	Refund      float64
	Currency    string
	DestIBAN    *string
	DestName    *string
	DestDesc    *string
	SenderDesc  *string
	Status      uint64
	PayDatetime *time.Time
	BchdhCount  uint64
	RegDatetime time.Time
	Flags       uint64
	CmpCode     *string
}
