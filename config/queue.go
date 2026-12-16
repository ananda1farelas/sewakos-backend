package config

import (
	"time"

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
			RetryDelayFunc: func(n int, err error, task *asynq.Task) time.Duration {
				switch n {
				case 1:
					return 5 * time.Second
				case 2:
					return 15 * time.Second
				case 3:
					return 30 * time.Second
				case 4:
					return 1 * time.Minute
				default:
					return 2 * time.Minute
				}
			},
		},
	)
}
