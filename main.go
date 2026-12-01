package main

import (
	"gdoc-api/src/cmd/api"
)

func main() {
	// db, err := database.Init()
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
	// }

	// documentTypeRepository := repository.NewDocumentTypeRepository(db)

	// var user model.User

	// db.First(&user)

	// fmt.Println(user)

	api.Init()
}
