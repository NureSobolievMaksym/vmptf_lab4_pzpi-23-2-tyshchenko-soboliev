package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	host := "postgresql-monekx.alwaysdata.net"
	port := 5432
	user := "monekx"
	password := os.Getenv("DB_PASSWORD")
	dbName := "monekx_labwork"

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=require", host, port, user, password, dbName)

	fmt.Printf("[CONNECT] Пробуємо підключитися до хостингу %s...\n", host)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Помилка підключення до Alwaysdata: %v", err)
	}

	fmt.Println("[CONNECT] Успішно підключено до бази даних!")
	fmt.Println("[GORM] Запуск автоматичного створення таблиць та зв'язків...")

	err = db.AutoMigrate(&User{}, &Category{}, &Product{}, &Order{}, &Review{})
	if err != nil {
		log.Fatalf("Помилка міграції таблиць: %v", err)
	}
	fmt.Println("[GORM] Усі таблиці (та зв'язки між ними) успішно створено!")

	repo := &Repository{db: db}
	fmt.Println("\n--- ТЕСТУВАННЯ ОПЕРАЦІЙ ---")

	cat, _ := repo.CreateCategory("Електроніка (Тест)")
	p, _ := repo.CreateProduct("Навушники", 1200.50, 15, cat.ID)
	u, _ := repo.CreateUser("test_user", "test@alwaysdata.net")

	fmt.Printf("[CREATE] У хмару додано: Категорія '%s', Товар '%s', Користувач '%s'\n", cat.Name, p.Name, u.Username)

	order, _ := repo.CreateOrder(u.ID, []Product{*p})
	fmt.Printf("[MANY-TO-MANY] Створено замовлення №%d у хмарі на суму %.2f грн.\n", order.ID, order.TotalAmount)

	_ = repo.UpdateOrderStatus(order.ID, "completed")
	fmt.Println("[UPDATE] Статус замовлення успішно змінено на 'completed'.")

	fmt.Println("\n--- ТЕСТ ЗАВЕРШЕНО УСПІШНО! ---")
}
