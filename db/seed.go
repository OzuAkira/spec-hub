package db

import (
	"encoding/csv"
	"os"
	"path"

	"gorm.io/gorm"
	//"strings"
)

type Route struct {
	ID        uint `gorm:"primaryKey"`
	Name      string
	URL       string `gorm:"unique"`
	ParentURL string
}

func Seed(db *gorm.DB) error {
	// CSVファイルを開く
	file, err := os.Open("db/routes.csv")
	if err != nil {
		return err
	}
	defer file.Close()

	// CSVリーダーを作成
	reader := csv.NewReader(file)
	reader.Read()                    //CSVの1行目のヘッダーをスキップ
	records, err := reader.ReadAll() // ２行目以降の行を読み込む
	if err != nil {
		return err
	}

	for _, record := range records {
		name := record[0]
		url := record[1]

		parentURL := path.Dir(url)
		if parentURL == "/" || parentURL == "." {
			parentURL = ""
		}

		route := Route{
			Name:      name,
			URL:       url,
			ParentURL: parentURL,
		}

		// データベースへ保存
		err := db.Where(Route{URL: route.URL}).Assign(route).FirstOrCreate(&route).Error
		if err != nil {
			return err
		}
	}
	return nil
}
