package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/chumaachike/gatorproject/internal/config"
	"github.com/chumaachike/gatorproject/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Read()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Problem reading config file")
		os.Exit(1)
	}
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "problem opening database")
		os.Exit(1)
	}
	dbQueries := database.New(db)

	s := &state{cfg: cfg, db: dbQueries}
	cmds := &commands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handleragg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeed)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handleUnfollow))
	cmds.register("browse", middlewareLoggedIn((handlerBrowse)))
	args := os.Args

	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "length of arguments should be at least two")
		os.Exit(1)
	}

	cmd := command{args[1], args[2:]}
	err = cmds.run(s, cmd)
	if err != nil {
		fmt.Println("Error", err)
		os.Exit(1)
	}

}
