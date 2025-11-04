package ArtisDetail

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type ArtistDetail struct {
	Bandname   string    `json:"bandname"`
	Genre      string    `json:"genre"`
	Created_At time.Time `json:"created_at"`
}

func New(Bandname, Genre string) (ArtistDetail, error) {
	if Bandname == "" || Genre == "" {
		return ArtistDetail{}, errors.New("invalid input")
	}
	return ArtistDetail{
		Bandname:   Bandname,
		Genre:      Genre,
		Created_At: time.Now(),
	}, nil
}

func (artistdetail ArtistDetail) NewDisplay() {
	fmt.Printf("The Band of %v Details Are :\n\n%v\n\n", artistdetail.Bandname, artistdetail.Genre)
}

func (artistdetail ArtistDetail) Save() error {
	fileName := strings.ReplaceAll(artistdetail.Bandname, " ", "_")
	fileName = strings.ToLower(fileName) + ".json"

	//Encoding Into JsonFile
	json, err := json.Marshal(artistdetail)
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, json, 0644)
}
