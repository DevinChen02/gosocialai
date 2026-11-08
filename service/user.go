package service

import (
	"fmt"

	"gosocialai/backend"
	"gosocialai/constants"
	"gosocialai/model"

	"github.com/olivere/elastic/v7"
)

func CheckUser(username, password string) (bool, error) { // distinguish user info incorrent or system error 
    // 1. business logic: match username + password
	query := elastic.NewBoolQuery()
    query.Must(elastic.NewTermQuery("username", username))
    query.Must(elastic.NewTermQuery("password", password))

	// 2. call backend (ReadFromES)
    searchResult, err := backend.ESBackend.ReadFromES(query, constants.USER_INDEX)
    if err != nil {
        return false, err
    }

	// 3. response
    if searchResult.TotalHits() > 0 {
         fmt.Printf("Login as %s\n", username)
        return true, nil
    }

    return false, nil
}

func AddUser(user *model.User) (bool, error) { // bool true: adding success; false: username already exists
    // 1.check username
	query := elastic.NewTermQuery("username", user.Username)
    searchResult, err := backend.ESBackend.ReadFromES(query, constants.USER_INDEX)
    if err != nil {
        return false, err
    }

	// if username already exists
    if searchResult.TotalHits() > 0 {
        return false, nil
    }

	// 2. if not existed, save to ES
    err = backend.ESBackend.SaveToES(user, constants.USER_INDEX, user.Username)
    if err != nil {
        return false, err
    }
	
	// 3. response
    fmt.Printf("User is added: %s\n", user.Username)
    return true, nil
}
