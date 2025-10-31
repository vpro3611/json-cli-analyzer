package commands

import "fmt"

func CheckLog(data any) error {
	if data == nil {
		return fmt.Errorf("data is nil")
	}
	switch vType := data.(type) {
	case map[string]any:
		for k, v := range vType {
			fmt.Println("KEY", k)
			err := CheckLog(v)
			if err != nil {
				fmt.Println("warning:", err)
				continue
			}
			// fmt.Printf("%s%v", "  ", vType)
		}
	case []any:
		for _, item := range vType {
			err := CheckLog(item)
			if err != nil {
				fmt.Println("warning:", err)
				continue
			}
			// fmt.Printf("%s%v", "  ", vType)
		}
	case string:
		fmt.Println("  ->Value:", vType)
	case float64:
		fmt.Println("  ->Value:", vType)
	case bool:
		fmt.Println("  ->Value:", vType)
	default:
		fmt.Printf("Unknown type: %T\n", vType)
	}
	return nil
}
