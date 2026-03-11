package main
import (
    "database/sql"
    "fmt"
    "os"
    "github.com/gin-gonic/gin"
    _ "github.com/lib/pq"
)

func getDSN() string {
    return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable",
        os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))
}

func main() {
    r := gin.Default()
    r.POST("/guardar", func(c *gin.Context) {
        db, _ := sql.Open("postgres", getDSN()) // FUGA: Sin db.Close()
        var p struct{ Nombre string; Dni string }; c.BindJSON(&p)
        db.Exec("INSERT INTO personas (nombre, dni) VALUES ($1, $2)", p.Nombre, p.Dni)
        c.String(201, "Go Caos: OK")
    })
    r.GET("/listar", func(c *gin.Context) {
        db, _ := sql.Open("postgres", getDSN()) // FUGA
        rows, _ := db.Query("SELECT id, nombre, dni FROM personas")
        var res []map[string]interface{}
        for rows.Next() {
            var id int; var n, d string; rows.Scan(&id, &n, &d)
            res = append(res, map[string]interface{}{"id": id, "nombre": n, "dni": d})
        }
        c.JSON(200, res)
    })
    r.Run(":3000")
}