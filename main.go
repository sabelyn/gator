package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/sabelyn/gator/internal/config"
	"github.com/sabelyn/gator/internal/database"

	_ "github.com/lib/pq"
)

type State struct{
	Config *config.Config
	Db *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	state := State{
		Config: &cfg,
		Db: database.New(db),
	}

	commands := Commands{
		Handlers: make(map[string]func(*State, Command) error),
	}
	commands.Register("login", HandlerLogin)
	commands.Register("register", HandlerRegister)
	commands.Register("reset", HandlerReset)
	commands.Register("users", HandlerUsers)
	commands.Register("agg", HandlerAgg)
	commands.Register("addfeed", MiddlewareLoggedIn(HandlerAddFeed))
	commands.Register("feeds", HandlerListFeeds)
	commands.Register("follow", MiddlewareLoggedIn(HandlerFollow))
	commands.Register("following", MiddlewareLoggedIn(HandlerFollowing))
	commands.Register("unfollow", MiddlewareLoggedIn(HandlerUnfollow))
	commands.Register("browse", MiddlewareLoggedIn(HandlerBrowse))

	args := os.Args
	if len(args) < 2 {
		log.Fatal(fmt.Errorf("Please enter a command followed by any required arguments."))
		os.Exit(1)
	}

	command := Command{
		Name: args[1],
		Args: args[2:],
	}
	err = commands.Run(&state, command)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
