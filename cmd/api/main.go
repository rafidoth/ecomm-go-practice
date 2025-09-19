package main

import (
	"fmt"
	"log"

	"github.com/rafidoth/ecomm/db"
)





func main(){
	database, err := db.NewDatabase()	
	if err != nil {
		log.Fatalf("error opening db : %v \n",err )	
	}



}