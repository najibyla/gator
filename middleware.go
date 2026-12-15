package main

import (
	"context"
	"fmt"

	"github.com/najibyla/gator/internal/database"
)

// middlewareLoggedIn enveloppe un gestionnaire qui exige un
// utilisateur connecte.
//
// C'est une fonction d'ordre superieur : elle prend un gestionnaire a
// la signature ELARGIE (avec un database.User) et rend un gestionnaire
// a la signature ORDINAIRE, le seul type que le registre accepte.
//
// La recherche de l'utilisateur est ainsi ecrite une fois pour toutes,
// au lieu d'etre repetee en tete de chaque gestionnaire concerne.
func middlewareLoggedIn(
	handler func(s *state, cmd command, user database.User) error,
) func(*state, command) error {
	return func(s *state, cmd command) error {
		utilisateur, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("could not find current user %q: %w",
				s.cfg.CurrentUserName, err)
		}
		return handler(s, cmd, utilisateur)
	}
}
