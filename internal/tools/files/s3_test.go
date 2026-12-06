package files_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/ReidMason/toolshed/internal/tools/files"
)

const (
	testAccessKey = "testaccess"
	testSecretKey = "testsecretkey"
	testBucket    = "toolshed-test"
)

func newS3Store(t *testing.T) *files.S3Store {
	t.Helper()
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "rustfs/rustfs:latest",
			Env:          map[string]string{"RUSTFS_ACCESS_KEY": testAccessKey, "RUSTFS_SECRET_KEY": testSecretKey},
			ExposedPorts: []string{"9000/tcp"},
			WaitingFor:   wait.ForHTTP("/health").WithPort("9000/tcp").WithStartupTimeout(60 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Skipf("S3-compatible container unavailable: %v", err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(c) })
	endpoint, err := c.PortEndpoint(ctx, "9000/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	cfg := files.S3Config{Endpoint: endpoint, Bucket: testBucket, AccessKey: testAccessKey, SecretKey: testSecretKey}
	deadline := time.Now().Add(60 * time.Second)
	for {
		s, err := files.NewS3Store(ctx, cfg)
		if err == nil {
			return s
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
	}
}

func TestS3StoreRoundTrip(t *testing.T) {
	s := newS3Store(t)
	ctx := context.Background()

	size, err := s.Put(ctx, "b1/0", strings.NewReader("hello"))
	if err != nil || size != 5 {
		t.Fatalf("put: size=%d err=%v", size, err)
	}
	rc, err := s.Get(ctx, "b1/0")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	rc.Close()
	if string(got) != "hello" {
		t.Fatalf("got %q", got)
	}

	if err := s.Delete(ctx, "b1/0", "never-existed"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if rc, err := s.Get(ctx, "b1/0"); err == nil {
		rc.Close()
		t.Fatal("expected error getting deleted object")
	}
}

func TestS3StoreStreamsLargeUnknownLengthUpload(t *testing.T) {
	s := newS3Store(t)
	ctx := context.Background()
	data := bytes.Repeat([]byte("0123456789abcdef"), 2<<20) // 32 MiB, forces multipart
	size, err := s.Put(ctx, "big", io.MultiReader(bytes.NewReader(data)))
	if err != nil || size != int64(len(data)) {
		t.Fatalf("put: size=%d err=%v", size, err)
	}
	rc, err := s.Get(ctx, "big")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	got, _ := io.ReadAll(rc)
	if !bytes.Equal(got, data) {
		t.Fatal("round trip mismatch")
	}
}

func TestS3StoreDeleteMany(t *testing.T) {
	s := newS3Store(t)
	ctx := context.Background()
	for _, k := range []string{"x/0", "x/1", "x/2"} {
		if _, err := s.Put(ctx, k, strings.NewReader("d")); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Delete(ctx, "x/0", "x/1", "x/2"); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"x/0", "x/1", "x/2"} {
		if rc, err := s.Get(ctx, k); err == nil {
			rc.Close()
			t.Fatalf("%s still exists", k)
		}
	}
}
