package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/najibyla/gator/internal/database"
)

// Erreurs sentinelles : l'appelant peut les reconnaitre sans dependre
// du texte du message.
var (
	ErrUsernameManquant = errors.New("a username is required")
)

// handlerLogin fixe l'utilisateur courant, apres avoir verifie qu'il
// existe en base.
func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return ErrUsernameManquant
	}
	nom := cmd.args[0]

	// Verifier AVANT d'ecrire la configuration : sinon on pourrait se
	// "connecter" sous un nom qui n'existe pas.
	if _, err := s.db.GetUser(context.Background(), nom); err != nil {
		return fmt.Errorf("user %q does not exist: %w", nom, err)
	}

	if err := s.cfg.SetUser(nom); err != nil {
		return fmt.Errorf("could not set user: %w", err)
	}

	fmt.Printf("user has been set to %s\n", nom)
	return nil
}

// handlerRegister cree un utilisateur et le selectionne.
func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return ErrUsernameManquant
	}
	nom := cmd.args[0]

	maintenant := time.Now()
	utilisateur, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: maintenant,
		UpdatedAt: maintenant,
		Name:      nom,
	})
	if err != nil {
		// La contrainte UNIQUE sur name fait echouer un doublon : c'est
		// la base qui garantit l'unicite, pas un SELECT prealable qui
		// serait sujet a une course.
		return fmt.Errorf("could not create user %q: %w", nom, err)
	}

	if err := s.cfg.SetUser(utilisateur.Name); err != nil {
		return fmt.Errorf("could not set user: %w", err)
	}

	fmt.Printf("user created: %+v\n", utilisateur)
	return nil
}

// handlerReset vide la table des utilisateurs.
//
// Commode en developpement, desastreux en production : aucune
// confirmation, aucune sauvegarde. C'est exactement pourquoi ce genre
// de commande ne doit jamais etre livree telle quelle.
func handlerReset(s *state, cmd command) error {
	if err := s.db.DeleteUsers(context.Background()); err != nil {
		return fmt.Errorf("could not reset users: %w", err)
	}
	fmt.Println("database reset successfully")
	return nil
}

// handlerUsers liste les utilisateurs, en signalant le courant.
func handlerUsers(s *state, cmd command) error {
	utilisateurs, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("could not list users: %w", err)
	}

	for _, u := range utilisateurs {
		// Le nom courant vient de la CONFIGURATION, pas de la base :
		// c'est un etat local a cette machine, pas une propriete de
		// l'utilisateur.
		if u.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", u.Name)
			continue
		}
		fmt.Printf("* %s\n", u.Name)
	}
	return nil
}
