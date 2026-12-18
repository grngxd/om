
// package db

// import "gorm.io/gorm"

// type Setting struct {
// 	Key   string `gorm:"primaryKey"`
// 	Value string
// }

// func Set(key, value string) error {
// 	setting := Setting{
// 		Key:   key,
// 		Value: value,
// 	}

// 	return DB.Save(&setting).Error
// }

// func Get(key string) (string, error) {
// 	var setting Setting

// 	err := DB.First(&setting, "key = ?", key).Error
// 	if err != nil {
// 		return "", err
// 	}

// 	return setting.Value, nil
// }

// func List() ([]Setting, error) {
// 	var settings []Setting

// 	err := DB.Find(&settings).Error
// 	return settings, err
// }

// func Unset(key string) error {
// 	return DB.Delete(&Setting{}, "key = ?", key).Error
// }
