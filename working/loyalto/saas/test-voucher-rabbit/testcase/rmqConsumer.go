package testcase

import (
	"encoding/json"
	"os"

	qoinhelper "github.com/Qoin-Digital-Indonesia/qoingohelper"
	"github.com/streadway/amqp"
)

func (rpc QoinRmq) StartConsumerInternal() {
	defer func() { recover() }()

	qName := os.Getenv("VOUCHER_QUEUE_RECEIVE")

	rpc.StartConnection()
	rpc.StartChannel()
	rpc.DeclareQueue(qName)

	forever := make(chan bool)

	qoinhelper.LoggerInfo(qName)

	// for i := 0; i < rpc.PrefetchCount; i++ {
	go func() {
		msgs, err := rpc.Channel.Consume(
			qName, // queue
			"",    // consumer
			false, // auto-ack
			false, // exclusive
			false, // no-local
			false, // no-wait
			nil,   // args
		)

		qoinhelper.LoggerError(err)

		var payload *internalResponse

		for data := range msgs {

			if err := json.Unmarshal(data.Body, &payload); err != nil {
				qoinhelper.LoggerError(err)
			}

			switch payload.CommandAction {
			case "buy_voucher", "cancelbuy_voucher":
				buyVoucherOrCancelConsumer(payload)
			case "redeem_voucher", "cancelredeem_voucher", "validate_voucher":
				redeemVoucherOrCancelConsumer(payload)
			}

			// // Send result
			// rpc.RpcClientOnce(payload)

			// // Add function handler you had been create
			// // service.RabbitMQHandler(request.Param, request.Data)

			data.Ack(true)
		}
	}()
	// }

	qoinhelper.LoggerInfo(" [*] Awaiting RPC requests")
	<-forever
}

func (rpc *QoinRmq) RpcClientOnce(body interface{}) error {

	qName := os.Getenv("VOUCHER_QUEUE_SEND")

	rpc.StartConnection()
	rpc.StartChannel()
	rpc.DeclareQueue(qName)

	queue, err := rpc.Channel.QueueDeclare(
		qName, // name
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)

	if err != nil {
		qoinhelper.LoggerError(err)
		return err
	} else {
		qoinhelper.LoggerInfo("Queue Once : " + qName)

		// qoinhelper.LoggerInfo(qoinhelper.JsonEncode(body))

		err = rpc.Channel.Publish(
			"",
			queue.Name,
			false,
			false,
			amqp.Publishing{
				ContentType: "text/json",
				Body:        []byte(qoinhelper.JsonEncode(body)),
				Expiration:  "60000",
			},
		)
		if err != nil {
			qoinhelper.LoggerError(err)
		}
	}

	return err
}
