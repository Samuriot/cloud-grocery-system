package models

type Store struct {
	StoreID string `json:"store_id" dynamodbav:"StoreID"`
	Name    string `json:"name" dynamodbav:"Name"`
	Address string `json:"address" dynamodbav:"Address"`
}
