package main

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
	controllers "example.com/m/v2/Controllers"
	"example.com/m/v2/middlewares"
	models "example.com/m/v2/Models"
	"example.com/m/v2/seeder"
	_ "github.com/go-sql-driver/mysql"
)

var seedCmd = &cobra.Command{
	Use: "seed",
	Short: "Seeds the database",
	RunE: func(cmd *cobra.Command, args []string) error {
		return seeder.Seeder()
	},
}

var serveCmd = &cobra.Command{
	Use: "serve",
	Short: "Runs the REST API interface",
	Run: func(cmd *cobra.Command, args []string) {
		controllers.Serve()
	},
}

var rootCmd = &cobra.Command{
	Use: "calorietracker",
	Short: "CLI interface for Calorie Tracker",
}

var makeCmd = &cobra.Command{
	Use: "make [user]",
	Short: "Create a row in the database",
}

var make_userCmd = &cobra.Command{
	Use: "user [firstname] [lastname] [pronouns] [username] [password]",
	Short: "Add a user to the database",
	Args: cobra.RangeArgs(4,5),
	RunE: func(cmd *cobra.Command, args []string) error {
		password := "testpassword"
		if len(args) == 5 {
			password = args[4]
		}

		_, err := models.AddUser(models.NewUser(args[0], args[1], args[2], args[3], password))

		if err == nil {
			fmt.Println("User", args[3], "added to the database")
		}

		return err
	},
}

func main(){
	if err := middlewares.InitDB(); err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println("\n\nCALORIE TRACKER\n\n")

	defer middlewares.Database.Close()

	makeCmd.AddCommand(make_userCmd)
	rootCmd.AddCommand(makeCmd, serveCmd, seedCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
