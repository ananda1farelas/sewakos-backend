package worker

import "github.com/hibiken/asynq"

func NewNotificationServeMux(
	notificationWorker *NotificationWorker,
) *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TypeSendNotification, notificationWorker.HandleSend)

	return mux
}
