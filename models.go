package main

import (
	"time"
	"gorm.io/gorm"
)

// ==========================================
// СТРУКТУРИ ТАБЛИЦЬ (МОДЕЛІ)
// ==========================================

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Username  string    `gorm:"size:50;not null;unique"`
	Email     string    `gorm:"size:100;not null;unique"`
	Orders    []Order   `gorm:"foreignKey:UserID"`
	Reviews   []Review  `gorm:"foreignKey:UserID"`
	CreatedAt time.Time
}

type Category struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:100;not null;unique"`
	Products  []Product `gorm:"foreignKey:CategoryID"`
	CreatedAt time.Time
}

type Product struct {
	ID          uint      `gorm:"primaryKey"`
	Name        string    `gorm:"size:255;not null"`
	Price       float64   `gorm:"type:numeric(10,2);not null"`
	Stock       int       `gorm:"not null;default:0"`
	CategoryID  uint      `gorm:"not null"`
	Reviews     []Review  `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE;"`
	Orders      []Order   `gorm:"many2many:order_items;"` // Зв'язок багато-до-багатьох
	CreatedAt   time.Time
}

type Order struct {
	ID          uint      `gorm:"primaryKey"`
	UserID      uint      `gorm:"not null"`
	TotalAmount float64   `gorm:"type:numeric(10,2);not null"`
	Status      string    `gorm:"size:50;default:'pending'"`
	Products    []Product `gorm:"many2many:order_items;"` // Проміжна таблиця order_items
	CreatedAt   time.Time
}

type Review struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null"`
	ProductID uint      `gorm:"not null"`
	Rating    int       `gorm:"not null;check:rating >= 1 AND rating <= 5"`
	Comment   string    `gorm:"type:text"`
	CreatedAt time.Time
}

// ==========================================
// РЕПОЗИТОРІЙ ДЛЯ CRUD ОПЕРАЦІЙ
// ==========================================

type Repository struct {
	db *gorm.DB
}

// --- КОРИСТУВАЧІ ---
func (r *Repository) CreateUser(username, email string) (*User, error) {
	u := &User{Username: username, Email: email}
	err := r.db.Create(u).Error
	return u, err
}
func (r *Repository) UpdateUserEmail(id uint, email string) error {
	return r.db.Model(&User{}).Where("id = ?", id).Update("email", email).Error
}
func (r *Repository) DeleteUser(id uint) error {
	return r.db.Delete(&User{}, id).Error
}

// --- КАТЕГОРІЇ ---
func (r *Repository) CreateCategory(name string) (*Category, error) {
	c := &Category{Name: name}
	err := r.db.Create(c).Error
	return c, err
}
func (r *Repository) UpdateCategoryName(id uint, name string) error {
	return r.db.Model(&Category{}).Where("id = ?", id).Update("name", name).Error
}
func (r *Repository) DeleteCategory(id uint) error {
	return r.db.Delete(&Category{}, id).Error
}

// --- ТОВАРИ ---
func (r *Repository) CreateProduct(name string, price float64, stock int, catID uint) (*Product, error) {
	p := &Product{Name: name, Price: price, Stock: stock, CategoryID: catID}
	err := r.db.Create(p).Error
	return p, err
}
func (r *Repository) UpdateProductPrice(id uint, price float64) error {
	return r.db.Model(&Product{}).Where("id = ?", id).Update("price", price).Error
}
func (r *Repository) DeleteProduct(id uint) error {
	return r.db.Delete(&Product{}, id).Error
}

// --- ЗАМОВЛЕННЯ ---
func (r *Repository) CreateOrder(userID uint, products []Product) (*Order, error) {
	var total float64
	for _, p := range products {
		total += p.Price
	}
	order := &Order{
		UserID:      userID,
		TotalAmount: total,
		Status:      "new",
		Products:    products, // Автоматичний запис у проміжну таблицю багатьох-до-багатьох
	}
	err := r.db.Create(order).Error
	return order, err
}
func (r *Repository) UpdateOrderStatus(id uint, status string) error {
	return r.db.Model(&Order{}).Where("id = ?", id).Update("status", status).Error
}
func (r *Repository) DeleteOrder(id uint) error {
	return r.db.Select("Products").Delete(&Order{ID: id}).Error
}

// --- ВІДГУКИ ---
func (r *Repository) CreateReview(userID, productID uint, rating int, comment string) (*Review, error) {
	rev := &Review{UserID: userID, ProductID: productID, Rating: rating, Comment: comment}
	err := r.db.Create(rev).Error
	return rev, err
}
func (r *Repository) UpdateReviewComment(id uint, comment string) error {
	return r.db.Model(&Review{}).Where("id = ?", id).Update("comment", comment).Error
}
func (r *Repository) DeleteReview(id uint) error {
	return r.db.Delete(&Review{}, id).Error
}
