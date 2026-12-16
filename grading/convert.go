package grading

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"sort"
	"strconv"
)

func FromJSON(data []byte) (interface{}, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, &Error{Kind: Unsupported, Message: "trailing data after JSON value"}
	}
	return value, nil
}

func decodeValue(decoder *json.Decoder) (interface{}, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch typed := token.(type) {
	case json.Delim:
		switch typed {
		case '{':
			result := NewObject()
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				value, err := decodeValue(decoder)
				if err != nil {
					return nil, err
				}
				result.Set(keyToken.(string), value)
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return result, nil
		case '[':
			list := []interface{}{}
			for decoder.More() {
				value, err := decodeValue(decoder)
				if err != nil {
					return nil, err
				}
				list = append(list, value)
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return list, nil
		}
	case json.Number:
		return numberValue(typed), nil
	case string, bool, nil:
		return typed, nil
	}
	return nil, &Error{Kind: Unsupported, Message: "unexpected JSON token"}
}

func numberValue(number json.Number) float64 {
	parsed, _ := strconv.ParseFloat(string(number), 64)
	return parsed
}

func normalize(value interface{}) interface{} {
	switch typed := value.(type) {
	case nil, undefinedValue, *Object, string, bool, float64:
		return value
	case []interface{}:
		list := make([]interface{}, len(typed))
		for i, item := range typed {
			list[i] = normalize(item)
		}
		return list
	case map[string]interface{}:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		result := NewObject()
		for _, key := range keys {
			result.Set(key, normalize(typed[key]))
		}
		return result
	case json.Number:
		return numberValue(typed)
	case json.RawMessage:
		return parseOrFail(typed)
	case []byte:
		return parseOrFail(typed)
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(reflected.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(reflected.Uint())
	case reflect.Float32, reflect.Float64:
		return reflected.Float()
	case reflect.String:
		return reflected.String()
	case reflect.Bool:
		return reflected.Bool()
	case reflect.Ptr, reflect.Interface:
		if reflected.IsNil() {
			return nil
		}
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		unsupportedCase("value that cannot be encoded as JSON: " + err.Error())
	}
	return parseOrFail(encoded)
}

func parseOrFail(data []byte) interface{} {
	value, err := FromJSON(data)
	if err != nil {
		unsupportedCase("invalid JSON input: " + err.Error())
	}
	return value
}
