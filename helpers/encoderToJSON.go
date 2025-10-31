package helpers

import (
	"encoding/json"
	"fmt"
	"os"
)

func EncodeToJSON(filePath string, dataToEncode any) error {
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open the file (%w)", err)
	}

	defer f.Close()

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(dataToEncode)
	if err != nil {
		return fmt.Errorf("failed to encode data to json (%s) (%w)", filePath, err)
	}
	return nil
}
