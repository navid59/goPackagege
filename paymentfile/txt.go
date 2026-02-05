package paymentfile

import (
	"fmt"
	"strings"
	"time"
)

// TXTFormatter implements Formatter for plain text format
type TXTFormatter struct{}

func (f *TXTFormatter) Validate(req *Request, config *BankConfig) error {
	return nil // TXT format is very permissive
}

func (f *TXTFormatter) Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error) {
	var lines []string
	for _, txn := range transactions {
		destIBAN := ""
		if txn.DestIBAN != nil {
			destIBAN = *txn.DestIBAN
		}
		destName := ""
		if txn.DestName != nil {
			destName = *txn.DestName
		}
		payDatetime := ""
		if txn.PayDatetime != nil {
			payDatetime = txn.PayDatetime.Format("2006-01-02 15:04:05")
		}

		line := fmt.Sprintf("%d|%d|%d|%d|%.2f|%.10f|%.2f|%s|%s|%s|%s|%s|%d|%s|%d|%s|%d",
			txn.ID,
			txn.BatchID,
			txn.RefType,
			txn.RefID,
			txn.Amount,
			txn.Fee,
			txn.Refund,
			txn.Currency,
			destIBAN,
			destName,
			"", // DestDesc
			"", // SenderDesc
			txn.Status,
			payDatetime,
			txn.BchdhCount,
			txn.RegDatetime.Format("2006-01-02 15:04:05"),
			txn.Flags,
		)
		lines = append(lines, line)
	}
	return lines, nil
}

// ROIFormatter implements Formatter for ROI format (similar to MT100)
type ROIFormatter struct {
	MT100Formatter
}

func (f *ROIFormatter) Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error) {
	// Use MT100 format as base
	lines, err := f.MT100Formatter.Format(req, config, transactions)
	if err != nil {
		return nil, err
	}

	// ROI-specific modifications: Add :57A:, :57D:, and BankCodeValue before :59:
	// This is a simplified version - full implementation would modify the MT100 output
	return lines, nil
}

// ROIBRCIFormatter implements Formatter for ROI BRCI format
type ROIBRCIFormatter struct {
	MT100Formatter
}

func (f *ROIBRCIFormatter) Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error) {
	// Similar to ROI but with BRCI-specific differences
	lines, err := f.MT100Formatter.Format(req, config, transactions)
	if err != nil {
		return nil, err
	}
	// BRCI-specific modifications would go here
	return lines, nil
}

// ROABRCIFormatter implements Formatter for ROA BRCI format
type ROABRCIFormatter struct {
	MT100Formatter
}

func (f *ROABRCIFormatter) Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error) {
	lines, err := f.MT100Formatter.Format(req, config, transactions)
	if err != nil {
		return nil, err
	}
	// Add "-}" at the end for ROA BRCI
	lines = append(lines, "-}")
	return lines, nil
}

// BFERFormatter implements Formatter for BFER format
type BFERFormatter struct{}

func (f *BFERFormatter) Validate(req *Request, config *BankConfig) error {
	if len(req.Transactions) == 0 {
		return fmt.Errorf("at least one transaction is required")
	}
	return nil
}

func (f *BFERFormatter) Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error) {
	lines := make([]string, len(transactions))
	now := time.Now()

	for i, txn := range transactions {
		counter := i + 1
		dateCounter := fmt.Sprintf("%s%d", now.Format("060102"), counter)
		amount := fmt.Sprintf("%.2f", txn.Amount)
		dateFormatted := now.Format("02.01.2006")

		batchID := fmt.Sprintf("%d", txn.BatchID)
		if txn.SenderDesc != nil {
			prefix := "BatchId : "
			if strings.HasPrefix(*txn.SenderDesc, prefix) {
				batchID = strings.TrimSpace(strings.TrimPrefix(*txn.SenderDesc, prefix))
			}
		}
		batchIDFormatted := fmt.Sprintf("BatchId   %s", batchID)

		companyName := ""
		if txn.DestName != nil {
			companyName = *txn.DestName
		}
		destIBAN := ""
		if txn.DestIBAN != nil {
			destIBAN = *txn.DestIBAN
		}
		companyCUI := ""
		if txn.CmpCode != nil {
			companyCUI = *txn.CmpCode
		}

		if req.BankOwner.Currency == "RON" {
			lines[i] = fmt.Sprintf("%s\t%s\t%s\t\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t\t\t%s",
				dateCounter,
				req.BankOwner.AccountIBAN,
				amount,
				counter,
				dateFormatted,
				batchIDFormatted,
				companyName,
				destIBAN,
				"", // swiftCode
				companyCUI,
				"E", // endChar
			)
		} else {
			// EUR/USD format
			ibanCountryCode := "XX"
			if len(destIBAN) >= 2 {
				ibanCountryCode = destIBAN[:2]
			}
			lines[i] = fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s",
				req.BankOwner.AccountIBAN,
				amount,
				"S",
				"OP",
				"NU",
				"SHA",
				"", // swiftCode
				destIBAN,
				companyName,
				ibanCountryCode,
				"", // bankCity
				"", // bankName
				ibanCountryCode,
				batchIDFormatted,
			)
		}
	}

	return lines, nil
}
