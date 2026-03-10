package repositories

import (
	"api-import-go/dtos"
	"database/sql"

	_ "modernc.org/sqlite"
)

var DELETE_BY_ID = "DELETE FROM DB_IMPORT_SQLITE WHERE ID = ?;"
var SELECT_FOR_ALL = "SELECT ID, PLATE, YEAR_FABRICATION, MODEL, AUTOMAKER, TRANSMISSION_TYPE FROM DB_IMPORT_SQLITE;"
var SELECT_BY_ID = "SELECT ID, PLATE, YEAR_FABRICATION, MODEL, AUTOMAKER, TRANSMISSION_TYPE FROM DB_IMPORT_SQLITE WHERE ID = ?;"
var UPDATE_BY_ID = "UPDATE DB_IMPORT_SQLITE SET PLATE = ?, YEAR_FABRICATION = ?, MODEL = ?, AUTOMAKER = ?, TRANSMISSION_TYPE = ? WHERE ID = ?;"
var INSERT_INTO_TABLE = "INSERT INTO DB_IMPORT_SQLITE ( PLATE, YEAR_FABRICATION, MODEL, AUTOMAKER, TRANSMISSION_TYPE)VALUES (?, ?, ?, ?, ?);"
var CREATE_TABLE_STRUCTURE = "CREATE TABLE DB_IMPORT_SQLITE ( ID INTEGER PRIMARY KEY AUTOINCREMENT, PLATE TEXT NULL, YEAR_FABRICATION TEXT NOT NULL, MODEL TEXT NOT NULL, AUTOMAKER TEXT NOT NULL, TRANSMISSION_TYPE NUMERIC NOT NULL);"
var dataSourcePointerStruct *sql.DB

func initConnectionDatabase() (*sql.DB, error) {
	if dataSourcePointerStruct != nil {
		return dataSourcePointerStruct, nil
	}
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		return nil, err
	}
	if err := createTableMemory(db); err != nil {
		return nil, err
	}
	dataSourcePointerStruct = db
	return dataSourcePointerStruct, nil
}

func createTableMemory(db *sql.DB) error {
	_, err := db.Exec(CREATE_TABLE_STRUCTURE)
	if err != nil {
		panic(err)
	}
	return err
}

func GetById(id string) (error, dtos.RegistrationFormDto) {
	db, errorDatabaseConnect := initConnectionDatabase()
	if errorDatabaseConnect != nil {
		return errorDatabaseConnect, dtos.RegistrationFormDto{}
	}
	row := db.QueryRow(SELECT_BY_ID, id)
	var dto dtos.RegistrationFormDto
	err := row.Scan(
		&dto.ID,
		&dto.Plate,
		&dto.Year,
		&dto.Model,
		&dto.Automaker,
		&dto.Transmission,
	)
	return err, dto
}

func GetByAll() ([]dtos.RegistrationFormDto, error) {
	db, err := initConnectionDatabase()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(SELECT_FOR_ALL)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
		}
	}(rows)
	var result []dtos.RegistrationFormDto
	for rows.Next() {
		var dto dtos.RegistrationFormDto
		err := rows.Scan(
			&dto.ID,
			&dto.Plate,
			&dto.Year,
			&dto.Model,
			&dto.Automaker,
			&dto.Transmission,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, dto)
	}
	return result, nil
}

func InsertRegistry(dto dtos.RegistrationFormDto) error {
	db, errorDatabaseConnect := initConnectionDatabase()
	if errorDatabaseConnect != nil {
		return errorDatabaseConnect
	}
	_, err := db.Exec(INSERT_INTO_TABLE,
		dto.Plate,
		dto.Year,
		dto.Model,
		dto.Automaker,
		dto.Transmission)
	return err
}

func UpdateRegistry(dto dtos.RegistrationFormDto, id string) error {
	db, errorDatabaseConnect := initConnectionDatabase()
	if errorDatabaseConnect != nil {
		return errorDatabaseConnect
	}
	_, err := db.Exec(UPDATE_BY_ID,
		dto.Plate,
		dto.Year,
		dto.Model,
		dto.Automaker,
		dto.Transmission,
		id)
	return err
}

func DeleteRegistry(id string) error {
	db, errorDatabaseConnect := initConnectionDatabase()
	if errorDatabaseConnect != nil {
		return errorDatabaseConnect
	}
	_, err := db.Exec(DELETE_BY_ID, id)
	return err
}
