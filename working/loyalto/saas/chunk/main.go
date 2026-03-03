package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
)

const chunkSize = 0.5 * 1024 * 1024 // 0.5MB per chunk

type request struct {
	UploadId      string      `form:"upload_id"`
	ChunkNumber   string      `form:"chunk_number"`
	TotalChunks   string      `form:"total_chunks"`    // total files per source
	TotalFileSize string      `form:"total_file_size"` // total file size per source
	Filename      string      `form:"file_name"`
	ChunkData     interface{} `form:"chunk_data"`
	SourceNumber  string      `form:"source_number"`
	TotalSources  string      `form:"total_sources"`
}

type info struct {
	TotalParts int
	TotalSize  int64
	Parts      []string
}

// SplitFile membagi file menjadi beberapa bagian
func SplitFile(filePath string, chunkSize int, ext string) (*info, error) {
	file, err := os.Open(fmt.Sprintf("%s.%s", filePath, ext))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return nil, err
	}

	fmt.Println("file size in bytes : ", fileInfo.Size())

	totalParts := fileInfo.Size() / int64(chunkSize)
	if fileInfo.Size()%int64(chunkSize) > 0 {
		totalParts++
	}
	fmt.Println("total file parts : ", totalParts)

	buffer := make([]byte, chunkSize)
	index := 0
	parts := []string{}

	for {
		bytesRead, err := file.Read(buffer)
		if err != nil && err != io.EOF {
			return nil, err
		}
		if bytesRead == 0 {
			break
		}

		chunkFileName := fmt.Sprintf("%s.part%d", filePath, index)
		parts = append(parts, chunkFileName)
		chunkFile, err := os.Create(chunkFileName)
		if err != nil {
			return nil, err
		}
		defer chunkFile.Close()

		_, err = chunkFile.Write(buffer[:bytesRead])
		if err != nil {
			return nil, err
		}

		fmt.Println("Created:", chunkFileName)
		index++
	}

	return &info{
		TotalParts: index,
		TotalSize:  fileInfo.Size(),
		Parts:      parts,
	}, nil
}

// MergeFiles menggabungkan file yang sudah dipecah menjadi satu file utuh
func MergeFiles(basePath string, totalParts int, outputPath string, ext string) error {
	outFile, err := os.Create(fmt.Sprintf("%s.%s", outputPath, ext))
	if err != nil {
		return err
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)

	for i := 0; i < totalParts; i++ {
		chunkFileName := fmt.Sprintf("%s.part%d", basePath, i)
		chunkFile, err := os.Open(chunkFileName)
		if err != nil {
			return err
		}
		defer chunkFile.Close()

		_, err = io.Copy(writer, chunkFile)
		if err != nil {
			return err
		}
	}

	return writer.Flush()
}

// var baseDomain = "https://staging-saas-apipg.qoin.id"

var baseDomain = "http://localhost:9550/api/v1"

func main() {
	token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJDbGllbnRJZCI6MTg5LCJFbWFpbCI6ImFsZmFyZXN0YSsxQHFvaW4uaWQiLCJFeHBpcmVkIjoiMjAyNS0wMy0xNyAxMjo0MDoxOSIsIkZ1bGxuYW1lIjoiQWxmYXJlc3RhIFVwZGF0ZSIsIk1lcmNoYW50SWQiOjAsIlBob25lIjoiNjI0NDQ0NDQ0NDQiLCJSb2xlIjoiQ2xpZW50cyBRb2luIFNlcnZpY2VzIiwiUm9sZVR5cGUiOiJjbGllbnRzIiwiU291cmNlIjoid2ViIiwiVXNlcklkIjo0MTAsIlVzZXJuYW1lIjoiYWxmYXJlc3RhY29iYSJ9.dmF1bHQ6djE6R1JONnA3QW9ENTlLVStqZ2RDQ2VPMjhoeW5rZlozTWJtdXV4U2tiWFFKU1JzR09tMDdsVmRFbEFycEw2bmNTejhmSlc0ektDWEVQQ0xhV08wcHhZVlVBRW5ER0U1QVIrb21hMmwyV3hWWWx5OTRpUGplQnZCUjlITDdJUWdsa3Q3UnAzT0NjVVhGUFZuVkZxcGdjbGh2QWtkbW5CVnhEbFB4WmlwajNUWWh1UFAvS1AvQUhWeTJ2bGt2OXdaQVhXUDVZOUxEOGpUZXJzalVYNkhTWEhndU1KSDdFYkNVOFRudkNuUmNITG9ZNkg2dHhUT2Vic1kyUkp0a3RZNmF3d2FKNXFPU1VrQUNlZXpHbUQvU1U1bC8yVGhpNWM1T3BaZ2JHZkgwMEhVVUJOdWxrU0lteURxY2E5eWVSdklaUEVJdWFWaXVtaHhlQlN4VWt3MTlwZ2R3PT0"
	// files := []string{"Book1 1", "Book2 1"}
	files := []string{"Sample Rekon QoinService 4 Data (Hub) New 1", "Sample Rekon QoinService 4 Data (Rintis) New 1"}

	ticketId, ok := generateTicketId("test upload chunk localhost", token)
	// ok := true
	// ticketId := "0FE2C01C-6D9D-4FC0-83BF-AEE39F7BCED6"
	if ok {
		for index, file := range files {
			filePath := file            // Ubah dengan path file yang ingin dibagi
			outputPath := "merged_file" // Path hasil penggabungan kembali
			ext := "xlsx"

			fmt.Println("Splitting file...")
			info, err := SplitFile(filePath, chunkSize, ext)
			if err != nil {
				fmt.Println("Error splitting file:", err)
				return
			}

			fmt.Println("Merging file...")
			err = MergeFiles(filePath, info.TotalParts, outputPath, ext) // Ubah 5 sesuai dengan jumlah part yang dibuat
			if err != nil {
				fmt.Println("Error merging file:", err)
				return
			}

			send(ticketId, index+1, fmt.Sprintf("%s.%s", filePath, ext), info, token)
		}
	}
}

// return ticket id
func generateTicketId(title, token string) (string, bool) {
	request := map[string]interface{}{
		"Title": title,
	}

	requestJson, _ := json.Marshal(request)

	httpRequest, err := http.NewRequest(http.MethodPost, baseDomain+"/reconcile/chunks/ticket", bytes.NewReader(requestJson))
	if err != nil {
		fmt.Println("error -> failed to initiate http request : " + err.Error())
		return "", false
	}

	httpRequest.Header.Set("Accept", "application/json")
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	response, err := client.Do(httpRequest)
	if err != nil {
		fmt.Println("error -> failed to send http : " + err.Error())
		return "", false
	}
	defer response.Body.Close()

	data := map[string]interface{}{}
	json.NewDecoder(response.Body).Decode(&data)

	if response.StatusCode != http.StatusOK {
		fmt.Printf("failed to generate ticket id : ")
		fmt.Println("Status Code : ", response.StatusCode)
		for key, value := range data {
			fmt.Printf("%s : %v\n", key, value)
		}

		return "", false
	}

	ticketId := data["Data"].(map[string]interface{})["TicketId"].(string)
	fmt.Println("TICKET ID : ", ticketId)
	fmt.Println()

	return ticketId, true
}

func send(uploadId string, sourceNumber int, filename string, info *info, token string) {
	fmt.Println(filename)
	for i, filePart := range info.Parts {
		request := &request{
			UploadId:      uploadId,
			ChunkNumber:   fmt.Sprintf("%d", i+1),
			TotalChunks:   fmt.Sprintf("%d", int64(info.TotalParts)),
			Filename:      filename,
			TotalFileSize: fmt.Sprintf("%d", info.TotalSize),
			SourceNumber:  fmt.Sprintf("%d", sourceNumber),
			TotalSources:  fmt.Sprintf("%d", 2),
		}

		file, err := os.Open(filePart)
		if err != nil {
			fmt.Println("error -> failed to open file " + filename + " : " + err.Error())
			return
		}

		defer file.Close()

		var requestBody bytes.Buffer
		writer := multipart.NewWriter(&requestBody)

		part, err := writer.CreateFormFile("chunk_data", file.Name())
		if err != nil {
			fmt.Println("error -< failed to create file on writer " + filename + " : " + err.Error())
			return
		}

		_, err = io.Copy(part, file)
		if err != nil {
			fmt.Println("error -< failed to copy file on io " + filename + " : " + err.Error())
			return
		}

		writer.WriteField("upload_id", request.UploadId)
		writer.WriteField("chunk_number", request.ChunkNumber)
		writer.WriteField("total_chunks", request.TotalChunks)
		writer.WriteField("total_file_size", request.TotalFileSize)
		writer.WriteField("file_name", request.Filename)
		writer.WriteField("total_sources", request.TotalSources)
		writer.WriteField("source_number", request.SourceNumber)

		writer.Close()

		httpRequest, err := http.NewRequest(http.MethodPost, baseDomain+"/reconcile/chunks/upload", &requestBody)
		if err != nil {
			fmt.Println("error -> failed to initiate http request : " + err.Error())
			return
		}

		httpRequest.Header.Set("Content-Type", writer.FormDataContentType())
		httpRequest.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{}
		response, err := client.Do(httpRequest)
		if err != nil {
			fmt.Println("error -> failed to send http : " + err.Error())
			return
		}
		defer response.Body.Close()

		data := map[string]interface{}{}
		json.NewDecoder(response.Body).Decode(&data)

		if response.StatusCode != http.StatusOK {
			fmt.Printf("failed to upload chunk : \n")
			fmt.Println("Status Code : ", response.StatusCode)
			for key, value := range data {
				fmt.Printf("%s : %v\n", key, value)
			}

			fmt.Println()
			return
		}

		fmt.Printf("[%d]\n", response.StatusCode)
	}
	fmt.Println()
}
