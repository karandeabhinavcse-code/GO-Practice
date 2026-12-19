
package main

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "time"

    _ "github.com/go-sql-driver/mysql"
)

func main() {

    // 1. MySQL Database Connection
    dsn := "root:root@tcp(127.0.0.1:3306)/go_demo"

    // 2. Open MySQL Database
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        log.Fatal("Database Error:", err)
    }
    defer db.Close()

    // 3. Check MySQL Connection
    ctx, cancel := context.WithTimeout(
        context.Background(), 5*time.Second,
    )
    defer cancel()

    err = db.PingContext(ctx)
    if err != nil {
        log.Fatal("MySQL Connection Failed:", err)
    }

    fmt.Println("================================")
    fmt.Println("  GO MYSQL CONNECTION SUCCESS")
    fmt.Println("================================")
    fmt.Println("Database: go_demo")
    fmt.Println("Table: students")

    // 4. Fetch Student Records
    rows, err := db.Query(`
        SELECT id, name, email, age, course, city
        FROM students
    `)
    if err != nil {
        log.Fatal("Query Error:", err)
    }
    defer rows.Close()

    // 5. Display Student Records
    fmt.Println("\n========== STUDENT RECORDS ==========")

    for rows.Next() {

        var id, age int
        var name, email, course, city string

        err := rows.Scan(
            &id,
            &name,
            &email,
            &age,
            &course,
            &city,
        )

        if err != nil {
            log.Fatal("Data Reading Error:", err)
        }

        fmt.Printf("\nID       : %d", id)
        fmt.Printf("\nName     : %s", name)
        fmt.Printf("\nEmail    : %s", email)
        fmt.Printf("\nAge      : %d", age)
        fmt.Printf("\nCourse   : %s", course)
        fmt.Printf("\nCity     : %s\n", city)
        fmt.Println("--------------------------------")
    }

    if err := rows.Err(); err != nil {
        log.Fatal("Rows Error:", err)
    }

    fmt.Println("\nAll Database Operations Completed!")
}
