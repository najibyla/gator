package main

import "fmt"

// command represente une invocation : le nom tape par l'utilisateur et
// ses arguments.
//
// Pour "gator login alice", name vaut "login" et args vaut
// ["alice"] — le nom du programme et celui de la commande sont deja
// retires.
type command struct {
	name string
	args []string
}

// commands est le registre des commandes connues.
//
// Un simple dictionnaire de nom vers fonction suffit : c'est ce que
// font Cobra et consorts sous leurs couches de confort. L'ecrire a la
// main rend le mecanisme visible.
type commands struct {
	handlers map[string]func(*state, command) error
}

// newCommands rend un registre vide, pret a etre rempli.
func newCommands() *commands {
	return &commands{
		handlers: make(map[string]func(*state, command) error),
	}
}

// register associe un nom a sa fonction de traitement.
func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}

// run execute la commande demandee.
//
// Un nom inconnu est une erreur ordinaire, pas une panique : c'est une
// faute de l'utilisateur, pas du programme.
func (c *commands) run(s *state, cmd command) error {
	handler, connu := c.handlers[cmd.name]
	if !connu {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}
	return handler(s, cmd)
}
