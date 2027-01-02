package checkpointstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// DeleteSessionObjects removes the session's manifest and every archive kept
// for it. In a versioned bucket the objects become noncurrent versions, which
// the bucket's lifecycle rule expires (infrastructure stage1/s3.tf).
func (s *S3) DeleteSessionObjects(ctx context.Context, id string) error {
	// The id ends each prefix below, so a short one would match other sessions.
	if !session.ValidSessionID(id) {
		return fmt.Errorf("delete objects of malformed session id %q", id)
	}
	// Manifest first: if the rest fails, recover answers not found instead of
	// bringing back a session whose archive is gone.
	if err := s.deleteObject(ctx, s.key(manifestKey(id))); err != nil {
		return err
	}
	var errs []error
	for _, prefix := range sessionArchivePrefixes(id) {
		errs = append(errs, s.deletePrefix(ctx, s.key(prefix)))
	}
	return errors.Join(errs...)
}

// sessionArchivePrefixes covers the current layout and the two that archives
// written before one key per session still sit under: by pod, and auto/.
func sessionArchivePrefixes(id string) []string {
	return []string{"sessions/" + id + "/", "sess-" + id, "auto/" + id + "/"}
}

func (s *S3) deletePrefix(ctx context.Context, prefix string) error {
	pages := s3.NewListObjectsV2Paginator(s.api, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("list s3://%s/%s: %w", s.bucket, prefix, err)
		}
		for _, object := range page.Contents {
			if err := s.deleteObject(ctx, aws.ToString(object.Key)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *S3) deleteObject(ctx context.Context, key string) error {
	if _, err := s.api.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}); err != nil {
		return fmt.Errorf("delete s3://%s/%s: %w", s.bucket, key, err)
	}
	return nil
}
