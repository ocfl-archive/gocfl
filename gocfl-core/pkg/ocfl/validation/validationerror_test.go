package validation_test

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetValidationError_E068_Mapping(t *testing.T) {
	// For OCFL 1.0, E068 should return E068 directly
	err10 := validation.GetValidationError(version.V10, validation.E068)
	require.NotNil(t, err10)
	assert.Equal(t, validation.E068, err10.Code)
	assert.Equal(t, version.OCFLVersion("1.0"), err10.Version)

	// For OCFL 1.1, E068 should be mapped to E000
	err11 := validation.GetValidationError(version.V11, validation.E068)
	require.NotNil(t, err11)
	assert.Equal(t, validation.E000, err11.Code)
	assert.Equal(t, version.OCFLVersion("1.1"), err11.Version)
}
