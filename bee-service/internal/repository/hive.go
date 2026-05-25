package repository

import (
	"bee-service/internal/model"
	"time"

	"gorm.io/gorm"
)

type HiveRepository struct {
	db *gorm.DB
}

func NewHiveRepository(db *gorm.DB) *HiveRepository {
	return &HiveRepository{db: db}
}

func (r *HiveRepository) Save(data *model.HiveData) error {
	return r.db.Create(data).Error
}

func (r *HiveRepository) GetLatestAll() ([]model.HiveLatest, error) {
	var results []model.HiveLatest
	err := r.db.Raw(`
		SELECT h1.hive_id, h1.temperature, h1.humidity, h1.weight, h1.alert, h1.timestamp
		FROM hive_data h1
		INNER JOIN (
			SELECT hive_id, MAX(timestamp) AS max_ts
			FROM hive_data
			WHERE hive_id != '' AND timestamp > ?
			GROUP BY hive_id
		) h2 ON h1.hive_id = h2.hive_id AND h1.timestamp = h2.max_ts
		WHERE h1.hive_id != ''
		ORDER BY h1.hive_id
	`, time.Now().Add(-1*time.Hour)).Scan(&results).Error
	return results, err
}

func (r *HiveRepository) GetHistory(hiveID string, limit int) ([]model.HiveData, error) {
	var results []model.HiveData
	err := r.db.Where("hive_id = ?", hiveID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&results).Error
	return results, err
}

func (r *HiveRepository) GetLatestHiveData(hiveID string) (*model.HiveData, error) {
	var data model.HiveData
	err := r.db.Where("hive_id = ? AND hive_id != ''", hiveID).
		Order("timestamp DESC").
		First(&data).Error
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (r *HiveRepository) RecordHoneyExtraction(hiveID string, weightKg float64, operator string) error {
	log := &model.HoneyLog{
		HiveID:        hiveID,
		HoneyWeightKg: weightKg,
		Operator:      operator,
		CreatedAt:     time.Now().UTC(),
	}
	return r.db.Create(log).Error
}

func (r *HiveRepository) ResetHiveWeight(hiveID string, temperature, humidity float64) error {
	data := &model.HiveData{
		HiveID:      hiveID,
		Temperature: temperature,
		Humidity:    humidity,
		Weight:      0,
		Alert:       false,
		Timestamp:   time.Now().UTC(),
	}
	return r.db.Create(data).Error
}
