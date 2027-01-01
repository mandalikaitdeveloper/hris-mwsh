package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/filestore"
)

// A deployment without the FILE_STORAGE_* variables starts. An operation that returns the error of an upload answers
// 503 `unavailable` without a mapping of its own.
func TestWithoutAFileStorageTheAPIStartsAndAnUploadAnswers503(t *testing.T) {
	wired, err := New(Deps{})
	require.NoError(t, err)
	huma.Register(wired.Routes.Public, huma.Operation{
		OperationID: "test-upload", Method: http.MethodPost, Path: "/test/upload",
	}, func(ctx context.Context, _ *struct{}) (*struct{}, error) {
		_, _, err := wired.files.Prepare(ctx, filestore.NewUpload{
			CompanyID: uuid.New(), AccountID: uuid.New(), Purpose: filestore.PurposeCompanyLogo,
			ContentType: "image/png", Size: 1,
		})
		return nil, err
	})

	answer := httptest.NewRecorder()
	wired.Handler.ServeHTTP(answer, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test/upload", nil))

	require.Equal(t, http.StatusServiceUnavailable, answer.Code, answer.Body.String())
	require.Contains(t, answer.Body.String(), `"code":"unavailable"`)
}
