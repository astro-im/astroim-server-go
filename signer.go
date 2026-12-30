package astroim

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

const (
	HeaderAppKey    = "X-Astro-App-Key"
	HeaderTimestamp = "X-Astro-Timestamp"
	HeaderNonce     = "X-Astro-Nonce"
	HeaderSignature = "X-Astro-Signature"
)

// ApiError represents an error returned by AstroTalk Server OpenAPI or pre-flight E2EE guards.
type ApiError struct {
	HTTPStatus int
	Code       int
	ErrorCode  string
	Message    string
	RequestID  string
}

func (e *ApiError) Error() string {
	if e.ErrorCode != "" {
		return fmt.Sprintf("astroim api error (http=%d, code=%d, errorCode=%s): %s", e.HTTPStatus, e.Code, e.ErrorCode, e.Message)
	}
	return fmt.Sprintf("astroim api error (http=%d, code=%d): %s", e.HTTPStatus, e.Code, e.Message)
}

// SHA256Hex returns the lowercase hexadecimal SHA-256 digest of body.
func SHA256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// BuildCanonicalString constructs the 6-line canonical signing string required by AstroTalk Server OpenAPI.
func BuildCanonicalString(method, path, rawQuery, timestamp, nonce string, rawBody []byte) string {
	normMethod := strings.ToUpper(strings.TrimSpace(method))
	normPath := strings.TrimSpace(path)
	if normPath == "" {
		normPath = "/"
	}
	return strings.Join([]string{
		normMethod,
		normPath,
		rawQuery,
		timestamp,
		nonce,
		SHA256Hex(rawBody),
	}, "\n")
}

// SignRequest computes the lowercase hex HMAC-SHA256 signature for an OpenAPI request.
func SignRequest(serverSecret, method, path, rawQuery, timestamp, nonce string, rawBody []byte) (string, error) {
	if strings.TrimSpace(serverSecret) == "" {
		return "", errors.New("astroim: serverSecret is required")
	}
	canonical := BuildCanonicalString(method, path, rawQuery, timestamp, nonce, rawBody)
	mac := hmac.New(sha256.New, []byte(serverSecret))
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// ValidateSafeID ensures an identifier contains no HTTP path traversal or MQTT topic wildcard characters.
func ValidateSafeID(value, fieldName string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("astroim: %s cannot be empty", fieldName)
	}
	for _, r := range trimmed {
		if r <= 0x1F || r == 0x7F ||
			r == '/' || r == '\\' || r == '+' || r == '#' || r == '?' || r == '%' ||
			unicode.IsSpace(r) {
			return "", fmt.Errorf("astroim: %s contains illegal route character", fieldName)
		}
	}
	if trimmed == "." || trimmed == ".." || strings.Contains(trimmed, "..") {
		return "", fmt.Errorf("astroim: %s contains illegal path segment", fieldName)
	}
	return trimmed, nil
}

// ValidateNonEncryptedGroupID rejects end-to-end encrypted group IDs (encg_*) locally.
func ValidateNonEncryptedGroupID(groupID, fieldName string) (string, error) {
	safe, err := ValidateSafeID(groupID, fieldName)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(safe, "encg_") {
		return "", &ApiError{
			HTTPStatus: 400,
			Code:       40003,
			ErrorCode:  "E2EE_OPERATION_FORBIDDEN",
			Message:    "End-to-end encrypted groups (encg_*) cannot be operated via Server OpenAPI",
		}
	}
	return safe, nil
}

// ValidateNonEncryptedMessageID rejects end-to-end encrypted message IDs (e2ee-* / e2eeg-*) locally.
func ValidateNonEncryptedMessageID(messageID, fieldName string) (string, error) {
	safe, err := ValidateSafeID(messageID, fieldName)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(safe, "e2ee-") || strings.HasPrefix(safe, "e2eeg-") {
		return "", &ApiError{
			HTTPStatus: 400,
			Code:       40003,
			ErrorCode:  "E2EE_OPERATION_FORBIDDEN",
			Message:    "End-to-end encrypted messages cannot be recalled via Server OpenAPI",
		}
	}
	return safe, nil
}
