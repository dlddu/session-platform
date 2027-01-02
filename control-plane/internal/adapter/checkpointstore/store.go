// Package checkpointstore is the durable object store for workload snapshots.
// A pod agent streams its workload's filesystem archive here so it outlives the
// pod and can restore on another node.
package checkpointstore

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// defaultSessionName is the STS role session name when none is configured. It
// tags the assumed-role sessions the control plane opens (visible in CloudTrail).
const defaultSessionName = "session-platform-checkpointer"

// roleSessionDuration needs the checkpointer role's MaxSessionDuration at least
// this long (infrastructure stage2/session-platform.tf).
const roleSessionDuration = 3 * time.Hour

// MinSigningLifetime is how long cached role credentials must still live to be
// handed out, so a URL presigned with them can stay valid that long.
const MinSigningLifetime = 2 * time.Hour

// The cache reports Expires this much earlier than the real expiry.
const credentialsExpiryWindow = MinSigningLifetime + 5*time.Minute

// defaultPrefix is the key prefix under which archives are stored.
const defaultPrefix = "checkpoints"

// Config configures the S3 checkpoint store.
type Config struct {
	Bucket  string // target S3 bucket (required)
	Region  string // AWS region (required)
	RoleARN string // IAM role to assume for bucket access; empty uses the
	// ambient credentials directly (instance profile / IRSA / static env keys —
	// the last is how the S3-compatible e2e backend authenticates).
	Prefix      string // key prefix for archives (default "checkpoints")
	SessionName string // STS role session name (default defaultSessionName)
	Endpoint    string // S3-compatible endpoint (e.g. MinIO); empty = AWS S3
}

// objectAPI is the minimal S3 surface S3 uses. *s3.Client satisfies it; tests
// inject a fake so the store logic runs without real AWS.
type objectAPI interface {
	PutObject(ctx context.Context, in *s3.PutObjectInput, opts ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	GetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	HeadObject(ctx context.Context, in *s3.HeadObjectInput, opts ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	ListObjectsV2(ctx context.Context, in *s3.ListObjectsV2Input, opts ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
	DeleteObject(ctx context.Context, in *s3.DeleteObjectInput, opts ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
}

// S3 stores and retrieves workload snapshots in an S3 bucket and satisfies the
// shared archive.CheckpointStore contract.
type S3 struct {
	api    objectAPI
	bucket string
	prefix string
	// auto signs the automatic-archive upload URLs (auto_archive.go); nil in
	// a store built over an injected API without one.
	auto *autoArchiveSigner
}

// NewS3 builds an S3 store whose client assumes Config.RoleARN via STS over the
// ambient credential chain. Building it makes no network call — credentials are
// resolved lazily on the first S3 request.
func NewS3(ctx context.Context, cfg Config) (*S3, error) {
	if cfg.Bucket == "" || cfg.Region == "" {
		return nil, fmt.Errorf("checkpoint S3 store needs bucket and region (got bucket=%q region=%q)",
			cfg.Bucket, cfg.Region)
	}

	base, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.Region))
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}

	if cfg.RoleARN != "" {
		// Cache the temporary credentials so they are reused until they near expiry.
		sessionName := cfg.SessionName
		if sessionName == "" {
			sessionName = defaultSessionName
		}
		base.Credentials = roleCredentials(sts.NewFromConfig(base), cfg.RoleARN, sessionName)
	}

	endpoint := func(o *s3.Options) {
		if cfg.Endpoint != "" {
			// An S3-compatible backend (MinIO in the e2e SUT): address the bucket
			// as a path rather than a virtual host, since these endpoints have no
			// per-bucket DNS.
			o.BaseEndpoint = aws.String(cfg.Endpoint)
			o.UsePathStyle = true
		}
	}
	client := s3.NewFromConfig(base, endpoint)
	store := newWithAPI(client, cfg.Bucket, cfg.Prefix)
	store.auto = newAutoArchiveSigner(base, endpoint)
	return store, nil
}

func roleCredentials(client stscreds.AssumeRoleAPIClient, roleARN, sessionName string) *aws.CredentialsCache {
	provider := stscreds.NewAssumeRoleProvider(client, roleARN, func(o *stscreds.AssumeRoleOptions) {
		o.RoleSessionName = sessionName
		o.Duration = roleSessionDuration
	})
	return aws.NewCredentialsCache(provider, func(o *aws.CredentialsCacheOptions) {
		o.ExpiryWindow = credentialsExpiryWindow
	})
}

// newWithAPI builds an S3 store over an injected object API (tests).
func newWithAPI(api objectAPI, bucket, prefix string) *S3 {
	p := strings.Trim(prefix, "/")
	if p == "" {
		p = defaultPrefix
	}
	return &S3{api: api, bucket: bucket, prefix: p}
}

// Bucket reports the bucket the store writes to (for logging).
func (s *S3) Bucket() string { return s.bucket }

// Put uploads the archive read from r under key (joined with the configured
// prefix), recording writer on the object, and returns its durable s3:// ref.
//
// The archive arrives as an unseekable stream of unknown length — the pod agent
// produces it while archiving — which S3 cannot take directly: the SDK needs a
// seekable body to compute the request checksum and Content-Length, and its
// fallback (trailing checksums over an aws-chunked body) requires TLS. So spool
// the stream to a temp file first and upload that.
func (s *S3) Put(ctx context.Context, key, writer string, r io.Reader) (string, error) {
	full := s.key(key)

	spool, err := os.CreateTemp("", "checkpoint-*.tar")
	if err != nil {
		return "", fmt.Errorf("spool checkpoint archive: %w", err)
	}
	defer func() {
		spool.Close()
		os.Remove(spool.Name())
	}()
	if _, err := io.Copy(spool, r); err != nil {
		return "", fmt.Errorf("spool checkpoint archive to %s: %w", spool.Name(), err)
	}
	if _, err := spool.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("rewind spooled archive %s: %w", spool.Name(), err)
	}

	if _, err := s.api.PutObject(ctx, &s3.PutObjectInput{
		Bucket:   aws.String(s.bucket),
		Key:      aws.String(full),
		Body:     spool,
		Metadata: writerMetadata(writer),
	}); err != nil {
		return "", fmt.Errorf("put s3://%s/%s: %w", s.bucket, full, err)
	}
	return "s3://" + s.bucket + "/" + full, nil
}

// Get opens the archive at ref (an s3:// URI) for reading, with the object's
// writer metadata. The caller closes the returned reader.
func (s *S3) Get(ctx context.Context, ref string) (io.ReadCloser, string, error) {
	bucket, key, err := parseRef(ref)
	if err != nil {
		return nil, "", err
	}
	out, err := s.api.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, "", fmt.Errorf("get %s: %w", ref, err)
	}
	return out.Body, out.Metadata[writerMetadataKey], nil
}

// key joins the configured prefix with a per-archive key.
func (s *S3) key(key string) string {
	return s.prefix + "/" + strings.TrimPrefix(key, "/")
}

// parseRef splits an s3://bucket/key URI into its parts.
func parseRef(ref string) (bucket, key string, err error) {
	const scheme = "s3://"
	if !strings.HasPrefix(ref, scheme) {
		return "", "", fmt.Errorf("not an s3 ref: %q", ref)
	}
	rest := ref[len(scheme):]
	i := strings.IndexByte(rest, '/')
	if i <= 0 || i >= len(rest)-1 {
		return "", "", fmt.Errorf("malformed s3 ref (want s3://bucket/key): %q", ref)
	}
	return rest[:i], rest[i+1:], nil
}
