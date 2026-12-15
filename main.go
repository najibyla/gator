package main

import (
	"database/sql"
	"fmt"
	"os"

	// Importe pour son EFFET DE BORD : le pilote s'enregistre aupres de
	// database/sql sous le nom "postgres". Le soulignement dit au
	// compilateur qu'on ne s'en sert pas directement.
	_ "github.com/lib/pq"

	"github.com/najibyla/gator/internal/config"
	"github.com/najibyla/gator/internal/database"
)

// state porte ce dont les gestionnaires ont besoin : la configuration
// et l'acces a la base.
type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not read config: %v\n", err)
		os.Exit(1)
	}

	// sql.Open n'etablit AUCUNE connexion : elle valide la chaine et
	// prepare un pool. La premiere vraie connexion aura lieu a la
	// premiere requete.
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not open database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	etat := &state{
		cfg: &cfg,
		db:  database.New(db),
	}

	cmds := newCommands()
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	// os.Args[0] est le nom du programme : il faut au moins deux
	// elements pour avoir une commande.
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gator <command> [args...]")
		os.Exit(1)
	}

	cmd := command{name: os.Args[1], args: os.Args[2:]}

	if err := cmds.run(etat, cmd); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
