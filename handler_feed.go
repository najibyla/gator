package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/najibyla/gator/internal/database"
)

// ErrArgsAddFeed signale un addfeed incomplet.
var ErrArgsAddFeed = errors.New("usage: addfeed <name> <url>")

// handlerAddFeed enregistre un flux au nom de l'utilisateur courant.
func handlerAddFeed(s *state, cmd command, utilisateur database.User) error {
	if len(cmd.args) < 2 {
		return ErrArgsAddFeed
	}
	nom, url := cmd.args[0], cmd.args[1]

	// L'utilisateur est fourni par middlewareLoggedIn : plus besoin de
	// le chercher ici.
	maintenant := time.Now()
	flux, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: maintenant,
		UpdatedAt: maintenant,
		Name:      nom,
		Url:       url,
		UserID:    utilisateur.ID,
	})
	if err != nil {
		return fmt.Errorf("could not create feed %q: %w", url, err)
	}

	// Ajouter un flux implique qu'on veut le lire : on cree donc le
	// suivi dans la foulee, plutot que d'obliger a enchainer addfeed
	// puis follow.
	suivi, err := suivreFlux(s, utilisateur, flux.ID)
	if err != nil {
		return fmt.Errorf("could not follow new feed %q: %w", url, err)
	}

	fmt.Printf("feed created: %+v\n", flux)
	fmt.Printf("%s now follows %s\n", suivi.UserName, suivi.FeedName)
	return nil
}

// handlerFeeds liste tous les flux avec leur createur.
func handlerFeeds(s *state, cmd command) error {
	flux, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("could not list feeds: %w", err)
	}

	for _, f := range flux {
		fmt.Printf("* %s\n", f.Name)
		fmt.Printf("  url:   %s\n", f.Url)
		fmt.Printf("  added by: %s\n", f.UserName)
	}
	return nil
}
