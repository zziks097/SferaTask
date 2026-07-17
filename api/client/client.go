package client

import (
	"SferaTasks/api/model/sfera/request"
	"SferaTasks/api/model/sfera/response"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"
)

func GetToken(u *request.AuthUser) string {

	marshalled, err := json.Marshal(u)
	if err != nil {
		log.Fatalf("Error marshalling user: %v", err)
	}
	req, err := http.NewRequest("POST", "https://sfera.pochtabank.ru/api/auth/login", bytes.NewBuffer(marshalled))
	req.Header.Set("Content-Type", "application/json")

	client := http.Client{Timeout: time.Second * 10}
	res, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error getting token: %v", err)
	}
	log.Printf("status code: %d", res.StatusCode)

	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
	}

	var token response.Token
	err = json.Unmarshal(resBody, &token)
	log.Print(token.AccessToken)
	return token.AccessToken
}

func SendRequest(method string, url string, body io.Reader, u *request.AuthUser) (*http.Response, error) {
	req, err := http.NewRequest(method, url, body)
	req.Header.Set("Authorization", "Bearer "+GetToken(u))
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: time.Second * 10}
	res, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error getting response: %v", err)
	}
	return res, err
}
