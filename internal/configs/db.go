package configs

import (
	"fmt"
	"time"

	"github.com/apache/cassandra-gocql-driver/v2"
)

// DB Dependency injection; share cassandra session with other services.
type DB struct {
	*gocql.Session
}

func NewSession() (*DB, error) {
	cluster := gocql.NewCluster("cassandra-service.vortex.svc.cluster.local")
	cluster.Port = 9042
	cluster.Timeout = 10 * time.Second
	cluster.Authenticator = gocql.PasswordAuthenticator{
		Username: "cassandra",
		Password: "cassandra",
	}

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Failed to create new cassandra session: %v", err)
	}

	return &DB{session}, nil
}
