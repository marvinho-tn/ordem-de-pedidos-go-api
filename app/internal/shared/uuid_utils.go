package shared

import (
	"strings"

	"github.com/google/uuid"
)

func IsValidUUID4(value string) bool {
	id, err := uuid.Parse(value)
	if err != nil {
		return false
	}

	if id.Version() != 4 {
		return false
	}

	return strings.EqualFold(id.String(), value)
}
