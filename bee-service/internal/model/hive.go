package model

import "time"

type HiveData struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	HiveID      string    `gorm:"index;size:32;not null" json:"hive_id"`
	Temperature float64   `gorm:"not null;default:0" json:"temperature"`
	Humidity    float64   `gorm:"not null;default:0" json:"humidity"`
	Weight      float64   `gorm:"not null;default:0" json:"weight"`
	Alert       bool      `gorm:"not null;default:false" json:"alert"`
	Timestamp   time.Time `gorm:"index;not null" json:"timestamp"`
}

type HiveLatest struct {
	HiveID      string    `json:"hive_id"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	Weight      float64   `json:"weight"`
	Alert       bool      `json:"alert"`
	Timestamp   time.Time `json:"timestamp"`
}

type HiveDataInput struct {
	HiveID      string  `json:"hive_id" binding:"required"`
	Temperature float64 `json:"temperature" binding:"required"`
	Humidity    float64 `json:"humidity" binding:"required"`
	Weight      float64 `json:"weight" binding:"required"`
	Alert       bool    `json:"alert"`
	Timestamp   string  `json:"timestamp"`
}

type HoneyLog struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	HiveID       string    `gorm:"index;size:32;not null" json:"hive_id"`
	HoneyWeightKg float64  `gorm:"not null;default:0" json:"honey_weight_kg"`
	Operator     string    `gorm:"size:64" json:"operator"`
	CreatedAt    time.Time `gorm:"index;not null" json:"created_at"`
}

type HoneyExtractionInput struct {
	HiveID   string `json:"hive_id" binding:"required"`
	Operator string `json:"operator"`
}
