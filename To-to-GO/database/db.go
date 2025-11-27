package database


import(
	"context"
	"log"
	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func ConnectDB(){
	url := "postgres://postgres:root@localhost:5432/ai_db"

	pool , err := pgxpool.New(context.Background(),url)
	if err!=nil{
        log.Fatal("❌ Error connecting to DB:", err)
	}
	
	DB = pool
	log.Println("✅ Connected to PostgreSQL")

}

