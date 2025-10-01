// This is actually my first Go program haha. Be gentle lol
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

var PIXELA_ENDPOINT = "https://pixe.la/v1/users"
var PIXELA_USER = ""
var PIXELA_TOKEN = ""
var GRAPH_ID = ""
var DATE = "20251001" // Any date with this format

func main() {
	fmt.Println("we got here")
	modify_pixel()
}

func modify_pixel() {
	// Modify a pixel.
	var url = PIXELA_ENDPOINT + "/" + PIXELA_USER + "/graphs/" + GRAPH_ID + "/" + DATE
	payload, err := json.Marshal(map[string]interface{}{
		"quantity": "3",
	})
	if err != nil {
		log.Fatal(err)
	}

	client := &http.Client{}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(payload))
	req.Header.Set("X-USER-TOKEN", PIXELA_TOKEN)
	if err != nil {
		panic(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	//fmt.Println(url)
	//fmt.Println("Response:", resp.Status, resp.Header, resp.Body)
}
