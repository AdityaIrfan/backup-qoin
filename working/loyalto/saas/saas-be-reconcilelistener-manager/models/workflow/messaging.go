package workflow

import (
	"context"
	"os"
	"time"

	"github.com/Qoin-Digital-Indonesia/qoingohelper"
	"go.temporal.io/sdk/client"
)

type MessageTemporalRequest struct {
	ID                string
	AccessToken       string
	Times             time.Time
	TypesTimes        string
	Task              string
	TaskType          string
	Data              map[string]interface{}
	Method            string
	WorkflowName      string
	Retry             int32
	Attempt           int32
	CreateSignal      bool
	SignalStatus      bool
	RetryAttemp       int32
	MinuteWaitToRetry int32
	CronJobType       string
	Interval          time.Duration
	MaxInterval       time.Duration
}

func DeleteAfter2WeeksWorkflow(request MessageTemporalRequest) error {
	c, err := client.Dial(client.Options{
		HostPort:  os.Getenv("WORKFLOW_HOST") + ":" + os.Getenv("WORKFLOW_PORT"),
		Namespace: os.Getenv("WORKFLOW_NAMESPACE"),
	})

	if err != nil {
		qoingohelper.LoggerError(err)
	}

	defer c.Close()

	workflowOpt := client.StartWorkflowOptions{
		ID:        request.ID,
		TaskQueue: "GeneralWorkflow",
	}

	time.Sleep(time.Millisecond * 500)
	wrk, err := c.ExecuteWorkflow(context.Background(), workflowOpt, "GeneralWorkflow", request)
	if err != nil {
		qoingohelper.LoggerError(err)
	} else {
		qoingohelper.LoggerSuccess("Expired : " + wrk.GetRunID())
	}

	return err
}
