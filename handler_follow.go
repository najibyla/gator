package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/najibyla/gator/internal/database"
)

// ErrArgsFollow signale un follow sans URL.
var ErrArgsFollow = errors.New("usage: follow <url>")

// suivreFlux cree l'enregistrement de suivi et rend le resultat enrichi
// des noms du flux et de l'utilisateur.
//
// Extraite en fonction parce que deux commandes l'utilisent : follow,
// et addfeed qui suit automatiquement le flux qu'il vient d'ajouter.
func suivreFlux(s *state, utilisateur database.User, fluxID uuid.UUID) (database.CreateFeedFollowRow, error) {
	maintenant := time.Now()
	return s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: maintenant,
		UpdatedAt: maintenant,
		UserID:    utilisateur.ID,
		FeedID:    fluxID,
	})
}

// handlerFollow abonne l'utilisateur courant a un flux existant.
func handlerFollow(s *state, cmd command, utilisateur database.User) error {
	if len(cmd.args) == 0 {
		return ErrArgsFollow
	}
	url := cmd.args[0]

	flux, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("could not find feed %q: %w", url, err)
	}

	suivi, err := suivreFlux(s, utilisateur, flux.ID)
	if err != nil {
		return fmt.Errorf("could not follow feed %q: %w", url, err)
	}

	fmt.Printf("%s now follows %s\n", suivi.UserName, suivi.FeedName)
	return nil
}

// handlerFollowing liste les flux suivis par l'utilisateur courant.
func handlerFollowing(s *state, cmd command, utilisateur database.User) error {
	suivis, err := s.db.GetFeedFollowsForUser(context.Background(), utilisateur.ID)
	if err != nil {
		return fmt.Errorf("could not list follows: %w", err)
	}

	for _, suivi := range suivis {
		fmt.Printf("* %s\n", suivi.FeedName)
	}
	return nil
}

// ErrArgsUnfollow signale un unfollow sans URL.
var ErrArgsUnfollow = errors.New("usage: unfollow <url>")

// handlerUnfollow desabonne l'utilisateur courant d'un flux.
func handlerUnfollow(s *state, cmd command, utilisateur database.User) error {
	if len(cmd.args) == 0 {
		return ErrArgsUnfollow
	}
	url := cmd.args[0]

	if err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: utilisateur.ID,
		Url:    url,
	}); err != nil {
		return fmt.Errorf("could not unfollow %q: %w", url, err)
	}

	fmt.Printf("%s no longer follows %s\n", utilisateur.Name, url)
	return nil
}
