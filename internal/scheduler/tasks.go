package scheduler

import (
	"context"
	"fmt"
	"log"
	"vortex/internal/configs"

	gocql "github.com/apache/cassandra-gocql-driver/v2"
)

type Task struct {
	TaskID 		    gocql.UUID
	ExecutionTime 	gocql.Duration
	JobName 		string
	Priority 		int
	RetryCount 	    int
	Status 			string
}

func printTask(task *Task) {
	fmt.Println()
	fmt.Printf(" task id: %v\n execution time: %v\n job name: %s\n priority: %d\n retry count: %d\n status: %s\n", task.TaskID, task.ExecutionTime, task.JobName, task.Priority, task.RetryCount, task.Status)
}

func GetTask(ctx *context.Context, db *configs.DB) (*Task, error) {
	
	task := &Task{}
	query := `SELECT task_id, execution_time, job_name, priority, retry_count, status
			  FROM vortex.tasks
			  WHERE status = 'PENDING' LIMIT 1 ALLOW FILTERING`

	err := db.Query(query).ScanContext(
						*ctx,
						&task.TaskID,
						&task.ExecutionTime,
						&task.JobName, 
						&task.Priority, 
						&task.RetryCount, 
						&task.Status, 
	)

	if err != nil {
		log.Fatalf("[LOGS] failed to retrive task with id %v!: %s", task.TaskID, err)
	}

	fmt.Println("Task retrievd from database!")
	printTask(task)
	
	return task, err
}
