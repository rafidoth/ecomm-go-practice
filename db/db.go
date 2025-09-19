package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	conn  *pgxpool.Pool
}


func NewDatabase() (*Database, error){
	dbstring := os.Getenv("DBSTRING")
	if dbstring == "" {
		fmt.Println("Failed to get env : DBSTRING")
		os.Exit(1)
	}

	conn, err := pgxpool.New(context.Background(), dbstring)


	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	return &Database{conn : conn},nil
}



func (d *Database) GetDB() *pgxpool.Pool{
	return d.conn
}

func (d *Database) Close()  {
	d.conn.Close()
}


