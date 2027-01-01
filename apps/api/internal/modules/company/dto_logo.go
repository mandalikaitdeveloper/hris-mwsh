package company

import (
	"time"
	"uuid"

	"hris/api/internal/platform/filestore"
)

// CompanyLogoUploadInput announces the file that the browser wants to send. The completion checks the bytes.
type CompanyLogoUploadInput struct {
	ContentType string `json:"content_type" enum:"image/jpeg,image/png"`
	Size        int64  `json:"size" minimum:"1" maximum:"9007199254740991" doc:"Bytes of the file. Above 2097152 (2 MB) the answer is 413"`
}

// CompanyLogoUploadDTO is the one PUT that the browser may send to the storage.
type CompanyLogoUploadDTO struct {
	ID        uuid.UUID         `json:"id" doc:"Names the upload at its completion"`
	URL       string            `json:"url" doc:"Address for one PUT of the file. It opens for each person who has it"`
	Headers   map[string]string `json:"headers" doc:"Send them with the PUT, unchanged"`
	ExpiresAt time.Time         `json:"expires_at" doc:"End of the address and of the upload"`
}

func toLogoUpload(id uuid.UUID, signed filestore.SignedRequest) CompanyLogoUploadDTO {
	headers := make(map[string]string, len(signed.Header))
	for name := range signed.Header {
		headers[name] = signed.Header.Get(name)
	}
	return CompanyLogoUploadDTO{ID: id, URL: signed.URL, Headers: headers, ExpiresAt: signed.ExpiresAt.UTC()}
}

type (
	startLogoInput struct {
		ID   uuid.UUID `path:"company_id"`
		Body CompanyLogoUploadInput
	}
	completeLogoInput struct {
		ID       uuid.UUID `path:"company_id"`
		UploadID uuid.UUID `path:"upload_id"`
	}
	startOwnLogoInput    struct{ Body CompanyLogoUploadInput }
	completeOwnLogoInput struct {
		UploadID uuid.UUID `path:"upload_id"`
	}
	logoUploadOutput struct{ Body CompanyLogoUploadDTO }
)
