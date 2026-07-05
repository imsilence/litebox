package io

import (
	"encoding/json"
	"io"
)

func WriteJson(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	return encoder.Encode(value)
}
