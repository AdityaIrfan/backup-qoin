package models

import (
	"fmt"

	"github.com/Qoin-Digital-Indonesia/qoingohelper"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MatchingKeysTypeData map[string]interface{}
type SummaryMappingTypeData map[string]interface{}
type ReconcileStatus int32
type ReconcileExportFileStatus int32

const (
	ReconcileStatus_ReadyToProcess        ReconcileStatus = 0
	ReconcileStatus_BeingProcessed        ReconcileStatus = 1
	ReconcileStatus_Completed             ReconcileStatus = 2
	ReconcileStatus_DocumentBeingUploaded ReconcileStatus = 3
	ReconcileStatus_ErrorProcess          ReconcileStatus = 500

	ReconcileExportFileStatus_ReadyToProcess ReconcileExportFileStatus = 0
	ReconcileExportFileStatus_BeingProcessed ReconcileExportFileStatus = 1
	ReconcileExportFileStatus_Completed      ReconcileExportFileStatus = 2
)

type ReconcileErrorMessage string

const (
	ReconcileErrorMessage_DownloadJSONFileFromMinio = "Download JSON file from minio"
	ReconcileErrorMessage_DecodeJSONFileFromMinio   = "Decode JSON file from minio"
	ReconcileErrorMessage_ConvertDataType           = "Convert data type"
	ReconcileErrorMessage_ProcessBindingKey         = "Process BindingKey"
	ReconcileErrorMessage_ProcessMatchingingKey     = "Process MatchingKey"
	ReconcileErrorMessage_MongoUpdateData           = "Mongo Update Data"
	ReconcileErrorMessage_UploadMinio               = "Upload Minio"
	ReconcileErrorMessage_Marshal                   = "Marshal"
)

type Reconcile struct {
	Id               primitive.ObjectID       `bson:"_id"`
	TicketId         string                   `bson:"TicketId"`
	Title            string                   `bson:"Title"`
	ClientId         int64                    `bson:"ClientId"`
	BindingKey       []string                 `bson:"BindingKeys"`
	MatchingKey      []map[string]interface{} `bson:"MatchingKeys"`
	Sources          map[string]interface{}   `bson:"Sources"`
	Samples          map[string]interface{}   `bson:"Samples"`
	CreatedAt        string                   `bson:"CreatedAt"`
	Status           int32                    `bson:"Status"`
	Result           map[string]interface{}   `bson:"Result"`
	Filenames        map[string]interface{}   `bson:"Filenames"`
	SummaryMapping   []map[string]interface{} `bson:"SummaryMapping"`
	SummaryReport    map[string]interface{}   `bson:"SummaryReport"`
	Columns          map[string]interface{}   `bson:"Columns"`
	Error            []ReconcileError         `bson:"Error"`
	ExportFileStatus int32                    `bson:"ExportFileStatus"`
}

type ReconcileList struct {
	Id        primitive.ObjectID     `bson:"_id"`
	TicketId  string                 `bson:"TicketId"`
	Title     string                 `bson:"Title"`
	Filenames map[string]interface{} `bson:"Filenames"`
	Columns   map[string]interface{} `bson:"Columns"`
	CreatedAt string                 `bson:"CreatedAt"`
	Status    int32                  `bson:"Status"`
}

type UploadRequest struct {
	Sources map[string]interface{} `json:"Sources"`
}

type ReconcileError struct {
	Type     ReconcileErrorMessage `bson:"Type"`
	Function string                `bson:"Function"`
	Message  string                `bson:"Message"`
}

func (r *Reconcile) PrintError() {
	if len(r.Error) > 0 {
		for _, data := range r.Error {
			qoingohelper.LoggerError(fmt.Errorf("%s -> (%s) : %s", data.Type, data.Function, data.Message))
		}
	}
}

func (r *Reconcile) AnyError() bool {
	return len(r.Error) > 0
}
