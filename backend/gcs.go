package backend

import (
	"context"
	"fmt"
	"io"

	"gosocialai/constants"

	"cloud.google.com/go/storage"
)

var (
    GCSBackend *GoogleCloudStorageBackend
)

type GoogleCloudStorageBackend struct {
    client *storage.Client
    bucket string
}

func InitGCSBackend() {
    client, err := storage.NewClient(context.Background())
    if err != nil {
        panic(err)
    }

    GCSBackend = &GoogleCloudStorageBackend{
        client: client,
        bucket: constants.GCS_BUCKET,
    }
    fmt.Println("GCS is initialized")
}

// file + objectName => url + error
// io Reader is an interface, it can be replaced by MultipartFile but it'll be narrower
func (backend *GoogleCloudStorageBackend) SaveToGCS(r io.Reader, objectName string) (string, error) {
	ctx := context.Background()
    object := backend.client.Bucket(backend.bucket).Object(objectName) // bucket placeholder

	// uplolad the file
    wc := object.NewWriter(ctx)
    if _, err := io.Copy(wc, r); err != nil {
        return "", err
    }

    if err := wc.Close(); err != nil {
        return "", err
    }

	// set up access control list: all users have read access
	// on google cloud, we changed access control to fine-grained so we can do this
	if err := object.ACL().Set(ctx, storage.AllUsers, storage.RoleReader); err != nil {
        return "", err
    }

	// get url
	attrs, err := object.Attrs(ctx)
    if err != nil {
        return "", err
    }
	fmt.Printf("File is saved to GCS: %s\n", attrs.MediaLink)
	return attrs.MediaLink, nil
}