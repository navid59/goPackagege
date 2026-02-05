package paymentfile

import (
	"fmt"
	"os"
)

// Example shows how to use the library
func Example() {
	// Create generator
	generator := NewGenerator()

	// Example JSON input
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
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Print result info
	fmt.Printf("File Name: %s.%s\n", result.FileName, result.Extension)
	fmt.Printf("Format: %s\n", result.Format)
	fmt.Printf("Size: %d bytes\n", result.Size)
	fmt.Printf("Records: %d\n", result.RecordCount)

	// Save file (example)
	filePath := fmt.Sprintf("%s.%s", result.FileName, result.Extension)
	err = os.WriteFile(filePath, result.Content, 0644)
	if err != nil {
		fmt.Printf("Error saving file: %v\n", err)
		return
	}

	fmt.Printf("File saved: %s\n", filePath)
}
