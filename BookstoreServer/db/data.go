package db

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

func Init() error {
	var err error
	db, err = gorm.Open(sqlite.Open("bookstore.db"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect database %w", err)
	}
	if err := db.AutoMigrate(&Shelf{}); err != nil {
		return fmt.Errorf("failed to migrate database because %w", err)
	}
	return nil
}

type Shelf struct {
	ID         int64 `gorm:"primaryKey"`
	Theme      string
	Size       int64
	UpdateTime time.Time
	CreateTime time.Time
}

type Bookstore struct{}

func (b *Bookstore) Create(ctx context.Context, data *Shelf) (err error) {
	//参数校验
	s := Shelf{Theme: data.Theme, Size: data.Size, UpdateTime: time.Now(), CreateTime: time.Now()}
	//数据库 操作
	err = gorm.G[Shelf](db).Create(ctx, &s)
	return
}

func (b *Bookstore) Delete(ctx context.Context, id int64) (err error) {
	//参数校验

	//数据库 操作
	_, err = gorm.G[Shelf](db).Where("id=?", id).Delete(ctx)
	return
}

func (b *Bookstore) Update(ctx context.Context, data *Shelf) (err error) {
	//参数检验省略
	_, err = gorm.G[Shelf](db).Where("id=?", data.ID).Updates(ctx, *data)
	return
}

func (b *Bookstore) Find(ctx context.Context, id int64) (shelf Shelf, err error) {
	shelf, err = gorm.G[Shelf](db).Where("id=?", id).First(ctx)
	return
}

func (b *Bookstore) ListShelf(ctx context.Context, nextID int64, pageSize int) (shelves []*Shelf, err error) {
	result := db.Debug().WithContext(ctx).Where("id>?", nextID).Order("id asc").Limit(pageSize).Find(&shelves)
	err = result.Error
	return
}
