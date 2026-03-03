package helpers

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Minio struct {
	mClient *minio.Client
}

// Initiate New Minio Client
func (m *Minio) NewClient() {
	var err error
	endpoint := os.Getenv("MINIO_SERVER")
	accessKeyID := os.Getenv("MINIO_ACCESS_KEY")
	secretAccessKey := os.Getenv("MINIO_SECRET_KEY")
	useSSL := false
	if os.Getenv("MINIO_SSL") == "true" {
		useSSL = true
	}

	// Initialize minio client object.
	m.mClient, err = minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalln(err)
	}
}

func (m *Minio) Upload(objectName string, file []byte) (exist bool, err error) {
	start := time.Now()
	log.Println("============== START MINIO UPLOAD =============")
	bucket := os.Getenv("MINIO_BUCKET")
	exists, err := m.mClient.BucketExists(context.Background(), bucket)
	if err != nil || !exists {
		fmt.Println(err, exist)
		return exists, err
		// return c.JSON(http.StatusBadRequest, Response{Code: http.StatusBadRequest, Status: "Bad Reqeust", Message: "Bad Request, Bucket Not Found ", Data: nil})
	}

	var contentType string = "application/text"

	objectNameSplit := strings.Split(objectName, ".")

	if len(objectNameSplit) > 0 {
		switch objectNameSplit[len(objectNameSplit)-1] {
		case "json":
			contentType = "application/json"
		case "xlsx":
			contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		}
	}

	go func() {
		// Upload the zip file with FPutObject
		info, err := m.mClient.PutObject(context.Background(), bucket, objectName, bytes.NewReader(file), int64(len(file)), minio.PutObjectOptions{ContentType: contentType})
		if err != nil {
			log.Fatalln(err)
		}
		log.Printf("Successfully uploaded %s of size %d\n", objectName, info.Size)
		elapsed := time.Since(start)
		log.Printf("============== END MINIO UPLOAD : %v =============", elapsed)
	}()

	return exists, err
}

func (m *Minio) Download(bucket, objectName string) (*minio.Object, error) {
	start := time.Now()
	log.Println("============== START MINIO DOWNLOAD =============")
	object, err := m.mClient.GetObject(context.Background(), bucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	log.Printf("Successfully get data from %s", objectName)
	elapsed := time.Since(start)
	log.Printf("============== END MINIO DOWNLOAD : %v =============", elapsed)

	return object, err
}

func (m *Minio) DeleteFile(bucket, objectName string) error {
	err := m.mClient.RemoveObject(context.Background(), bucket, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return err
	}
	log.Printf("Successfully deleted %s", objectName)

	return err
}

func (m *Minio) PresignedGetObject(bucket, objectName string) (*url.URL, error) {
	start := time.Now()
	log.Println("============== START MINIO PresignedGetObject =============")
	object, err := m.mClient.PresignedGetObject(context.Background(), bucket, objectName, time.Duration(time.Hour*24), nil)
	if err != nil {
		return nil, err
	}
	log.Printf("Successfully get data from %s", objectName)
	elapsed := time.Since(start)
	log.Printf("============== END MINIO PresignedGetObject : %v =============", elapsed)

	return object, err
}
