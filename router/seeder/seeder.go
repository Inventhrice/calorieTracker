package seeder

import (
	models "example.com/m/v2/Models"
	"fmt"
)

func seedUser() (string, error) {
	u := models.User{Firstname: "Test", Lastname: "User", Pronouns: "any/all", Username: "admin", Password: ""}
	return models.AddUser(u)
}

func seedEntries() {

}

func seedFoods() {

}

func seedWeights() {

}

func seedGoals() {

}

func Seeder() error {
	username, err := seedUser()
	fmt.Println(username)
	return err
}
