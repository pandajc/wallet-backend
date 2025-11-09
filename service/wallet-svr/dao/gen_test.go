package dao

import (
	"fmt"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func TestGen(t *testing.T) {
	err := genModel()
	if err != nil {
		fmt.Println(err)
	}
}

func openDB() (db *gorm.DB, err error) {
	return gorm.Open(postgres.New(postgres.Config{
		// DSN:                  "host=localhost user=postgres password= dbname=wallet_eth port=5432 sslmode=disable TimeZone=Asia/Shanghai",
		DSN:                  "postgres://postgres:@localhost:5432/wallet_eth?search_path=public&sslmode=disable",
		PreferSimpleProtocol: true, // disables implicit prepared statement usage
	}), &gorm.Config{})

}

func genModel() error {
	gormdb, err := openDB()
	if err != nil {
		return err
	}
	g := gen.NewGenerator(gen.Config{
		OutPath:          "./query",
		Mode:             gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface, // generate mode
		FieldNullable:    true,
		FieldWithTypeTag: true,
	})
	g.WithImportPkgPath("github.com/shopspring/decimal")
	// g.WithDbNameOpts(func(d *gorm.DB) string { return "public" })
	g.UseDB(gormdb) // reuse your gorm db

	var dataMap = map[string]func(gorm.ColumnType) (dataType string){
		"numeric": func(columnType gorm.ColumnType) (dataType string) {
			return "decimal.Decimal"
		},
		"decimal": func(columnType gorm.ColumnType) (dataType string) {
			return "decimal.Decimal"
		},
	}

	g.WithDataTypeMap(dataMap)

	g.ApplyBasic(
		// g.GenerateModel("transaction_raw_tab"),
		// Generate structs from all tables of current database
		g.GenerateAllTable()...,
	)

	g.Execute()
	return nil
}
