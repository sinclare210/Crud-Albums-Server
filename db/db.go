package db

import (
	"database/sql"

	_"github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB(){
    var err error
   DB,err = sql.Open("sqlite3", "album.db")

   if err != nil{
    panic("Could not connect to database")
   }

   DB.SetMaxOpenConns(10)
   DB.SetMaxIdleConns(5)

   createAlbumTable()
}

func createAlbumTable(){
    createAlbumTable := `
    CREATE TABLE IF NOT EXISTS album(
    Id INTEGER PRIMARY KEY AUTOINCREMENT,
    Song TEXT NOT NULL,
    Artiste TEXT NOT NULL,
    Year INTEGER NOT NULL
    )
    `

    _, err := DB.Exec(createAlbumTable)

    
   if err != nil{
    panic("Could not create Table")
   }
}