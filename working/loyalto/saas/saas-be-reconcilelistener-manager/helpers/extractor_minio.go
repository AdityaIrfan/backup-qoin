package helpers

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	excelize "github.com/xuri/excelize/v2"
)

func GetExtensionFromFilename(filename string) string {
	return filepath.Ext(filename)
}

func ExtractMinioFileByExtension(data *minio.Object) ([]map[string]interface{}, error) {
	dataInfo, err := data.Stat()
	if err != nil {
		return nil, err
	}

	switch filepath.Ext(dataInfo.Key) {
	case ".xlsx":
		extractData, _, err := ExtractExcelData(data)
		return extractData, err
	case ".csv":
		extractData, _, err := ExtractCsvData(data)
		return extractData, err
	}

	return nil, nil
}

// Extract Data from Excel
// will remove
func ExtractExcelDataOld(data *multipart.FileHeader) ([]map[string]interface{}, []string) {
	// open multipart,FileHeader request from FE
	file, err := data.Open()
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	// open excel file
	sourceFile, errFile := excelize.OpenReader(file)
	if errFile != nil {
		return nil, nil
	}

	// get sheetname, always get the first sheet
	sheetName := sourceFile.GetSheetName(0)

	// get all rows
	allrows, _ := sourceFile.GetRows(sheetName)
	header := allrows[0]

	rowData := allrows
	// only get the data, without header/field
	rowData = append(rowData[:0], rowData[0+1:]...)

	newData := make([]map[string]interface{}, 0)
	for _, v := range rowData {
		dataRows := make(map[string]interface{})
		for i, vv := range v {
			dataRows[header[i]] = strings.TrimSpace(vv)
		}
		newData = append(newData, dataRows)
	}

	return newData, header
}

func ExtractExcelData(file *minio.Object) ([]map[string]interface{}, []string, error) {
	start := time.Now()

	// open excel file
	sourceFile, err := excelize.OpenReader(file)
	if err != nil {
		return nil, nil, err
	}

	// get sheetname, always get the first sheet
	sheetName := sourceFile.GetSheetName(0)

	rows, _ := sourceFile.Rows(sheetName)
	columns := make([]map[string]interface{}, 0)
	idx := 0
	var header []string
	for rows.Next() {
		col, err := rows.Columns()
		if err != nil {
			return nil, nil, err
		}
		if len(col) != 0 {
			if idx < 1 {
				header = col
				idx++
				continue
			}

			dataRows := make(map[string]interface{})
			checkEmpty := 0
			for i, colCell := range col {
				if colCell == "" {
					checkEmpty++
				}

				if checkEmpty == len(col) {
					break
				}
				dataRows[header[i]] = strings.TrimSpace(colCell)
			}

			if checkEmpty != len(col) {
				columns = append(columns, dataRows)
				idx++
			}
		} else {
			break
		}
	}

	// get all rows
	// allrows := sourceFile.GetRows(sheetName)
	// header := allrows[0]

	// rowData := allrows
	// // only get the data, without header/field
	// rowData = append(rowData[:0], rowData[0+1:]...)

	// newData := make([]map[string]interface{}, 0)
	// for _, v := range rowData {
	// 	dataRows := make(map[string]interface{})
	// 	for i, vv := range v {
	// 		dataRows[header[i]] = strings.TrimSpace(vv)
	// 	}
	// 	newData = append(newData, dataRows)
	// }

	fmt.Println("ELAPSED TIME EXTRACT:", time.Since(start).Seconds())
	return columns, header, nil
}

func ExtractCsvData(file *minio.Object) ([]map[string]interface{}, []string, error) {
	start := time.Now()

	// detect separator
	separator, err := detectSeparator(file)
	if err != nil {
		return nil, nil, err
	}

	fmt.Sprintf("Detected separator: %v\n", string(separator))

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.Comma = separator

	dataCsv, err := reader.ReadAll()
	if err != nil {
		return nil, nil, err
	}

	columns := make([]map[string]interface{}, 0)
	var header []string
	idx := 0
	for _, row := range dataCsv {
		if len(row) != 0 && idx <= len(row) {
			if idx < 1 {
				header = row
				idx++
				continue
			}

			dataRows := make(map[string]interface{})
			checkEmpty := 0
			for i, colCell := range row {
				if colCell == "" {
					checkEmpty++
				}

				if checkEmpty == len(row) {
					break
				}

				dataRows[header[i]] = strings.TrimSpace(colCell)
			}

			if checkEmpty != len(row) {
				columns = append(columns, dataRows)
				idx++
			}
		} else {
			break
		}
	}
	fmt.Println("ELAPSED TIME EXTRACT CSV:", time.Since(start).Seconds())

	return columns, header, nil
}

func detectSeparator(data *minio.Object) (rune, error) {
	scanner := bufio.NewScanner(data)
	if !scanner.Scan() {
		return 0, scanner.Err()
	}

	line := scanner.Text()

	_, err := data.Seek(0, io.SeekStart)
	if err != nil {
		return 0, err
	}

	commaCount := strings.Count(line, ",")
	semicolonCount := strings.Count(line, ";")

	if commaCount >= semicolonCount {
		return ',', nil
	}
	return ';', nil
}

func ExtractExcelDataChan(sourceData *multipart.FileHeader, chanHeader chan []string, chanSample, chanAllData chan []map[string]interface{}) {
	// Extract with excel format
	start := time.Now()
	// open multipart,FileHeader request from FE
	file, err := sourceData.Open()
	if err != nil {
		return
	}
	defer file.Close()

	// open excel file
	sourceFile, errFile := excelize.OpenReader(file)
	if errFile != nil {
		return
	}

	// get sheetname, always get the first sheet
	sheetName := sourceFile.GetSheetName(1)

	rows, _ := sourceFile.Rows(sheetName)
	columns := make([]map[string]interface{}, 0)
	idx := 0
	var header []string
	for rows.Next() {
		col, errFile := rows.Columns()
		if errFile != nil {
			return
		}
		if len(col) != 0 && idx <= len(col) {
			if idx < 1 {
				header = col
				// insert to chan header
				chanHeader <- header
				idx++
				continue
			}

			dataRows := make(map[string]interface{})
			checkEmpty := 0
			for i, colCell := range col {
				if colCell == "" {
					checkEmpty++
				}

				if checkEmpty == len(col) {
					break
				}
				dataRows[header[i]] = strings.TrimSpace(colCell)
			}

			if checkEmpty != len(col) {
				columns = append(columns, dataRows)
				idx++
			}

			if idx == 6 {
				// insert sample source
				chanSample <- columns
			}
		} else {
			break
		}
	}

	// insert all data source
	chanAllData <- columns

	fmt.Println("ELAPSED TIME EXTRACT:", time.Since(start).Seconds())
	return
}

func ExtractCsvDataChan(file *minio.Object, chanHeader chan []string, chanSample, chanAllData chan []map[string]interface{}) ([]map[string]interface{}, []string) {
	start := time.Now()

	// detect separator
	separator, err := detectSeparator(file)
	if err != nil {
		return nil, nil
	}

	fmt.Sprintf("Detected separator: %v\n", string(separator))

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.Comma = separator

	dataCsv, err := reader.ReadAll()
	if err != nil {
		return nil, nil
	}

	columns := make([]map[string]interface{}, 0)
	var header []string
	idx := 0
	for _, row := range dataCsv {
		if len(row) != 0 && idx <= len(row) {
			if idx < 1 {
				header = row
				// insert chan header
				chanHeader <- header
				idx++
				continue
			}

			dataRows := make(map[string]interface{})
			checkEmpty := 0
			for i, colCell := range row {
				if colCell == "" {
					checkEmpty++
				}

				if checkEmpty == len(row) {
					break
				}

				dataRows[header[i]] = strings.TrimSpace(colCell)
			}

			if checkEmpty != len(row) {
				columns = append(columns, dataRows)
				idx++
			}

			if idx == 6 {
				// insert sample source
				chanSample <- columns
			}
		} else {
			break
		}
	}

	// insert all data source
	chanAllData <- columns

	fmt.Println("ELAPSED TIME EXTRACT CSV:", time.Since(start).Seconds())

	return columns, header
}
