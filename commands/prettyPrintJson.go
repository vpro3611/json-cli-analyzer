package commands

import "fmt"

func PrettyJsonOut(data any) error {
	if data == nil {
		return fmt.Errorf("data is nil")
	}
	switch dataType := data.(type) {
	case map[string]any:
		for k, v := range dataType {
			fmt.Println("KEY ->", k)
			err := PrettyJsonOut(v)
			if err != nil {
				fmt.Println("warning:", err)
				continue
			}
		}
	case []any:
		for _, smth := range dataType {
			err := PrettyJsonOut(smth)
			if err != nil {
				fmt.Println("warning:", err)
				continue
			}
		}
	case float64:
		fmt.Println("  ", dataType)
	case string:
		fmt.Println("  ", dataType)
	case bool:
		fmt.Println("  ", dataType)
	default:
		fmt.Println("empty or unknown type")
	}
	return nil
}
