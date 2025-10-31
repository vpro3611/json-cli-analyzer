package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func ValidateJSON(jsonPath string) (any, error) {
	if jsonPath == "" {
		return nil, fmt.Errorf("path to json is empty! please, doublecheck")
	}
	supposevelyJsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("error: (%w)", err)
	}
	if len(supposevelyJsonData) == 0 {
		return nil, nil
	}
	if !json.Valid(supposevelyJsonData) {
		return nil, fmt.Errorf("file exists but is not valid")
	}

	var collection any

	err = json.Unmarshal(supposevelyJsonData, &collection)
	if err != nil {
		return nil, fmt.Errorf("error: (%w)", err)
	}
	return collection, nil
}

func FilterJson(data any, filterKey string, equalityValueForFilterKey any) ([]map[string]any, error) {
	if data == nil || filterKey == "" || equalityValueForFilterKey == nil {
		return nil, fmt.Errorf("provided data might be 'nil', or filterKey input, or equality value for filter key is 'nil'")
	}

	collected := []map[string]any{}

	switch assert := data.(type) {
	case map[string]any:
		if v, ok := assert[filterKey]; ok {
			match := false
			switch vType := v.(type) {
			case float64:
				switch t := equalityValueForFilterKey.(type) {
				case float64:
					match = vType == t
				case int:
					match = vType == float64(t)
				}
			case string:
				if s, ok := equalityValueForFilterKey.(string); ok {
					// match = vType == s
					match = strings.Contains(vType, s)
				}
			case bool:
				if b, ok := equalityValueForFilterKey.(bool); ok {
					match = vType == b
				}
			}
			if match {
				collected = append(collected, assert)
			}
		}
		for _, value := range assert {
			sub, err := FilterJson(value, filterKey, equalityValueForFilterKey)
			if err == nil {
				collected = append(collected, sub...)
			}
		}
	case []any:
		for _, it := range assert {
			sub, err := FilterJson(it, filterKey, equalityValueForFilterKey)
			if err == nil {
				collected = append(collected, sub...)
			}
		}
	}
	return collected, nil
}
