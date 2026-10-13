package configs

import (
	"fmt"

	"github.com/apache/cassandra-gocql-driver/v2"
)

// DB Dependency injection; share cassandra session with other services.
type DB struct {
	*gocql.Session
}

func NewSession() (*DB, error) {
	cluster := gocql.NewCluster("cassandra-service")
	cluster.Authenticator = gocql.PasswordAuthenticator{
		Username: "cassandra",
		Password: "cassandra",
	}

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Failed to create new cassandra session: %v", err)
	}

	return &DB{Session: session}, nil
}
