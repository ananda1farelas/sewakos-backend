package config

import (
	"github.com/hibiken/asynq"
)

func NewQueueClient() *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{
		Addr: Env.RedisAddr,
	})
}

func NewQueueServer() *asynq.Server {
	return asynq.NewServer(
		asynq.RedisClientOpt{
			Addr: Env.RedisAddr,
		},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"notifications": 6,
				"default":       4,
			},
		},
	)
}
