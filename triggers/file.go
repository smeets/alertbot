package triggers

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Options configures S3 access for the file trigger. Zero-value fields fall
// back to the standard AWS environment (env vars, shared config, instance
// role, default endpoint).
type S3Options struct {
	AccessKey string
	SecretKey string
	Endpoint  string
}

// File is a Rule that, on a schedule, reports a problem when a file is
// missing or its last modified time is older than MaxAge. Path is either a
// local filesystem path or an S3 object in the form s3://bucket/key.
type File struct {
	Path   string
	MaxAge time.Duration
	S3     S3Options

	sched       schedule
	bucket, key string // set when Path is an S3 object

	s3Once sync.Once
	s3     *s3.Client
	s3Err  error
	// headObject is stubbed in tests; nil means a real S3 HeadObject call.
	headObject func(ctx context.Context, bucket, key string) (time.Time, error)
}

// NewFile validates path and options and returns a File rule.
func NewFile(path string, maxAge time.Duration, s3opts S3Options, scheduleExpr string) (*File, error) {
	sched, err := parseSchedule(scheduleExpr)
	if err != nil {
		return nil, err
	}
	if (s3opts.AccessKey == "") != (s3opts.SecretKey == "") {
		return nil, fmt.Errorf("s3 access_key and secret_key must be set together")
	}
	f := &File{Path: path, MaxAge: maxAge, S3: s3opts, sched: sched}
	if strings.HasPrefix(path, "s3://") {
		bucket, key, ok := strings.Cut(strings.TrimPrefix(path, "s3://"), "/")
		if !ok || bucket == "" || key == "" {
			return nil, fmt.Errorf("invalid s3 path %q: must be s3://bucket/key", path)
		}
		f.bucket, f.key = bucket, key
	}
	return f, nil
}

func (f *File) Next(t time.Time) time.Time {
	return f.sched.Next(t)
}

func (f *File) Fire(ctx context.Context) (Result, error) {
	if f.bucket != "" {
		return f.fireS3(ctx)
	}
	info, err := os.Stat(f.Path)
	if err != nil {
		return Result{Problem: true, Message: fmt.Sprintf("stat %s: %v", f.Path, err)}, nil
	}
	return f.checkAge(info.ModTime()), nil
}

func (f *File) fireS3(ctx context.Context) (Result, error) {
	head := f.headObject
	if head == nil {
		head = f.s3Head
	}
	mod, err := head(ctx, f.bucket, f.key)
	if err != nil {
		return Result{Problem: true, Message: fmt.Sprintf("head %s: %v", f.Path, err)}, nil
	}
	return f.checkAge(mod), nil
}

func (f *File) s3Head(ctx context.Context, bucket, key string) (time.Time, error) {
	f.s3Once.Do(func() {
		var loadOpts []func(*awsconfig.LoadOptions) error
		if f.S3.AccessKey != "" {
			loadOpts = append(loadOpts, awsconfig.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(f.S3.AccessKey, f.S3.SecretKey, "")))
		}
		cfg, err := awsconfig.LoadDefaultConfig(ctx, loadOpts...)
		if err != nil {
			f.s3Err = fmt.Errorf("load aws config: %w", err)
			return
		}
		f.s3 = s3.NewFromConfig(cfg, func(o *s3.Options) {
			if f.S3.Endpoint != "" {
				o.BaseEndpoint = aws.String(f.S3.Endpoint)
				// Custom endpoints (e.g. MinIO) generally require path-style
				// addressing instead of virtual-host bucket DNS.
				o.UsePathStyle = true
			}
		})
	})
	if f.s3Err != nil {
		return time.Time{}, f.s3Err
	}

	out, err := f.s3.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		return time.Time{}, err
	}
	if out.LastModified == nil {
		return time.Time{}, fmt.Errorf("object has no last modified time")
	}
	return *out.LastModified, nil
}

func (f *File) checkAge(mod time.Time) Result {
	age := time.Since(mod)
	if age > f.MaxAge {
		return Result{
			Problem: true,
			Message: fmt.Sprintf("%s last modified %s ago (max age %s)", f.Path, age.Round(time.Second), f.MaxAge),
		}
	}
	return Result{}
}
