package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"saas-be-reconcilelistener-manager/caching"
	"saas-be-reconcilelistener-manager/helpers"
	"saas-be-reconcilelistener-manager/libs"
	"saas-be-reconcilelistener-manager/models"
	"saas-be-reconcilelistener-manager/models/recon"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/Qoin-Digital-Indonesia/qoingohelper"
	"github.com/go-redis/redis/v8"
	jsoniter "github.com/json-iterator/go"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ReconcileServiceServer struct {
	mongoDB     *mongo.Database
	redisClient *caching.RedisClient
}

func NewReconcileServiceClient(mongoDB *mongo.Database, redisClient *caching.RedisClient) *ReconcileServiceServer {
	return &ReconcileServiceServer{
		mongoDB:     mongoDB,
		redisClient: redisClient,
	}
}

func (r *ReconcileServiceServer) setStatus(ticketId string, status int32, errorMessage []models.ReconcileError) {
	filter := bson.M{
		"TicketId": ticketId,
	}

	updateData := bson.M{
		"$set": bson.M{
			"Status": status,
			"Error":  errorMessage,
		},
	}

	var result bson.M
	collection := r.mongoDB.Collection("ReconcileData")
	err := collection.FindOneAndUpdate(context.Background(), filter, updateData).Decode(&result)
	if err != nil {
		qoingohelper.LoggerError(errors.New("FAILED TO UPDATE STATUS RECONCILE DATA : " + err.Error()))
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager", "ReconcileData(Query)", "setStatus")
		return
	}

	qoingohelper.LoggerInfo(fmt.Sprintf("SUCCESS SET STATUS %d ON TICKET %s", status, ticketId))
}

func (r *ReconcileServiceServer) ReconcileProcess(in map[string]interface{}) {
	ticketId, ok := in["TicketId"].(string)
	if !ok {
		err := errors.New("TicketId is missing in redis queue")
		qoingohelper.LoggerError(err)
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager", "Redis Queue Data", "ReconcileProcess")
		return
	}

	clientIdFloat, ok := in["ClientId"].(float64)
	if !ok {
		err := errors.New("ClientId is missing in redis queue")
		qoingohelper.LoggerError(err)
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager", "Redis Queue Data", "ReconcileProcess")
		return
	}
	clientId := int64(clientIdFloat)

	filter := bson.M{
		"TicketId": ticketId,
		"ClientId": clientId,
	}

	findOptions := options.FindOne().SetProjection(bson.M{
		"TicketId":       1,
		"ClientId":       1,
		"Status":         1,
		"BindingKeys":    1,
		"MatchingKeys":   1,
		"SummaryMapping": 1,
		"Error":          1,
		"Filenames":      1,
	})

	var reconcileData *models.Reconcile
	collection := r.mongoDB.Collection("ReconcileData")
	err := collection.FindOne(context.Background(), filter, findOptions).Decode(&reconcileData)
	if err != nil {
		qoingohelper.LoggerError(errors.New("FAILED TO GET STATUS RECONCILE DATA : " + err.Error()))
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager", "ReconcileData(Query)", "ReconcileProcess")
		return
	}

	if reconcileData.AnyError() {
		reconcileData.PrintError()
		return
	}

	qoingohelper.LoggerInfo("PROCESS DOCUMENT : " + ticketId)

	urlCheck := os.Getenv("NTFY_URL_SAAS_RECONCILE")
	urlCheckData := fmt.Sprintf("%v%v", urlCheck, ticketId)

	// send notif started processing
	// go libs.SendNotifcation(&libs.NtfyMessage{
	// 	Message: fmt.Sprintf("Your reconcile document process is started, please check %v", urlCheckData),
	// 	Type:    "Info",
	// })
	// Send notification message to websocket
	wsMsg := &libs.WsMessage{
		Message: fmt.Sprintf("Your reconcile document process is started, please check %v", urlCheckData),
		Type:    "Info",
	}
	// go libs.PublishNotificationToWS(wsMsg, in.ClientId)

	// insert to redis db3
	SaveNotificationToRedis(r.redisClient.DB3, wsMsg, clientId)

	// insert wsMessage to redis db3
	// keyRedisWs := fmt.Sprintf("%v_reconcile_notifications", in.ClientId)
	// res, err := caching.GetRedis(keyRedisWs)
	// if err != nil {
	// 	// store
	// } else {

	// }

	functionName := "process_S3VersionV2"
	setErrorStatus := func(errorType models.ReconcileErrorMessage, errorMessage string) {
		go r.setStatus(ticketId, int32(models.ReconcileStatus_ErrorProcess), []models.ReconcileError{
			{
				Type:     errorType,
				Function: functionName,
				Message:  errorMessage,
			},
		})
	}

	minioClient := new(helpers.Minio)
	minioClient.NewClient()
	bucket := os.Getenv("MINIO_BUCKET")

	sources, errDesc, err := r.getReconcileFiles(minioClient, bucket, reconcileData)
	if err != nil {
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", `Failed convert dataMap["Sources"].(map[string]interface{})`, "process_S3Version")
		qoingohelper.LoggerError(fmt.Errorf("ticket Id %s does not contains 'Sources' with map[string]interface{} data type", ticketId))
		setErrorStatus(errDesc, `dataMap["Sources"].(map[string]interface{})`)
		return
	}
	var summaryResultTotal = make(map[string]interface{})

	// GET TOTAL DOCUMENT PER SOURCE
	for sourceName, data := range sources {
		total := uint64(len(data.([]map[string]interface{})))
		summaryResultTotal[fmt.Sprintf("TotalDocument%s", sourceName)] = total
	}

	process := new(recon.HashMap)
	// BINDING PROCESS
	matchData, missingData, err := process.BindingProcess(reconcileData.BindingKey, sources)
	if err != nil {
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", `BindingProcess`, "process_S3Version")
		qoingohelper.LoggerError(fmt.Errorf("FAILED TO BINDING PROCESS TICKET ID %s : %s", ticketId, err.Error()))
		setErrorStatus(models.ReconcileErrorMessage_ProcessBindingKey, err.Error())
		return
	}

	// MATHCING PROCESS
	matchData, mismatchData, err := process.MatchingProcess(reconcileData.MatchingKey, matchData)
	if err != nil {
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", `MatchingProcess`, "process_S3Version")
		qoingohelper.LoggerError(fmt.Errorf("FAILED TO MATCHING PROCESS TICKET ID %s : %s", ticketId, err.Error()))
		setErrorStatus(models.ReconcileErrorMessage_ProcessBindingKey, err.Error())
		return
	}

	var wg sync.WaitGroup
	wg.Add(2)

	// Merging match data
	go func(wg *sync.WaitGroup) {
		defer wg.Done()

		for id, data := range matchData {
			merging := make(map[string]interface{})
			for source, sourceData := range data.(map[string]interface{}) {
				for key, value := range sourceData.(map[string]interface{}) {
					merging[fmt.Sprintf("%s|%s", source, key)] = value
				}
			}
			matchData[id] = merging
		}
	}(&wg)

	// Merging mismatch data
	go func(wg *sync.WaitGroup) {
		defer wg.Done()

		for id, data := range mismatchData {
			merging := make(map[string]interface{})
			var mismatchingFields interface{}
			for source, sourceData := range data.(map[string]interface{}) {
				if source == "Mismatching Fields" {
					mismatchingFields = sourceData
				} else {
					for key, value := range sourceData.(map[string]interface{}) {
						merging[fmt.Sprintf("%s|%s", source, key)] = value
					}
				}
			}
			mismatchData[id] = map[string]interface{}{
				"Mismatching Fields": mismatchingFields,
				"Data":               merging,
			}
		}
	}(&wg)

	wg.Wait()

	// START FOR TESTING
	// matchData["asdasjd8u2313"] = matchData["000367818890"]
	// this := make(map[string]interface{})
	// for key, value := range matchData["000367818890"].(map[string]interface{}) {
	// 	if value.(string) == "PT NEXT EVO RADHANA OCTANA" {
	// 		value = "PT BORAKS KENTAL BERSAMA"
	// 	}

	// 	if key == "B|trxAmount" {
	// 		this[key] = "123123123"
	// 	} else {
	// 		this[key] = value
	// 	}
	// }
	// matchData["KNsdansjd89u2"] = this
	// END FOR TESTING

	// SUMMARY REPORT GROUP
	summaryResultGroup := r.getSummaryResultByGroup(reconcileData.MatchingKey, reconcileData.SummaryMapping, matchData)

	// SUMMARY REPORT TOTAL
	totalAfterMerging := uint64(0)

	totalMatch := uint64(len(matchData))
	summaryResultTotal["TotalMatch"] = totalMatch
	totalAfterMerging += totalMatch

	totalMismatch := uint64(len(mismatchData))
	summaryResultTotal["TotalMismatch"] = totalMismatch
	totalAfterMerging += totalMismatch

	// Temporary solution to swap values between A and B.
	// This is not gonna work if there are more than 2 documents.
	tempMissingData := missingData["B"]
	missingData["B"] = missingData["A"]
	missingData["A"] = tempMissingData

	for sourceName, data := range missingData {
		total := uint64(len(data.(primitive.A)))
		summaryResultTotal[fmt.Sprintf("TotalMissingDocument%s", sourceName)] = total
		totalAfterMerging += total
	}

	summaryResultTotal["TotalAfterMerging"] = totalAfterMerging

	dataMap := make(map[string]interface{})

	// ===== UPDATE FILE JSON ON S3 MINIO =====
	dataMap["Result"] = map[string]interface{}{
		"Match":    matchData,
		"Mismatch": mismatchData,
		"Missing":  missingData,
	}
	dataMap["SummaryReport"] = map[string]interface{}{
		"Total": summaryResultTotal,
		"Group": summaryResultGroup,
	}
	dataMap["Status"] = 2

	var jsonIter = jsoniter.ConfigCompatibleWithStandardLibrary
	dataJson, err := jsonIter.Marshal(dataMap)
	if err != nil {
		qoingohelper.LoggerError(fmt.Errorf("FAILED TO MARSHAL RESULT DATA WITH TICKET ID %s : %s", ticketId, err.Error()))
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", "Failed to marshal data before uploading to minio", "process_S3Version")
		setErrorStatus(models.ReconcileErrorMessage_Marshal, err.Error())
		return
	}

	resultFile := fmt.Sprintf("%v.json", ticketId)
	if _, err := minioClient.Upload(resultFile, dataJson); err != nil {
		qoingohelper.LoggerError(fmt.Errorf("FAILED TO UPDATE DATA WITH TICKET ID %s : %s", ticketId, err.Error()))
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", "Failed to upload to minio", "process_S3Version")
		setErrorStatus(models.ReconcileErrorMessage_UploadMinio, err.Error())
		return
	}

	// flush dataMap
	dataMap = make(map[string]interface{})

	// ====== UPDATE DATA MONGO DB ======
	matchDataMongoDBChan := make(chan map[string]interface{})
	mismatchDataMongoDBChan := make(chan map[string]interface{})
	missingDataMongoDBChan := make(chan map[string]interface{})

	// Take at least 1000 data of match data
	go func() {
		matchDataMongoDB := make(map[string]interface{})
		total := uint32(0)
		for key, value := range matchData {
			matchDataMongoDB[key] = value

			total++

			if total == 1000 {
				break
			}
		}

		matchDataMongoDBChan <- matchDataMongoDB
	}()

	// Take at least 1000 data of mismatch data
	go func() {
		mismatchDataMongoDB := make(map[string]interface{})
		total := uint32(0)
		for key, value := range mismatchData {
			mismatchDataMongoDB[key] = value

			total++

			if total == 1000 {
				break
			}
		}

		mismatchDataMongoDBChan <- mismatchDataMongoDB
	}()

	// Take at least 1000 data of each document of missing data
	go func() {
		missinghDataMongoDB := make(map[string]interface{})
		for key, value := range missingData {
			realValue := value.(primitive.A)

			if len(realValue) > 1000 {
				missinghDataMongoDB[key] = realValue[:1000]
			} else {
				missinghDataMongoDB[key] = realValue
			}
		}

		missingDataMongoDBChan <- missinghDataMongoDB
	}()

	updatedFields := bson.M{
		"Status": 2,
		"Result": map[string]interface{}{
			"Match":    <-matchDataMongoDBChan,
			"Mismatch": <-mismatchDataMongoDBChan,
			"Missing":  <-missingDataMongoDBChan,
		},
		"SummaryReport": map[string]interface{}{
			"Total": summaryResultTotal,
		},
		"Error": nil,
	}

	updatedFieldBytes, _ := json.Marshal(updatedFields)
	fmt.Printf("updatedFieldBytes : %d bytes \n", len(updatedFieldBytes))

	// SET RESULT
	filter = bson.M{
		"TicketId": ticketId,
		"ClientId": clientId,
	}

	updateData := bson.M{
		"$set": updatedFields,
	}

	var result bson.M
	err = collection.FindOneAndUpdate(context.Background(), filter, updateData).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			qoingohelper.LoggerError(fmt.Errorf("FAILED TO UPDATE RECONCILE DATA WHILE PROCESSING DOCUMENT : DOCUMENT WITH TICKETiD %s IS NOT FOUND", ticketId))
			return
		}
		qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", "Failed to update data mongodb", "process_S3Version")
		setErrorStatus(models.ReconcileErrorMessage_MongoUpdateData, err.Error())
		qoingohelper.LoggerError(errors.New("FAILED TO UPDATE RECONCILE DATA WHILE PROCESSING DOCUMENT : " + err.Error()))
		return
	}

	// TODO send notif success processing
	// go libs.SendNotifcation(&libs.NtfyMessage{
	// 	Message: fmt.Sprintf("Your reconcile result is success, please check %v", urlCheckData),
	// 	Type:    "Success",
	// })
	wsMsg = &libs.WsMessage{
		Message: fmt.Sprintf("Your reconcile result is success, please check %v", urlCheckData),
		Type:    "Success",
	}
	// go libs.PublishNotificationToWS(wsMsg, in.ClientId)

	// insert to redis db3
	SaveNotificationToRedis(r.redisClient.DB3, wsMsg, clientId)

	qoingohelper.LoggerSuccess(fmt.Sprintf("SUCCESS GENERATE RESULT DOCUMENT WITH TICKET ID : %s", ticketId))
}

func (r ReconcileServiceServer) getSummaryResultByGroup(matchingKeys, summaryMappings []map[string]interface{}, data map[string]interface{}) []map[string]interface{} {
	summary := []map[string]interface{}{}
	manipulationMap := make(map[string]bool)

	for _, matchingDataObject := range matchingKeys {
		for _, matchingDataInterface := range matchingDataObject {
			matchingSource := matchingDataInterface.(map[string]interface{})
			for _, sourceDataInterface := range matchingSource {
				sourceData := sourceDataInterface.(primitive.A)
				for _, dataInterface := range sourceData {
					data := dataInterface.(map[string]interface{})

					manipulationMap[data["Title"].(string)] = true
				}
			}
		}
	}

	for _, summaryMapping := range summaryMappings {
		summaryGroup := make(map[string]interface{})
		summaryTotal := make(map[string]interface{})
		orderOfFieldsMap := make(map[string]bool)
		orderOfFields := []string{}
		for title, d := range summaryMapping {
			groupData := d.(map[string]interface{})
			groupingColumn, ok := groupData["Column"]
			if !ok {
				fmt.Printf("ERORR === SumaryMapping does not contain 'Column' on grouping key\n")
				continue
			}
			groupingSource, ok := groupData["Source"]
			if !ok {
				fmt.Printf("ERORR === SumaryMapping does not contain 'Source' on grouping key\n")
				continue
			}
			groupingTitle, ok := groupData["Title"].(string)
			if !ok {
				fmt.Printf("ERORR === SumaryMapping does not contain 'Title' on grouping key\n")
				continue
			}
			additionalFields, ok := groupData["Fields"].(primitive.A)
			if !ok {
				fmt.Printf("ERORR === SumaryMapping does not contain 'Fields' on grouping key\n")
				continue
			}

			if _, ok := orderOfFieldsMap[groupingTitle]; !ok {
				orderOfFields = append(orderOfFields, groupingTitle)
				orderOfFieldsMap[groupingTitle] = true
			}

			// Looping data
			for id, mData := range data {
				dataValue := mData.(map[string]interface{})

				groupValue, ok := dataValue[fmt.Sprintf("%s|%s", groupingSource, groupingColumn)].(string)
				if !ok {
					fmt.Printf("ERROR === Match data with id [%s] does not contain %s|%s\n", id, groupingSource, groupingColumn)
					break
				}

				for _, f := range additionalFields {
					field := f.(map[string]interface{})

					fieldTitle, ok := field["Title"].(string)
					if !ok {
						fmt.Printf("ERROR === Match data with id [%s] does not contain Title\n", id)
						continue
					}

					if _, ok := orderOfFieldsMap[fieldTitle]; !ok {
						orderOfFields = append(orderOfFields, fieldTitle)
						orderOfFieldsMap[fieldTitle] = true
					}

					fieldAction, ok := field["Action"].(string)
					if !ok {
						fmt.Printf("ERROR === Match data with id [%s] does not contain Action\n", id)
						continue
					}

					switch strings.ToLower(fieldAction) {
					case "count":
						// SUMMARY PER GROUP
						if summaryPerGroupInterface, ok := summaryGroup[groupValue]; ok {
							summaryPerGroup := summaryPerGroupInterface.(map[string]interface{})

							// SET SUMMARY GROUP
							if value, ok := summaryPerGroup[fieldTitle]; ok {
								summaryPerGroup[fieldTitle] = value.(uint64) + 1
							} else {
								summaryPerGroup[fieldTitle] = uint64(1)
							}

						} else {
							// SET SUMMARY GROUP
							summaryGroup[groupValue] = map[string]interface{}{
								fieldTitle:    uint64(1),
								groupingTitle: groupValue,
							}
						}

						// SET SUMMARY TOTAL PER GROUP
						if value, ok := summaryTotal[fieldTitle]; ok {
							summaryTotal[fieldTitle] = value.(uint64) + 1
						} else {
							summaryTotal[fieldTitle] = uint64(1)
						}

					case "sum":
						fieldSource, ok := field["Source"].(string)
						if !ok {
							fmt.Printf("ERROR === Match data with id [%s] does not contain Source\n", id)
							continue
						}

						fieldColumn, ok := field["Column"].(string)
						if !ok {
							fmt.Printf("ERROR === Match data with id [%s] does not contain Column\n", id)
							continue
						}

						if _, ok := manipulationMap[fieldColumn]; ok {
							fieldColumn = fmt.Sprintf("%s (GAP)", fieldColumn)
						}

						amountValue, ok := dataValue[fmt.Sprintf("%s|%s", fieldSource, fieldColumn)].(string)
						if !ok {
							fmt.Printf("ERROR === Match data with id [%s] does not contain %s|%s\n", id, fieldSource, fieldColumn)
							continue
						}

						valueNumber, err := strconv.ParseFloat(amountValue, 64)
						if err != nil {
							fmt.Printf("ERROR === Match data with id [%s] %s|%s is not a number, cannot SUM\n", id, fieldSource, fieldColumn)
							continue
						}

						// SUMMARY PER GROUP
						if summaryPerGroupInterface, ok := summaryGroup[groupValue]; ok {
							summaryPerGroup := summaryPerGroupInterface.(map[string]interface{})

							// SET SUMMARY GROUP
							if value, ok := summaryPerGroup[fieldTitle]; ok {
								summaryPerGroup[fieldTitle] = value.(float64) + valueNumber
							} else {
								summaryPerGroup[fieldTitle] = float64(valueNumber)
							}

						} else {
							// SET SUMMARY GROUP
							summaryGroup[groupValue] = map[string]interface{}{
								fieldTitle:    float64(valueNumber),
								groupingTitle: groupValue,
							}
						}

						// SET SUMMARY TOTAL PER GROUP
						if value, ok := summaryTotal[fieldTitle]; ok {
							summaryTotal[fieldTitle] = value.(float64) + valueNumber
						} else {
							summaryTotal[fieldTitle] = float64(valueNumber)
						}
					}
				}
			}

			// Convert grouping fields value from objects to array
			summaryGroupSlice := []map[string]interface{}{}
			for _, dataPerGroup := range summaryGroup {
				summaryGroupSlice = append(summaryGroupSlice, dataPerGroup.(map[string]interface{}))
			}

			summary = append(summary, map[string]interface{}{
				title: map[string]interface{}{
					"Total":         summaryTotal,
					"Data":          summaryGroupSlice,
					"OrderOfFields": orderOfFields,
				},
			})
		}
	}

	// TODO : Order by certain fields

	return summary
}

func (r ReconcileServiceServer) getReconcileFiles(minioClient *helpers.Minio, bucket string, reconcileData *models.Reconcile) (map[string]interface{}, models.ReconcileErrorMessage, error) {
	if len(reconcileData.Filenames) != 2 {
		return nil, models.ReconcileErrorMessage_DownloadJSONFileFromMinio, errors.New("invalid filenames")
	}

	sources := make(map[string]interface{})

	for key, filenameInterface := range reconcileData.Filenames {
		filename := filenameInterface.(string)
		objectName := filename

		if strings.Contains(filename, ".xlsx") {
			objectName = fmt.Sprintf("%s_%s.xlsx", reconcileData.TicketId, key)
		} else if strings.Contains(filename, ".csv") {
			objectName = fmt.Sprintf("%s_%s.csv", reconcileData.TicketId, key)
		}

		file, err := minioClient.Download(bucket, objectName)
		if err != nil {
			qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", "Getting file .json from minio", "process_S3Version")
			qoingohelper.LoggerError(fmt.Errorf("failed to download reconcile data from minio with ticket id %s : %s", objectName, err.Error()))
			return sources, models.ReconcileErrorMessage_DownloadJSONFileFromMinio, err
		}

		defer file.Close()

		source, err := helpers.ExtractMinioFileByExtension(file)
		if err != nil {
			qoingohelper.SendSentryError(err, "saas-be-reconcilelistener-manager-module", "Getting file .json from minio", "process_S3Version")
			qoingohelper.LoggerError(fmt.Errorf("failed to download reconcile data from minio with ticket id %s : %s", objectName, err.Error()))
			return sources, models.ReconcileErrorMessage_DownloadJSONFileFromMinio, err
		}

		sources[key] = source
	}

	return sources, "", nil
}

func SaveNotificationToRedis(redisClient *redis.Client, in *libs.WsMessage, clientId int64) {
	keyRedis := fmt.Sprintf("%v_reconcile_notifications", clientId)
	res, errRedis := caching.GetRedis(redisClient, keyRedis)

	// duration
	duration := os.Getenv("REDIS_EXPIRATION")
	durationInt, err := strconv.Atoi(duration)
	if err != nil {
		durationInt = -1 //default
	}
	ttlDuration := time.Hour * time.Duration(durationInt)

	currentTime := time.Now()
	dateStr := currentTime.Format("2006-01-02 15:04:05")
	if errRedis != nil {
		fmt.Println("err redis :", errRedis)
		if errRedis == redis.Nil {
			data := make([]*libs.WsMessage, 0)
			in.Date = dateStr
			data = append(data, in)

			caching.StoreRedis(redisClient, keyRedis, data, ttlDuration)
		}
	}

	if res != "" {
		datas := make([]*libs.WsMessage, 0)
		json.Unmarshal([]byte(res), &datas)

		in.Date = dateStr
		datas = append(datas, in)

		caching.UpdateKeyValue(redisClient, keyRedis, keyRedis, datas, ttlDuration)
	}
}
