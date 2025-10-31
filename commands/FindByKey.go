package commands

import "fmt"

func FindByInputKey(data any, targetKey string) ([]map[string]any, error) {
	if data == nil {
		return nil, fmt.Errorf("provided data is empty")
	}
	if targetKey == "" {
		return nil, fmt.Errorf("there is no provided target key")
	}
	collected := []map[string]any{}
	switch dataType := data.(type) {
	case map[string]any:
		if _, ok := dataType[targetKey]; ok {
			collected = append(collected, dataType)
		}
		for _, value := range dataType {
			subRes, err := FindByInputKey(value, targetKey)
			if err == nil {
				collected = append(collected, subRes...)
			}
		}
	case []any:
		for _, smth := range dataType {
			subRes, err := FindByInputKey(smth, targetKey)
			if err == nil {
				collected = append(collected, subRes...)
			}
		}
	}
	return collected, nil
}
