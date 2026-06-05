package postgres

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const (
	postgres_host     = "dpg-d8h8mmd8nd3s73c1l53g-a.singapore-postgres.render.com"
	postgres_port     = 5432
	postgres_user     = "complaint_db_hnx7_user"
	postgres_password = "r40dwDbVnZneQDcaFVqbfaJHz0psEVAb"
	postgres_dbname   = "complaint_db_hnx7"
	sslmode = "require"
)

var Db *sql.DB

func init() {
	db_info := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		postgres_host, postgres_port, postgres_user, postgres_password, postgres_dbname, sslmode,
	)
	var err error
	Db, err = sql.Open("postgres", db_info)
	if err != nil {
		panic(err)
	}
	if err = Db.Ping(); err != nil {
		panic(err)
	}
	log.Println("Database successfully connected")
}
