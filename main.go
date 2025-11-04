package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	ArtisDetail "example.com/bandartist/ArtistDetail"
)

func main() {
	bandName, genre := getDataOfBandArtist()
	bandDetail, err := ArtisDetail.New(bandName, genre)
	if err != nil {
		fmt.Println(err)
		return
	}

	bandDetail.NewDisplay()
	bandDetail.Save()
	if err != nil {
		fmt.Println("Progress Saving File Failed.")
		return
	}
	fmt.Println("Saving File Successfully.")
}

func getDataOfBandArtist() (string, string) {
	bandName := getUserInput("Band-Artist Name :")
	genre := getUserInput("Genre Of Artist : ")

	return bandName, genre
}

func getUserInput(prompt string) string {
	fmt.Printf("%v ", prompt)
	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}
