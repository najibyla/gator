package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/najibyla/gator/internal/database"
)

// limiteParDefaut est le nombre d'articles affiches sans argument.
const limiteParDefaut = 2

// handlerBrowse affiche les derniers articles des flux suivis.
func handlerBrowse(s *state, cmd command, utilisateur database.User) error {
	limite := limiteParDefaut
	if len(cmd.args) > 0 {
		valeur, err := strconv.Atoi(cmd.args[0])
		if err != nil || valeur <= 0 {
			return fmt.Errorf("invalid limit %q: expected a positive number", cmd.args[0])
		}
		limite = valeur
	}

	articles, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: utilisateur.ID,
		Limit:  int32(limite),
	})
	if err != nil {
		return fmt.Errorf("could not browse posts: %w", err)
	}

	for _, article := range articles {
		fmt.Printf("* %s\n", article.Title)
		fmt.Printf("  %s\n", article.Url)
		fmt.Printf("  from %s", article.FeedName)
		if article.PublishedAt.Valid {
			fmt.Printf(", published %s", article.PublishedAt.Time.Format("2006-01-02"))
		}
		fmt.Println()
	}
	return nil
}
