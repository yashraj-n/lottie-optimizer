package utils

import (
	"encoding/base64"
	"errors"
	"strings"
)

func DecodeBase64URL(data string) ([]byte, error) {
	if data == "" {
		return nil, errors.New("empty input data")
	}

	if strings.HasPrefix(data, "data:") {
		parts := strings.SplitN(data, ",", 2)
		if len(parts) != 2 {
			return nil, errors.New("invalid data URL format")
		}
		if !strings.Contains(parts[0], ";base64") {
			return nil, errors.New("missing base64 indicator in data URL")
		}
		data = parts[1]
	}

	data = strings.TrimSpace(data)
	data = strings.ReplaceAll(data, "-", "+")
	data = strings.ReplaceAll(data, "_", "/")
	if pad := len(data) % 4; pad > 0 {
		data += strings.Repeat("=", 4-pad)
	}

	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, err
	}

	return decoded, nil
}

func ImageToBase64URL(data []byte, extension string) string {
	return "data:image/" + extension + ";base64," + base64.StdEncoding.EncodeToString(data)
}
