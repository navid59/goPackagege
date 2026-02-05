package paymentfile

// Formatter defines the contract for file format generators
type Formatter interface {
	Format(req *Request, config *BankConfig, transactions []TransactionInternal) ([]string, error)
	Validate(req *Request, config *BankConfig) error
}
