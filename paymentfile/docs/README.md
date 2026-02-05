# Payment File Generator Library

A standalone Go library that generates bank payment files from JSON input.

## What It Does

Takes JSON input with bank information and transactions, then generates a file in the correct format for that bank.

## JSON Input Format

```json
{
  "bankOwner": {
    "swiftCode": "UGBIROBUXXX",
    "currency": "RON",
    "accountIBAN": "RO49UGBI1B31007593840000",
    "account": "optional-short-code",
    "legalName": "Bank Legal Name",
    "bankCode": "UGBI",
    "bankCodeValue": "348410007",
    "bankName": "Bank Name",
    "internalUser": "17271",
    "format": "MT100",
    "extension": "txt",
    "lineEnding": "CRLF",
    "fileName": "custom-file-name"
  },
  "transactions": [
    {
      "id": 1,
      "batchID": 100,
      "amount": 1000.50,
      "currency": "RON",
      "destIBAN": "RO49AAAA1B31007593840000",
      "destName": "John Doe",
      "payDatetime": "2025-01-15T10:30:00Z",
      "cmpCode": "12345678"
    }
  ]
}
```

## Required Fields

**bankOwner:**
- `swiftCode` - Bank Swift code (required)
- `currency` - Currency code: "RON", "EUR", or "USD" (required)
- `accountIBAN` - Bank account IBAN (required)

**transactions:**
- At least one transaction (required)
- Each transaction must have: `id`, `batchID`, `amount`, `currency`

## Optional Fields

**bankOwner:**
- `format` - Override format: "MT100", "CSV", "BFER", "TXT", etc.
- `extension` - Override file extension
- `lineEnding` - "LF" or "CRLF" (default: CRLF)
- `fileName` - Custom file name
- `bankCode`, `bankCodeValue`, `bankName`, `internalUser` - Format-specific settings

**transactions:**
- `destIBAN`, `destName`, `destDesc` - Destination information
- `payDatetime` - Payment date (ISO 8601 format)
- `cmpCode` - Company registration code
- Other fields as needed

## How To Use

### Basic Usage

```go
import "yourmodule/paymentfile"

// Create generator
generator := paymentfile.NewGenerator()

// JSON input
jsonData := []byte(`{
  "bankOwner": {
    "swiftCode": "UGBIROBUXXX",
    "currency": "RON",
    "accountIBAN": "RO49UGBI1B31007593840000"
  },
  "transactions": [
    {
      "id": 1,
      "batchID": 100,
      "amount": 1000.50,
      "currency": "RON",
      "destIBAN": "RO49AAAA1B31007593840000",
      "destName": "John Doe"
    }
  ]
}`)

// Generate file
result, err := generator.GenerateFromJSON(jsonData)
if err != nil {
    return err
}

// Use the result
fileContent := result.Content      // File content as bytes
fileName := result.FileName        // File name
extension := result.Extension      // File extension
format := result.Format           // Format used
```

### With Request Object

```go
req := &paymentfile.Request{
    BankOwner: paymentfile.BankOwner{
        SwiftCode:   "UGBIROBUXXX",
        Currency:    "RON",
        AccountIBAN: "RO49UGBI1B31007593840000",
    },
    Transactions: []paymentfile.Transaction{
        {
            ID:       1,
            BatchID:  100,
            Amount:   1000.50,
            Currency: "RON",
            DestIBAN: "RO49AAAA1B31007593840000",
            DestName: "John Doe",
        },
    },
}

result, err := generator.Generate(req)
```

## Output

The library returns a `Result` object with:

- `Content` - File content as bytes (not in JSON)
- `FileName` - Generated file name
- `Extension` - File extension
- `LineEnding` - Line ending used
- `Format` - Format identifier
- `Size` - File size in bytes
- `RecordCount` - Number of transactions

## Supported Formats

- **MT100** - Standard SWIFT format (txt)
- **ROI** - ROI format (roi)
- **ROIBRCI** - ROI BRCI format (ROI)
- **ROABRCI** - ROA BRCI format (ROA)
- **CSV** - Comma-separated values (csv)
- **BFER** - Tab-separated format (txt)
- **TXT** - Plain text (txt)

## Supported Banks

The library automatically detects the format based on Swift code and currency:

- **UGBIROBUXXX** (Garanti) - MT100 format
- **BTRLRO22XXX** (Banca Transilvania) - CSV format
- **INGBROBUXXX** (ING Bank) - CSV format
- **BACXROBUXXX** (Unicredit) - ROI format
- **RZBRROBUXXX** (Raiffeisen) - ROI format
- **BRDEROBUXXX** (BRD) - ROI format
- **MINDROBUXXX** (BRCI) - ROI BRCI / ROA BRCI format
- **BFERROBUXXX** (Techventures) - BFER format

## Format Override

You can override the format by setting `format` in `bankOwner`:

```json
{
  "bankOwner": {
    "swiftCode": "UGBIROBUXXX",
    "currency": "RON",
    "accountIBAN": "RO49UGBI...",
    "format": "CSV"
  },
  "transactions": [...]
}
```

## Date Formats

Dates should be in ISO 8601 format:
- `"2025-01-15T10:30:00Z"`
- `"2025-01-15T10:30:00"`
- `"2025-01-15"`

## Error Handling

The library returns errors for:
- Invalid JSON
- Missing required fields
- Unsupported formats
- Invalid data

Always check for errors:

```go
result, err := generator.GenerateFromJSON(jsonData)
if err != nil {
    // Handle error
    return err
}
```

## What The Library Does NOT Do

- Save files to disk
- Upload to cloud storage
- Connect to databases
- Make HTTP requests

**You decide** what to do with the file content (save it, upload it, send it, etc.)

## Example: Save File

```go
result, err := generator.GenerateFromJSON(jsonData)
if err != nil {
    return err
}

filePath := fmt.Sprintf("%s.%s", result.FileName, result.Extension)
err = os.WriteFile(filePath, result.Content, 0644)
if err != nil {
    return err
}
```

## Example: Upload to Cloud

```go
result, err := generator.GenerateFromJSON(jsonData)
if err != nil {
    return err
}

// Upload result.Content to your cloud storage
err = uploadToCloud(result.Content, result.FileName, result.Extension)
```

## Summary

1. Create generator
2. Provide JSON with bankOwner and transactions
3. Call GenerateFromJSON()
4. Get file content back
5. Do whatever you want with it

That's it!
