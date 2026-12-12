package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/hettiger/gator/internal/config"
	"github.com/hettiger/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	s := &state{
		cfg: &cfg,
		db:  database.New(db),
	}

	cmds := commands{
		handlers: map[string]func(*state, command) error{},
	}

	cmds.register("register", handlerRegister)
	cmds.register("login", handlerLogin)
	cmds.register("users", handlerUsers)
	cmds.register("reset", handlerReset)

	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddfeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	args := os.Args
	if len(args) < 2 {
		fmt.Println("not enough arguments were provided")
		os.Exit(1)
	}

	cmd := command{
		name:      args[1],
		arguments: args[2:],
	}

	if err := cmds.run(s, cmd); err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(1)
	}
}
