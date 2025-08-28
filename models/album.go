package models

import (
	"errors"
	"server/db"
)

type Album struct{
	Id int64
    Song string
    Artiste string
    Year string
}

func (album Album)Save()(error){
	query := `
	INSERT INTO album(Song,Artiste,Year)
	VALUES(?,?,?)
	`

	stmt, err := db.DB.Prepare(query)
	if err != nil{
		return errors.New("statement not correct")
	}

	_,err = stmt.Exec(album.Song,album.Artiste,album.Year)
	if err != nil{
		return errors.New("input not valid")
	}

	return nil
}

func GetAlbum()([]Album, error){
	query := `
	SELECT * FROM album
	`

	rows,err := db.DB.Query(query)
	if err != nil{
		return nil,err
	}
	var albums []Album
	for rows.Next(){
		var album Album
		err := rows.Scan(&album.Id,&album.Song,&album.Artiste,&album.Year)

		if err != nil{
			return nil,err
		}

		albums = append(albums, album)
	}

	return albums,nil

}

func GetAlbumById(id int64)(Album,error){
	query := `
	SELECT * FROM album WHERE Id = ?
	`
	var album Album
	stmt,err := db.DB.Prepare(query)

	if err != nil{
		return Album{}, err
	}

	rows := stmt.QueryRow(id)

	err = rows.Scan(&album.Id,&album.Song,&album.Artiste,&album.Year)
	if err != nil{
		return Album{}, err
	}
	return album,nil

}

func (album Album) UpdateAlbum(Id int64) error {
    query := `
    UPDATE album SET Song = ?, Artiste = ?, Year = ? WHERE Id = ?
    `
    stmt, err := db.DB.Prepare(query)
    if err != nil {
        return err
    }

    _, err = stmt.Exec(album.Song, album.Artiste, album.Year, Id)
    if err != nil {
        return err
    }

    return nil
}

func DeleteAlbum (Id int64)(error){
	query := `
    DELETE FROM album WHERE Id = ?
    `

	stmt, err := db.DB.Prepare(query)
    if err != nil {
        return err
    }

	_,err = stmt.Exec(Id)

	if err != nil {
        return err
    }
	return nil
}