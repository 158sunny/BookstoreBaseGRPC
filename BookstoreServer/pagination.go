package main

import (
	"encoding/base64"
	"encoding/json"
)

type Page struct {
	NextID    int64 `json:"next_id"`
	TimeAtUTC int64 `json:"time_at_utc"`
	PageSize  int   `json:"page_size"`
}

type Token string

func (p Page) Encode() Token {
	bytes, err := json.Marshal(p)
	if err != nil {
		return Token("")
	}

	return Token(base64.StdEncoding.EncodeToString(bytes))
}

func (t Token) Decode() *Page {
	result := &Page{}
	if len(t) == 0 {
		return result
	}

	bytes, err := base64.StdEncoding.DecodeString(string(t))
	if err != nil {
		return result
	}

	err = json.Unmarshal(bytes, result)
	if err != nil {
		return result
	}
	return result
}
