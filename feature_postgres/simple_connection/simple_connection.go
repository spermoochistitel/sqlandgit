package simplec_onnection

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func CheckConnection() {

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:9178@localhost:5432/postgres") // коннектим базу данных
	if err != nil {
		panic(err)
	}
	if err := conn.Ping(ctx); err != nil { // проверяем дошел ли запрос
		panic(err)
	}

	fmt.Println("Подключение к базе данных произошло успешно")
}
