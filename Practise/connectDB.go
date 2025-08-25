package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

func creatingTable(db *sql.DB) {
	query := `CREATE TABLE users (
		id SERIAL,
		username TEXT NOT NULL,
		password TEXT NOT NULL,
		created_at DATE,
		PRIMARY KEY (id)
		);`
	if _, err := db.Exec(query); err != nil {
		log.Fatal(err)
	}
}

func Insert(db *sql.DB) {
	var username, password string

	fmt.Print("Enter username: ")
	fmt.Scanln(&username)

	fmt.Print("Enter password: ")
	fmt.Scanln(&password)

	createdAt := time.Now()

	result, err := db.Exec(`INSERT INTO users (username, password, created_at) VALUES ($1, $2, $3)`, username, password, createdAt)
	if err != nil {
		log.Fatal(err)
	}

	id, err := result.LastInsertId()
	fmt.Println(id)
}

func delete(db *sql.DB) {
	var deleteID int
	fmt.Print("กรุณาใส่ id ที่ต้องการลบ: ")
	fmt.Scan(&deleteID)
	_, err := db.Exec("DELETE FROM TEST_GO WHERE id =$1", deleteID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("ลบข้อมูลเรียบร้อย")
}

func query(db *sql.DB) {
	var (
		id         int
		coursename string
		price      float64
		instructor string
	)

	var inputID int
	fmt.Print("กรุณาใส่ id ของ Course: ")
	fmt.Scan(&inputID)

	sqlQuery := "SELECT id, coursename, price, instructor FROM TEST_GO WHERE id = $1"
	err := db.QueryRow(sqlQuery, inputID).Scan(&id, &coursename, &price, &instructor)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("ไม่พบ course ที่ id = %d\n", inputID)
			return
		}
		log.Fatal(err)
	}

	fmt.Printf("ID: %d | Course: %s | Price: %.2f | Instructor: %s\n", id, coursename, price, instructor)
}

func Main3() {
	connStr := "postgres://postgres:9252@localhost:5432/TEST_GO?sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}
	defer db.Close()

	fmt.Println("Connect Successfully")

	// creatingTable(db)
	// Insert(db)
	//delete(db)
	query(db)
}
