package paymentfile

import (
	"fmt"
	"strings"
	"time"
)

// CSVFormatter implements Formatter for CSV format
type CSVFormatter struct{}

func (f *CSVFormatter) Validate(req *Request, config *BankConfig) error {
	if len(req.Transactions) == 0 {
		return fmt.Errorf("at least one transaction is required")
	}
	return nil
}

func (f *CSVFormatter) Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error) {
	var lines []string

	// Add CSV header based on bank and currency
	header := f.getCSVHeader(req.BankOwner.SwiftCode, req.BankOwner.Currency)
	if header != "" {
		lines = append(lines, header)
	}

	// Add data rows
	for i, txn := range transactions {
		counter := i + 1
		line := f.formatCSVLine(txn, req, config, counter)
		lines = append(lines, line)
	}

	return lines, nil
}

func (f *CSVFormatter) getCSVHeader(bankSwiftCode, currency string) string {
	switch bankSwiftCode {
	case "BTRLRO22XXX":
		switch currency {
		case "RON":
			return "Data;Nume platitor;CUI/CNP platitor;IBAN platitor;Banca platitor;Strada platitor;Oras platitor;Suma;Valuta (RON);Buget;Urgent;Numar ordin;Detalii 1;Detalii 2;Detalii 3;Detalii 4;Nume beneficiar;Cont beneficiar;Banca beneficiar;CUI/CNP beneficiar;Nume banca beneficiar"
		case "EUR", "USD":
			return "Banca platitor;IBAN platitor;Nume platitor;Cod fiscal platitor;Strada platitor;Oras platitor;Banca beneficiar;Cont beneficiar;Nume beneficiar 1;Nume beneficiar 2;Strada beneficiar;Oras beneficiar;Tara beneficiar;Nume banca beneficiar 1;Nume banca beneficiar 2;Strada banca beneficiar;Oras banca beneficiar;Tara banca beneficiar;Numar ordin;Data;Valuta;Suma;Detalii 1;Detalii 2;Detalii 3;Detalii 4;Tip ordin;Tip comision;Plata urgenta"
		}
	case "INGBROBUXXX":
		if currency == "RON" {
			return "CONT ORDONATOR\tCONT BENEFICIAR\tSUMA\tNUME BENEFICIAR\tDETALII 1\tDETALII 2\tDETALII 3\tDETALII 4"
		}
	}
	return ""
}

func (f *CSVFormatter) formatCSVLine(txn TransactionInternal, req *Request, config *BankConfig, counter int) string {
	switch req.BankOwner.SwiftCode {
	case "BTRLRO22XXX":
		switch req.BankOwner.Currency {
		case "RON":
			return f.formatBTRLRONLine(txn, req, config, counter)
		case "EUR":
			return f.formatBTRLEURLine(txn, req, config, counter)
		case "USD":
			return f.formatBTRLUSDLine(txn, req, config, counter)
		}
	case "INGBROBUXXX":
		if req.BankOwner.Currency == "RON" {
			return f.formatINGBRONLine(txn, req, config)
		}
	}
	return f.formatDefaultCSVLine(txn)
}

func (f *CSVFormatter) formatBTRLRONLine(txn TransactionInternal, req *Request, config *BankConfig, counter int) string {
	date := time.Now().Format("060102")
	if txn.PayDatetime != nil {
		date = txn.PayDatetime.Format("060102")
	}

	amount := fmt.Sprintf("%.2f", txn.Amount)
	batchID := f.extractBatchID(txn)

	beneficiaryName := ""
	if txn.DestName != nil {
		beneficiaryName = f.sanitizeCSVString(*txn.DestName)
	}
	beneficiaryIBAN := ""
	if txn.DestIBAN != nil {
		beneficiaryIBAN = *txn.DestIBAN
	}
	beneficiaryCUI := ""
	if txn.CmpCode != nil {
		beneficiaryCUI = *txn.CmpCode
	}

	bankLegalName := req.BankOwner.LegalName
	if bankLegalName == "" {
		bankLegalName = req.BankOwner.BankName
	}

	return fmt.Sprintf("%s;%s;%s;%s;%s;%s;%s;%s;%s;NO;NO;%d;BatchId   %s;;;;%s;%s;%s;%s;%s",
		date,
		CompanyName,
		CompanyCUI,
		req.BankOwner.AccountIBAN,
		config.BankCodeValue,
		CompanyAddress,
		CompanyCity,
		amount,
		config.CurrencyCode,
		counter,
		batchID,
		beneficiaryName,
		beneficiaryIBAN,
		config.BankCodeValue,
		beneficiaryCUI,
		bankLegalName,
	)
}

func (f *CSVFormatter) formatBTRLEURLine(txn TransactionInternal, req *Request, config *BankConfig, counter int) string {
	date := time.Now().Format("060102")
	if txn.PayDatetime != nil {
		date = txn.PayDatetime.Format("060102")
	}

	amount := fmt.Sprintf("%.2f", txn.Amount)
	batchID := f.extractBatchID(txn)

	beneficiaryName := ""
	if txn.DestName != nil {
		beneficiaryName = f.sanitizeCSVString(*txn.DestName)
	}
	beneficiaryIBAN := ""
	if txn.DestIBAN != nil {
		beneficiaryIBAN = *txn.DestIBAN
	}

	bankLegalName := req.BankOwner.LegalName
	if bankLegalName == "" {
		bankLegalName = req.BankOwner.BankName
	}

	return fmt.Sprintf("%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%d;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s",
		config.BankCodeValue,
		req.BankOwner.AccountIBAN,
		CompanyName,
		CompanyCUI,
		CompanyAddress,
		CompanyCity,
		config.BankCodeValue,
		beneficiaryIBAN,
		beneficiaryName,
		"",
		".",
		".",
		"RO",
		bankLegalName,
		"",
		"",
		"",
		"RO",
		counter,
		date,
		"EUR",
		amount,
		fmt.Sprintf("BatchId   %s", batchID),
		"",
		"",
		"",
		"",
		"BN1",
		"NO",
	)
}

func (f *CSVFormatter) formatBTRLUSDLine(txn TransactionInternal, req *Request, config *BankConfig, counter int) string {
	date := time.Now().Format("060102")
	if txn.PayDatetime != nil {
		date = txn.PayDatetime.Format("060102")
	}

	amount := fmt.Sprintf("%.2f", txn.Amount)
	batchID := f.extractBatchID(txn)

	beneficiaryName := ""
	if txn.DestName != nil {
		beneficiaryName = f.sanitizeCSVString(*txn.DestName)
	}
	beneficiaryIBAN := ""
	if txn.DestIBAN != nil {
		beneficiaryIBAN = *txn.DestIBAN
	}

	bankLegalName := req.BankOwner.LegalName
	if bankLegalName == "" {
		bankLegalName = req.BankOwner.BankName
	}

	return fmt.Sprintf("%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s;%d;%s;%s;%s;%s;%s;%s;%s;%s;%s;%s",
		config.BankCodeValue,
		req.BankOwner.AccountIBAN,
		CompanyName,
		CompanyCUI,
		CompanyAddress,
		CompanyCity,
		config.BankCodeValue,
		beneficiaryIBAN,
		beneficiaryName,
		"",
		".",
		".",
		"RO",
		bankLegalName,
		"",
		"",
		"",
		"RO",
		counter,
		date,
		"USD",
		amount,
		fmt.Sprintf("BatchId   %s", batchID),
		"",
		"",
		"",
		"",
		"BN1",
		"NO",
	)
}

func (f *CSVFormatter) formatINGBRONLine(txn TransactionInternal, req *Request, config *BankConfig) string {
	amount := fmt.Sprintf("%.2f", txn.Amount)
	batchID := f.extractBatchID(txn)

	beneficiaryName := ""
	if txn.DestName != nil {
		beneficiaryName = f.sanitizeCSVString(*txn.DestName)
	}
	beneficiaryIBAN := ""
	if txn.DestIBAN != nil {
		beneficiaryIBAN = *txn.DestIBAN
	}

	clientCUI := ""
	if txn.CmpCode != nil {
		clientCUI = *txn.CmpCode
	}

	return fmt.Sprintf("%s\t%s\t%s\t%s\tBatchId   %s\tcui %s\t\t",
		req.BankOwner.AccountIBAN,
		beneficiaryIBAN,
		amount,
		beneficiaryName,
		batchID,
		clientCUI,
	)
}

func (f *CSVFormatter) formatDefaultCSVLine(txn TransactionInternal) string {
	return fmt.Sprintf("%d,%d,%.2f,%s",
		txn.ID,
		txn.BatchID,
		txn.Amount,
		txn.Currency,
	)
}

func (f *CSVFormatter) sanitizeCSVString(s string) string {
	sanitized := strings.ReplaceAll(s, ",", " ")
	sanitized = strings.ReplaceAll(sanitized, "&", "-")
	sanitized = strings.ReplaceAll(sanitized, "_", "-")
	sanitized = strings.ReplaceAll(sanitized, "\"", " ")
	if len(sanitized) > 35 {
		return sanitized[:35]
	}
	return sanitized
}

func (f *CSVFormatter) extractBatchID(txn TransactionInternal) string {
	if txn.SenderDesc != nil {
		prefix := "BatchId : "
		if strings.HasPrefix(*txn.SenderDesc, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(*txn.SenderDesc, prefix))
		}
	}
	return fmt.Sprintf("%d", txn.BatchID)
}
