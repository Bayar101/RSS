package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/bayar101/rss/internal/cli"
	"github.com/bayar101/rss/internal/config"
	"github.com/bayar101/rss/internal/database"
	_ "github.com/lib/pq"
)

func main() {


	cfg, err := config.Read()
	if err != nil {
		fmt.Println("Error reading config:", err)
		return
	}

	db, err := sql.Open("postgres", cfg.DbURL)
	dbQueries := database.New(db)

	s := cli.State{
		Cfg: cfg,
		Db: dbQueries,
	}

	c := cli.Commands{
		List: make(map[string]func(*cli.State, cli.Command) error),
	}

	commands := cli.Commands{
		List: map[string]func(*cli.State, cli.Command) error{
			"login": cli.HandlerLogin,
			"register": cli.HandlerRegister,
			"reset": cli.HandleReset,
			"users": cli.HandleUserList,
			"agg": cli.HandleAgg,
			"addfeed": cli.MiddlewareLoggedIn(cli.HandleAddFeed),
			"feeds": cli.HandleFeedList,
			"follow": cli.MiddlewareLoggedIn(cli.HandleFollow),
			"following": cli.MiddlewareLoggedIn(cli.HandleFollowing),
			"unfollow": cli.MiddlewareLoggedIn(cli.HandleUnfollow),
			"browse": cli.MiddlewareLoggedIn(cli.HandleBrowse),
		},
	}

	for name, handler := range commands.List {
		c.Register(name, handler)
	}

	args := os.Args

	if len(args)< 2 {
		fmt.Println("Usage: rss <command> <args...>")
		os.Exit(1)
	}

	commandName := args[1]
	commandInput := args[2:]

	// commandInput := strings.Split(args[1], " ")

	if (commandName == "") {
		fmt.Println("Usage: rss <command> <args...>")
		os.Exit(1)
	}

	err = c.Run(&s, cli.Command{
		Name: commandName,
		Args: commandInput,
	})

	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
