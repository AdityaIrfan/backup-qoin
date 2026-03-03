package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

func splitFile(filePath string, chunkSize int64) (uint64, int64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get file info: %v", err)
	}

	totalPartsNum := uint64(fileInfo.Size() / chunkSize)
	if fileInfo.Size()%chunkSize != 0 {
		totalPartsNum++
	}

	for i := uint64(0); i < totalPartsNum; i++ {
		partFileName := fmt.Sprintf("%s_part_%d", filepath.Base(filePath), i)
		partFile, err := os.Create(partFileName)
		if err != nil {
			return 0, 0, fmt.Errorf("failed to create part file: %v", err)
		}
		defer partFile.Close()

		_, err = io.CopyN(partFile, file, chunkSize)
		if err != nil && err != io.EOF {
			return 0, 0, fmt.Errorf("failed to write chunk: %v", err)
		}
		fmt.Printf("Created %s\n", partFileName)
	}
	return totalPartsNum, fileInfo.Size(), nil
}

func mergeFiles(partsDir, outputFile string, totalParts uint64) error {
	output, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %v", err)
	}
	defer output.Close()

	for i := uint64(0); i < totalParts; i++ {
		partFileName := fmt.Sprintf("%s_part_%d", partsDir, i)
		partFile, err := os.Open(partFileName)
		if err != nil {
			return fmt.Errorf("failed to open part file: %v", err)
		}
		defer partFile.Close()

		_, err = io.Copy(output, partFile)
		if err != nil {
			return fmt.Errorf("failed to copy part file to output: %v", err)
		}
	}
	return nil
}

func main() {
	fileName := "image.jpg"

	mbSize := 0.5
	chunkSize := int64(mbSize * 1024 * 1024) //  MB

	// totalParts, totalFileSize, err := splitFile(fileName, chunkSize)
	totalParts, totalFileSize, err := splitFile(fileName, chunkSize)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("File split successfully")
	}
	fmt.Println(totalFileSize)

	go func() {
		outputFile := "crisis-merged.mp4"

		err = mergeFiles(fileName, outputFile, totalParts)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Println("Files merged successfully")
		}
	}()

	uploadId := ulid.Make().String()
	chunkUplaod(
		uploadId,
		fileName,
		totalParts,
		totalFileSize,
		fileName,
		"qtbucket1",
		"chunktest/path1")
}

func chunkUplaod(
	uploadId string,
	baseFileName string,
	totalParts uint64,
	totalFileSize int64,
	fileName string,
	bucket string,
	path string) {

	var wg sync.WaitGroup
	wg.Add(int(totalParts))

	timeUpload := time.Now()
	for part := 0; part < int(totalParts); part++ {
		go func(part int, wg *sync.WaitGroup) {
			defer wg.Done()
			timeStart := time.Now()

			// Create a buffer to hold the form data
			var requestBody bytes.Buffer
			// Create a multipart writer for the buffer
			writer := multipart.NewWriter(&requestBody)

			// Add form fields
			writer.WriteField("upload_id", uploadId)
			writer.WriteField("chunk_number", fmt.Sprintf("%d", part+1))
			writer.WriteField("total_chunks", fmt.Sprintf("%d", totalParts))
			writer.WriteField("total_file_size", fmt.Sprintf("%d", totalFileSize))
			writer.WriteField("file_name", "v2-"+fileName)
			writer.WriteField("bucket", bucket)
			writer.WriteField("path", path)

			// Open the file you want to upload
			// fileName := fmt.Sprintf("%s_part_%v", baseFileName, part)
			fileName := fmt.Sprintf("%s_part_0", baseFileName)
			file, err := os.Open(fileName)
			if err != nil {
				fmt.Printf("Error opening file: %v\n", err)
				return
			}
			defer file.Close()

			// Create a form file field
			fileField, err := writer.CreateFormFile("chunk_data", fileName)
			if err != nil {
				fmt.Printf("Error creating form file: %v\n", err)
				return
			}

			// Copy the file into the form file field
			_, err = io.Copy(fileField, file)
			if err != nil {
				fmt.Printf("Error copying file: %v\n", err)
				return
			}

			// Close the multipart writer to finalize the body
			writer.Close()

			// URL to send the POST request
			// url := "http://localhost:9801/api/v3/upload/chunk"
			url := "https://staging-saas-apipg.qoin.id/workspace/v3/upload/chunk"
			// Create a new POST request with the multipart form data
			req, err := http.NewRequest("POST", url, &requestBody)
			if err != nil {
				fmt.Printf("Error creating request: %v\n", err)
				return
			}

			// Set the content type to multipart/form-data with the boundary
			req.Header.Set("Content-Type", writer.FormDataContentType())

			fmt.Println()

			Do(req, timeStart)
		}(part, &wg)

	}

	wg.Wait()

	fmt.Println("===== TIME UPLOAD ALL FILES : ", time.Since(timeUpload))
}

func Do(req *http.Request, timeStart time.Time) {
	// tokenV2 := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJDbGllbnRJZCI6MTI0LCJFbWFpbCI6IiIsIkV4cGlyZWQiOiIyMDI0LTA5LTAzIDE2OjMwOjI5IiwiRXhwb3NlUGVybWlzc2lvbiI6dHJ1ZSwiRnVsbG5hbWUiOiJSYW5keSIsIlBlcm1pc3Npb24iOlsic2FhczptaWRkbGV3YXJlcmVxdWVzdDppbiIsInNhYXM6bWlkZGxld2FyZXJlcXVlc3Q6b3V0Iiwic2FhczpwbGF0Zm9ybTpwcm9maWxlOmRldGFpbCIsInNhYXM6cGxhdGZvcm06cHJvZmlsZTp1cGRhdGUiLCJzYWFzOnBsYXRmb3JtOnByb2ZpbGU6ZGVsZXRlIiwic2FhczpjbGllbnR3b3Jrc3BhY2U6dXBsb2FkIiwic2FhczpjbGllbnR3b3Jrc3BhY2U6ZG93bmxvYWQiXSwiUGhvbmUiOiI2MjgyMTM3ODQ4NDg0IiwiUGxhdGZvcm1TY29wZSI6InB1YmxpYyIsIlJvbGUiOiJNaWQgQXV0b21hdGlvbiBSb2xlIiwiUm9sZVR5cGUiOiJwbGF0Zm9ybSIsIlNvdXJjZSI6InBsYXRmb3JtIiwiVXNlcklkIjoxMDgxNDMsIlVzZXJuYW1lIjoiIn0.j4tnzpg191tFaFgd5Y_PxrAOCPBb-m8r3C6LHclZMLkLI8YgHH58Y5LtPkpy1mcZ8PX0PYxH_dKHXeGVED7J3M2Sg-cC0VtnX8DZcKpcnH1t9hwFceoK-bxSorKi6hkvE4fnxCBEAqt536QcDt8pyb9FUXiNcK7dfSdDA5pM6Do"
	tokenV3 := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJDbGllbnRJZCI6MTI0LCJFbWFpbCI6IiIsIkV4cGlyZWQiOiIyMDI0LTA5LTA2IDE3OjMxOjE0IiwiRXhwb3NlUGVybWlzc2lvbiI6dHJ1ZSwiRnVsbG5hbWUiOiJSYW5keSIsIlBlcm1pc3Npb24iOlsic2FhczptaWRkbGV3YXJlcmVxdWVzdDppbiIsInNhYXM6bWlkZGxld2FyZXJlcXVlc3Q6b3V0Iiwic2FhczpwbGF0Zm9ybTpwcm9maWxlOmRldGFpbCIsInNhYXM6cGxhdGZvcm06cHJvZmlsZTp1cGRhdGUiLCJzYWFzOnBsYXRmb3JtOnByb2ZpbGU6ZGVsZXRlIiwic2FhczpjbGllbnR3b3Jrc3BhY2U6dXBsb2FkIiwic2FhczpjbGllbnR3b3Jrc3BhY2U6ZG93bmxvYWQiXSwiUGhvbmUiOiI2MjgyMTM3ODQ4NDg0IiwiUGxhdGZvcm1TY29wZSI6InB1YmxpYyIsIlJvbGUiOiJNaWQgQXV0b21hdGlvbiBSb2xlIiwiUm9sZVR5cGUiOiJwbGF0Zm9ybSIsIlNvdXJjZSI6InBsYXRmb3JtIiwiVXNlcklkIjoxMDgxNDMsIlVzZXJuYW1lIjoiIn0.V2M1SmJMa3NISVVLNTV0cWk2d1N5S3ZkMFI1cmx2c0d3MGZHR3B5TFA2T2E5ZU9YMG5qVWFIeUFrWkdPN3hxM2xBOWtrOFRXOUoxUUxzSXQ3YXk1YXR3VVp0TU1yaDhZbXpMazRwbStySTQrUVcwRUZ5TjJ4VkgrcEVXaWRhOWphbGU4cXRDZEZlMVZadGdiSXBuZFNNOVlQRm40cWtEYWcrTk1rUTJCMUd5d1h2L3l0UmNBcEErYWE0Y21Yc2haY0p6N0p4dlZoUTRndWxLVHVnMHNsOGxSaHNiSnZ5clU3cWxHVHh1K211RUhpckt5RkZ2UDVPQVAvcXFacUlDZ0g4VXBRWVZtSEJXZUhzR1hoNG4rck9ySmwxamczR0QxSm4vTTVxV1E4ZUVtQUhkMVBGU0JNS2RGdHQ3N3liOEg4b09LRUQ0cjdjd0lOem5FbTlyemVnPT0"
	req.Header.Set("Authorization", "Bearer "+tokenV3)
	req.Header.Set("Platformkey", "ce2ddef0dfee46710587beb428f55a933536c1de08abb8bc941ef0271bb2a3ca5d7e35ce7a7bbfba7cdec41a964f852b02fb4c39054702e8279423857567195eee7c836defe03bb07644bee01b4da8a738c997a86279b0c7d333a8abd3a8101c556e6e1f9ec864d9c223f68a8b4de04b1a628e1558ed1b934955b6051b0cb5b8799d4ce9747ae211b851eafca4c5bd151d94823ad222e710f9a7e74fbe6ffed0e27da7fcc83085668cd9dc11bdbbbf747acae6618bf89aefc1181be5e59044d9f8a1748ca5ea4e703306e3f3a66cd8a5c0e0c4bb25426b29e2a55f9ef96b0fe24e4e7d6cfa6786b48798b9b79d67af57d84408ed24bc948d67a323bd55362e5a63351a398365c491fc9c7b22c1e40d2bec080e6dc1f206611d666baaacb2e1b82e445cf80c6f9ca4c7e6dee49788301b42b489cc5a06956f9c128d2fb583ce636beb6c4f96e412aa1f16208c45ac1b57c0819e0122a27972eab122d387b9287779f05d373239c5210489854a2ea17770b6eecc7cbacf932aecb17cecadf94e0f4d0c09e8d1a38268a4db572a26006ae996352ffa33fee9d2d2df5520692d0f7cbe32f1028bb25ebb6fd52f357ec30c4b6e32525c2a93ebf9e7b87f406e6ea73469ceda31072ae24f4a3a3aeebdfdd4e8b44797c264839531e81743cfd94237845ec4fd1e6433d6cd0797e1ddda9c157a584911f4b95b5d6ff6d404f9321278183486c7052a4c64fc76906d68065cbf0de57e1e759868c7427a1367ab8555bcca30b97e")

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var response = make(map[string]interface{})
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Println("ERROR => " + err.Error())
	} else {
		fmt.Println("=== RESPONSE ==== TIME : ", time.Since(timeStart).Seconds())
		for key, value := range response {
			fmt.Printf("%s : %v\n", key, value)
		}
	}
}
