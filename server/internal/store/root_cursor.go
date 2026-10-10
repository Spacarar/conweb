package store

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

type RootCursor struct {
	Period  int
	Hits    int
	RawHash int64
}

// Encode converts the cursor struct to an opaque URL-safe string
func (c RootCursor) Encode() string {
	// Format: "period:hits:rawHash"
	raw := fmt.Sprintf("%d:%d:%d", c.Period, c.Hits, c.RawHash)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeRootCursor parses an opaque string back into individual values
func DecodeRootCursor(encoded string) (*RootCursor, error) {
	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor encoding: %w", err)
	}

	parts := strings.Split(string(data), ":")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid cursor format")
	}

	period, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid cursor period: %w", err)
	}

	hits, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid cursor hits: %w", err)
	}

	rawHash, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor hash: %w", err)
	}

	return &RootCursor{
		Period:  period,
		Hits:    hits,
		RawHash: rawHash,
	}, nil
}
