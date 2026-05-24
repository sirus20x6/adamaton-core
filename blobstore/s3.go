// Package blobstore is the shared S3 / Garage-compatible blob client for
// Adamaton. It speaks the S3 API with path-style addressing (required for
// MinIO, Garage, and S3 endpoints that have not migrated to virtual-host
// addressing) and is used across services to store datasets and document
// blobs: dataset-manager (bucket "datasets"), knowledge/r2g, and
// platform/plugin-host (e.g. bucket "dr-uploads"). Each consumer supplies
// its own bucket and shares credentials/endpoint through the canonical
// BLOBSTORE_* environment variables (see ConfigFromEnv).
//
// The client streams non-seekable readers (e.g. a TeeReader off disk
// through a hash) by always routing uploads through the multipart
// manager.Uploader and disabling always-on request checksums that would
// otherwise require a seekable body over plain HTTP endpoints.
//
// Every implementation goes through the Backend interface so a LocalFS or
// alternate-store swap would not ripple beyond this package.
package blobstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// ObjectRef identifies a stored object and carries its size + (optional)
// content hash. ETag is the backend's opaque identifier — for S3/MinIO
// it is the content's MD5 for non-multipart uploads, or "<md5>-<parts>"
// for multipart. Callers compute their own sha256 separately; ETag is
// only useful for backend-side change detection.
type ObjectRef struct {
	Bucket string
	Key    string
	Size   int64
	ETag   string
}

// ErrNotFound is returned by Get, Stat, and Delete when the object does
// not exist. Delete is idempotent (callers receive ErrNotFound but may
// safely ignore it); Get and Stat require the caller to handle it.
var ErrNotFound = errors.New("blobstore: object not found")

// Backend is the contract every storage implementation must satisfy.
//
// Implementations MUST be safe for concurrent use from multiple
// goroutines. Methods MUST honor ctx cancellation.
type Backend interface {
	// EnsureBucket creates the configured bucket if it does not already
	// exist. Idempotent — calling on an existing bucket is a no-op.
	EnsureBucket(ctx context.Context) error

	// Put uploads bytes from r under key. When size >= 0 the
	// implementation MAY use a single PUT (Content-Length is known);
	// when size < 0 or exceeds the implementation's multipart threshold,
	// it MUST transparently switch to multipart upload.
	Put(ctx context.Context, key string, r io.Reader, size int64) (ObjectRef, error)

	// PutMultipart forces multipart upload regardless of size. Useful
	// when the caller wants parallel part uploads or when streaming an
	// unknown-length source.
	PutMultipart(ctx context.Context, key string, r io.Reader) (ObjectRef, error)

	// Get returns a reader for the object at key. Caller must Close
	// the returned ReadCloser. Returns ErrNotFound if absent.
	Get(ctx context.Context, key string) (io.ReadCloser, error)

	// Stat returns the object's metadata. Returns ErrNotFound if absent.
	Stat(ctx context.Context, key string) (ObjectRef, error)

	// List returns every object whose key starts with prefix. Iteration
	// is bounded to maxKeys per call; pagination cursors are not exposed
	// because callers operate on small versioned scopes.
	List(ctx context.Context, prefix string, maxKeys int) ([]ObjectRef, error)

	// Delete removes the object at key. Treated as idempotent — a
	// missing object is NOT an error from this method's perspective
	// (S3 itself does not surface NotFound on DeleteObject).
	Delete(ctx context.Context, key string) error
}

// S3Config configures an S3 / MinIO / Garage-compatible backend. Endpoint
// is required and points at the S3 API root (e.g. http://minio:9000 for a
// local MinIO). Region is the SigV4 region — MinIO/Garage ignore it but the
// SDK still requires a value; "us-east-1" is the safe default.
type S3Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string

	// MultipartThreshold is the byte size above which Put switches to
	// multipart upload. Defaults to 5 MiB if zero, matching S3's
	// minimum part size for non-final parts.
	MultipartThreshold int64

	// PartSize is the size of each part in a multipart upload.
	// Defaults to 8 MiB if zero.
	PartSize int64

	// MaxRetries caps the AWS SDK retryer. Defaults to 5.
	MaxRetries int
}

// S3 is the S3-compatible Backend implementation. Safe for concurrent
// use; all state is held in the wrapped client + uploader.
type S3 struct {
	cfg      S3Config
	client   *s3.Client
	uploader *manager.Uploader
}

const (
	defaultMultipartThreshold int64 = 5 * 1024 * 1024
	defaultPartSize           int64 = 8 * 1024 * 1024
	defaultMaxRetries               = 5
)

// ConfigFromEnv builds an S3Config from the canonical BLOBSTORE_*
// environment variables, with the supplied bucket taking precedence over
// any BLOBSTORE_BUCKET value. Each consumer passes its own bucket
// ("datasets", "dr-uploads", …) since one set of credentials/endpoint
// fronts many buckets.
//
// Variables read (first non-empty wins):
//
//	BLOBSTORE_ENDPOINT
//	BLOBSTORE_REGION                                   (default "us-east-1")
//	BLOBSTORE_ACCESS_KEY → AWS_ACCESS_KEY_ID
//	BLOBSTORE_SECRET_KEY → AWS_SECRET_ACCESS_KEY
//	BLOBSTORE_BUCKET                                   (only if bucket == "")
//
// The legacy dataset-manager DATASET_S3_* names are honored as additional
// fallbacks so existing deployments keep working during the migration:
//
//	BLOBSTORE_ENDPOINT   → DATASET_S3_ENDPOINT
//	BLOBSTORE_REGION     → DATASET_S3_REGION
//	BLOBSTORE_ACCESS_KEY → DATASET_S3_ACCESS_KEY → AWS_ACCESS_KEY_ID
//	BLOBSTORE_SECRET_KEY → DATASET_S3_SECRET_KEY → AWS_SECRET_ACCESS_KEY
//	BLOBSTORE_BUCKET     → DATASET_S3_BUCKET
//
// Validation (Endpoint/Bucket required) is deferred to NewS3.
func ConfigFromEnv(bucket string) S3Config {
	region := firstEnv("BLOBSTORE_REGION", "DATASET_S3_REGION")
	if region == "" {
		region = "us-east-1"
	}
	if bucket == "" {
		bucket = firstEnv("BLOBSTORE_BUCKET", "DATASET_S3_BUCKET")
	}
	return S3Config{
		Endpoint:  firstEnv("BLOBSTORE_ENDPOINT", "DATASET_S3_ENDPOINT"),
		Region:    region,
		Bucket:    bucket,
		AccessKey: firstEnv("BLOBSTORE_ACCESS_KEY", "DATASET_S3_ACCESS_KEY", "AWS_ACCESS_KEY_ID"),
		SecretKey: firstEnv("BLOBSTORE_SECRET_KEY", "DATASET_S3_SECRET_KEY", "AWS_SECRET_ACCESS_KEY"),
	}
}

// firstEnv returns the value of the first environment variable in keys
// that is set to a non-empty value, or "" if none are.
func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

// NewS3 builds an S3 backend against cfg. Path-style addressing is
// always enabled — required for MinIO/Garage and for AWS endpoints that
// have not yet migrated to virtual-host addressing. The caller is
// responsible for calling EnsureBucket() before first use.
func NewS3(ctx context.Context, cfg S3Config) (*S3, error) {
	if cfg.Endpoint == "" {
		return nil, errors.New("blobstore.NewS3: Endpoint is required")
	}
	if cfg.Bucket == "" {
		return nil, errors.New("blobstore.NewS3: Bucket is required")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	if cfg.MultipartThreshold == 0 {
		cfg.MultipartThreshold = defaultMultipartThreshold
	}
	if cfg.PartSize == 0 {
		cfg.PartSize = defaultPartSize
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = defaultMaxRetries
	}

	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		),
		config.WithRetryMaxAttempts(cfg.MaxRetries),
	)
	if err != nil {
		return nil, fmt.Errorf("blobstore.NewS3: load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
		o.UsePathStyle = true
		// SDK v2 added always-on input checksums (CRC32) that require
		// the request body be seekable when the endpoint is HTTP (no
		// trailing-checksum chunking). Our import path streams a
		// TeeReader from disk through a sha256 + row counter — that
		// reader is not seekable. WhenRequired matches the pre-update
		// behavior: only send a checksum when an operation requires
		// one (e.g. DeleteObjects). Production deployments still get
		// integrity at the storage layer (S3/MinIO compute ETag).
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	})

	uploader := manager.NewUploader(client, func(u *manager.Uploader) {
		u.PartSize = cfg.PartSize
	})

	return &S3{cfg: cfg, client: client, uploader: uploader}, nil
}

// EnsureBucket creates the configured bucket if absent. Idempotent.
func (s *S3) EnsureBucket(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.cfg.Bucket),
	})
	if err == nil {
		return nil
	}
	if !isBucketNotFound(err) {
		return fmt.Errorf("blobstore.EnsureBucket: head %q: %w", s.cfg.Bucket, err)
	}

	if _, cerr := s.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(s.cfg.Bucket),
	}); cerr != nil {
		// Race: another worker may have created the bucket between our
		// HeadBucket and CreateBucket calls. BucketAlreadyOwnedByYou is
		// success from our perspective.
		var owned *types.BucketAlreadyOwnedByYou
		var exists *types.BucketAlreadyExists
		if errors.As(cerr, &owned) || errors.As(cerr, &exists) {
			return nil
		}
		return fmt.Errorf("blobstore.EnsureBucket: create %q: %w", s.cfg.Bucket, cerr)
	}
	return nil
}

// Put uploads r under key. Delegates to PutMultipart unconditionally:
// the manager.Uploader handles both small and large payloads, and
// crucially does not require a seekable body — our import path streams
// from a non-seekable io.TeeReader. The MultipartThreshold field is
// retained for downstream callers that want to tune part size, but
// the small/large branch was a needless code path that broke on
// non-seekable inputs because the underlying PutObject path signs the
// payload by re-reading.
func (s *S3) Put(ctx context.Context, key string, r io.Reader, size int64) (ObjectRef, error) {
	return s.PutMultipart(ctx, key, r)
}

// PutMultipart forces multipart upload via the manager.Uploader, which
// handles part splitting, concurrency, and resumption on transient
// failures internally.
func (s *S3) PutMultipart(ctx context.Context, key string, r io.Reader) (ObjectRef, error) {
	out, err := s.uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
		Body:   r,
	})
	if err != nil {
		return ObjectRef{}, fmt.Errorf("blobstore.PutMultipart: %q: %w", key, err)
	}
	// manager.Uploader does not surface the final object size, so
	// re-Stat to populate ObjectRef.Size for the caller.
	ref, serr := s.Stat(ctx, key)
	if serr != nil {
		return ObjectRef{}, fmt.Errorf("blobstore.PutMultipart: stat after upload %q: %w", key, serr)
	}
	ref.ETag = aws.ToString(out.ETag)
	return ref, nil
}

// Get returns a streaming reader. Caller must Close.
func (s *S3) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isObjectNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("blobstore.Get: %q: %w", key, err)
	}
	return out.Body, nil
}

// Stat returns object metadata.
func (s *S3) Stat(ctx context.Context, key string) (ObjectRef, error) {
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isObjectNotFound(err) {
			return ObjectRef{}, ErrNotFound
		}
		return ObjectRef{}, fmt.Errorf("blobstore.Stat: %q: %w", key, err)
	}
	return ObjectRef{
		Bucket: s.cfg.Bucket,
		Key:    key,
		Size:   aws.ToInt64(out.ContentLength),
		ETag:   aws.ToString(out.ETag),
	}, nil
}

// List returns objects whose key starts with prefix. maxKeys caps the
// result; pass 0 for the SDK default (1000).
func (s *S3) List(ctx context.Context, prefix string, maxKeys int) ([]ObjectRef, error) {
	in := &s3.ListObjectsV2Input{
		Bucket: aws.String(s.cfg.Bucket),
		Prefix: aws.String(prefix),
	}
	if maxKeys > 0 {
		in.MaxKeys = aws.Int32(int32(maxKeys))
	}
	out, err := s.client.ListObjectsV2(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("blobstore.List: prefix=%q: %w", prefix, err)
	}
	refs := make([]ObjectRef, 0, len(out.Contents))
	for _, obj := range out.Contents {
		refs = append(refs, ObjectRef{
			Bucket: s.cfg.Bucket,
			Key:    aws.ToString(obj.Key),
			Size:   aws.ToInt64(obj.Size),
			ETag:   aws.ToString(obj.ETag),
		})
	}
	return refs, nil
}

// Delete removes key. S3 DeleteObject is idempotent — deleting an
// absent key returns success.
func (s *S3) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("blobstore.Delete: %q: %w", key, err)
	}
	return nil
}

// isBucketNotFound checks for the typed S3 NotFound + NoSuchBucket
// errors. Either may surface from HeadBucket depending on the SDK
// version and endpoint behavior.
func isBucketNotFound(err error) bool {
	var notFound *types.NotFound
	var noSuchBucket *types.NoSuchBucket
	if errors.As(err, &notFound) || errors.As(err, &noSuchBucket) {
		return true
	}
	// Some implementations (including older MinIO releases) return
	// only an APIError with code "NotFound" / "NoSuchBucket" rather
	// than the typed shape — fall back to string matching.
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NotFound", "NoSuchBucket":
			return true
		}
	}
	return false
}

// isObjectNotFound covers HeadObject's *types.NotFound and GetObject's
// *types.NoSuchKey — the SDK uses different typed errors per operation.
func isObjectNotFound(err error) bool {
	var notFound *types.NotFound
	var noSuchKey *types.NoSuchKey
	if errors.As(err, &notFound) || errors.As(err, &noSuchKey) {
		return true
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NotFound", "NoSuchKey":
			return true
		}
	}
	return false
}

// Compile-time assertion that *S3 satisfies Backend.
var _ Backend = (*S3)(nil)
