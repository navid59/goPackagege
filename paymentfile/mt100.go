package paymentfile

import (
	"fmt"
	"strings"
	"time"
)

// Company information constants
const (
	CompanyName    = "NETOPIA FINANCIAL SERVICES S.A."
	CompanyAddress = "Dimitrie Pompei 9-9A - Et4"
	CompanyCity    = "Bucuresti"
	CompanyCUI     = "43131360"
)

// MT100Formatter implements Formatter for MT100 format
type MT100Formatter struct{}

func (f *MT100Formatter) Validate(req *Request, config *BankConfig) error {
	if req.BankOwner.AccountIBAN == "" {
		return fmt.Errorf("bank account IBAN is required for MT100 format")
	}
	if len(req.Transactions) == 0 {
		return fmt.Errorf("at least one transaction is required")
	}
	return nil
}

func (f *MT100Formatter) Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error) {
	var lines []string

	now := time.Now()
	dateStr := now.Format("20060102")
	dateWithTime := dateStr + "01"

	// Calculate total amount
	totalAmount := 0.0
	for _, txn := range transactions {
		totalAmount += txn.Amount
	}
	totalAmountStr := f.formatAmount(totalAmount)

	// Header section
	lines = append(lines, fmt.Sprintf(":01:%s", dateWithTime))
	lines = append(lines, fmt.Sprintf(":02:%s", totalAmountStr))
	lines = append(lines, fmt.Sprintf(":03:%d", len(transactions)))
	lines = append(lines, fmt.Sprintf(":04:%s", config.BankCodeValue))
	lines = append(lines, fmt.Sprintf(":05:%s", CompanyName))
	lines = append(lines, CompanyCUI)
	lines = append(lines, CompanyAddress)
	lines = append(lines, CompanyCity)

	// :06: Internal user
	if config.InternalUser != "" {
		lines = append(lines, fmt.Sprintf(":06:%s", config.InternalUser))
	} else {
		lines = append(lines, ":06:")
	}

	// :07: File name
	fileName := req.BankOwner.FileName
	if fileName == "" {
		date := now.Format("20060102")
		bankCode := config.BankCode
		fileName = fmt.Sprintf("NFS-%s-%s-%s", bankCode, req.BankOwner.Currency, date)
	}
	lines = append(lines, fmt.Sprintf(":07:%s", fileName))

	// Empty line after header
	lines = append(lines, "")

	// Transaction sections
	for i, txn := range transactions {
		transactionNum := i + 1
		lines = append(lines, fmt.Sprintf(":20:%d", transactionNum))

		// Format date: YYMMDD
		payDate := now.Format("060102")
		if txn.PayDatetime != nil {
			payDate = txn.PayDatetime.Format("060102")
		}

		// Format amount with currency
		amountStr := f.formatAmount(txn.Amount)
		currency := txn.Currency
		lines = append(lines, fmt.Sprintf(":32A:%s%s%s", payDate, currency, amountStr))

		// Orderer (our company) - :50: field
		lines = append(lines, fmt.Sprintf(":50:%s", CompanyName))
		lines = append(lines, CompanyCUI)
		lines = append(lines, CompanyAddress)
		lines = append(lines, CompanyCity)

		// Orderer's bank - :52A: field
		lines = append(lines, fmt.Sprintf(":52A:/D/%s", req.BankOwner.AccountIBAN))
		lines = append(lines, config.BankCodeValue)

		// Beneficiary - :59: field
		beneficiaryIBAN := ""
		if txn.DestIBAN != nil {
			beneficiaryIBAN = *txn.DestIBAN
		}
		beneficiaryName := ""
		if txn.DestName != nil {
			beneficiaryName = *txn.DestName
		}

		if beneficiaryIBAN != "" {
			lines = append(lines, fmt.Sprintf(":59:/%s", beneficiaryIBAN))
		} else {
			lines = append(lines, ":59:")
		}

		if beneficiaryName != "" {
			beneficiaryName = strings.ReplaceAll(beneficiaryName, "&", "-")
			lines = append(lines, f.truncateTo35(beneficiaryName))
		}
		lines = append(lines, ".")

		// CUI
		if txn.CmpCode != nil && *txn.CmpCode != "" {
			lines = append(lines, *txn.CmpCode)
		}

		// Payment details - :70: field
		batchID := f.extractBatchID(txn)
		lines = append(lines, fmt.Sprintf(":70:BatchId   %s", batchID))

		// Empty line after each transaction
		lines = append(lines, "")
	}

	return lines, nil
}

func (f *MT100Formatter) formatAmount(amount float64) string {
	amountStr := fmt.Sprintf("%.2f", amount)
	return strings.Replace(amountStr, ".", ",", 1)
}

func (f *MT100Formatter) truncateTo35(s string) string {
	if len(s) > 35 {
		return s[:35]
	}
	return s
}

func (f *MT100Formatter) extractBatchID(txn TransactionInternal) string {
	if txn.SenderDesc != nil {
		prefix := "BatchId : "
		if strings.HasPrefix(*txn.SenderDesc, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(*txn.SenderDesc, prefix))
		}
	}
	return fmt.Sprintf("%d", txn.BatchID)
}
