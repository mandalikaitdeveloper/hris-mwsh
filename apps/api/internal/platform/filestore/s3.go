package filestore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"hris/api/internal/platform/apierror"
)

// callTimeout bounds one call of the storage with its retries (C04).
const callTimeout = 20 * time.Second

// S3Config names one private bucket. The keys are secrets (S04).
type S3Config struct {
	Endpoint, Region, Bucket, AccessKey, SecretKey string
}

// S3 is the storage of an S3 provider, with the bucket in the path.
type S3 struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
	now     func() time.Time
	timeout time.Duration
}

// NewS3 makes the client. It opens no connection.
func NewS3(config S3Config) *S3 {
	client := s3.New(s3.Options{
		Region:       config.Region,
		BaseEndpoint: aws.String(config.Endpoint),
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(config.AccessKey, config.SecretKey, ""),
		// The default adds a checksum of the SDK to a signed PUT, which a browser cannot send.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &S3{
		client: client, presign: s3.NewPresignClient(client), bucket: config.Bucket,
		now: time.Now, timeout: callTimeout,
	}
}

// signedAt signs with a chosen start time. The presigner of the SDK always takes the present time.
type signedAt struct {
	signer *v4.Signer
	at     time.Time
}

//nolint:revive // the interface of the SDK fixes the arguments
func (s signedAt) PresignHTTP(
	ctx context.Context, keys aws.Credentials, r *http.Request, payloadHash, service, region string, _ time.Time,
	options ...func(*v4.SignerOptions),
) (string, http.Header, error) {
	return s.signer.PresignHTTP(ctx, keys, r, payloadHash, service, region, s.at, options...)
}

func presignAt(at time.Time, lifetime time.Duration) func(*s3.PresignOptions) {
	return func(o *s3.PresignOptions) {
		o.Expires = lifetime
		o.Presigner = signedAt{signer: v4.NewSigner(func(so *v4.SignerOptions) { so.DisableURIPathEscaping = true }), at: at}
	}
}

// SignPut signs the size and the content type with the address.
func (s *S3) SignPut(ctx context.Context, key, contentType string, size int64) (SignedRequest, error) {
	at := s.now()
	signed, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: &s.bucket, Key: &key, ContentType: &contentType, ContentLength: &size,
	}, presignAt(at, putLifetime))
	if err != nil {
		return SignedRequest{}, fail(ctx, "sign put", err)
	}
	return SignedRequest{
		URL:       signed.URL,
		Header:    http.Header{"Content-Type": {contentType}},
		ExpiresAt: at.Add(putLifetime),
	}, nil
}

// SignGet signs a read address that starts at the last quarter hour.
func (s *S3) SignGet(ctx context.Context, key string) (string, error) {
	signed, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket, Key: &key, ResponseContentDisposition: aws.String("attachment"),
	}, presignAt(s.now().UTC().Truncate(getStep), getLifetime))
	if err != nil {
		return "", fail(ctx, "sign get", err)
	}
	return signed.URL, nil
}

// Get reads an object. The length of the answer is not trusted: the read itself stops at the limit (S23).
func (s *S3) Get(ctx context.Context, key string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key})
	if err != nil {
		if _, missing := errors.AsType[*types.NoSuchKey](err); missing {
			return nil, ErrNotFound
		}
		return nil, fail(ctx, "get object", err)
	}
	defer func() { _ = out.Body.Close() }() // the data is read
	if out.ContentLength != nil && *out.ContentLength > limit {
		return nil, ErrTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(out.Body, limit+1))
	if err != nil {
		return nil, fail(ctx, "read object", err)
	}
	if int64(len(data)) > limit {
		return nil, ErrTooLarge
	}
	return data, nil
}

// Put stores a new object under its checked content type. The storage refuses the key of an existing object.
func (s *S3) Put(ctx context.Context, key, contentType string, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &s.bucket, Key: &key, ContentType: &contentType, Body: bytes.NewReader(data),
		IfNoneMatch: aws.String("*"),
	})
	if err != nil {
		answer, ok := errors.AsType[httpError](err)
		if ok && answer.HTTPStatusCode() == http.StatusPreconditionFailed {
			return ErrUploadCompleted
		}
		return fail(ctx, "put object", err)
	}
	return nil
}

// httpError is what the SDK returns for an answer with an error status.
type httpError interface {
	error
	HTTPStatusCode() int
}

// Delete removes an object. S3 answers a missing key with a success.
func (s *S3) Delete(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &key}); err != nil {
		return fail(ctx, "delete object", err)
	}
	return nil
}

// apiError is what the SDK returns for an error that the storage names.
type apiError interface {
	error
	ErrorCode() string
}

// fail logs the cause here, because ErrUnavailable is an answer that nobody logs later (E05). So the returned error does
// not repeat it. It also does not wrap it: a timeout of the storage is "unavailable", and not the timeout of the request.
func fail(ctx context.Context, action string, err error) error {
	slog.ErrorContext(ctx, "file storage failed", "request_id", apierror.RequestID(ctx), "action", action, "cause", cause(err))
	return fmt.Errorf("%s: %w", action, ErrUnavailable)
}

// cause leaves out the text of the SDK, which holds the address with the object key, and the message of the storage,
// which can hold the access key (S03, S04).
func cause(err error) string {
	root := err
	for next := errors.Unwrap(root); next != nil; next = errors.Unwrap(root) {
		root = next
	}
	text := root.Error()
	if named, ok := errors.AsType[apiError](err); ok {
		text = named.ErrorCode()
	}
	if answer, ok := errors.AsType[httpError](err); ok && answer.HTTPStatusCode() != 0 {
		text = strconv.Itoa(answer.HTTPStatusCode()) + " " + text
	}
	return text
}
