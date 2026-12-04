package models

import (
	"example.com/m/v2/middlewares"
	"github.com/alexedwards/argon2id"
)

type Password string

type User struct {
	ID string `db:"ID"`
	Firstname string `db:"firstname"`
	Lastname string `db:"lastname"`
	Pronouns string `db:"pronouns"`
	Username string `db:"username"`
	Password Password `db:"password"`
}

func MakePassword(unhashed_password string) Password {
	hashedPassword, _ := argon2id.CreateHash(unhashed_password, argon2id.DefaultParams)
	return Password(hashedPassword)
}

// func (p Password) Value() (driver.Value, error) {
// 	return driver.Value(string(p)), nil
// }

func NewUser(firstname string, lastname string, pronouns string, username string, password_unhashed string) (User) {
	return User {
		Firstname: firstname,
		Lastname: lastname,
		Pronouns: pronouns,
		Username: username,
		Password: MakePassword(password_unhashed),
	}

}

func AddUser(u User) (string, error) {
	result, err := middlewares.Database.NamedExec("INSERT INTO users (ID, firstname, lastname, pronouns, username, password) VALUES (UUID(), :firstname, :lastname, :pronouns, :username, :password)", u)

	if _, err := Helper_ExecError(result, err, "User was unable to be added"); err != nil {
		return "", err
	} else {
		return u.Username, nil
	}
}
