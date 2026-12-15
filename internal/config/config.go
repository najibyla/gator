// Package config lit et ecrit le fichier de configuration de Gator,
// situe dans le repertoire personnel de l'utilisateur.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// configFileName est le nom du fichier, cherche dans $HOME.
const configFileName = ".gatorconfig.json"

// Config represente le contenu du fichier JSON.
//
// Les etiquettes de champ sont indispensables : sans elles,
// encoding/json chercherait des cles "DBURL" et "CurrentUserName", pas
// les noms en minuscules separes par des tirets bas qu'utilise le
// fichier.
//
// omitempty sur current_user_name evite d'ecrire une cle vide tant
// qu'aucun utilisateur n'a ete choisi.
type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name,omitempty"`
}

// Read charge la configuration depuis ~/.gatorconfig.json.
func Read() (Config, error) {
	chemin, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	fichier, err := os.Open(chemin)
	if err != nil {
		return Config{}, fmt.Errorf("could not open %s: %w", chemin, err)
	}
	defer fichier.Close()

	// Decoder depuis le flux plutot que de lire tout le fichier puis
	// desencoder : une allocation de moins, et le code reste aussi
	// court.
	var cfg Config
	if err := json.NewDecoder(fichier).Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("could not decode %s: %w", chemin, err)
	}

	return cfg, nil
}

// SetUser enregistre l'utilisateur courant et reecrit le fichier.
//
// La methode a un recepteur POINTEUR : elle modifie la structure de
// l'appelant, qui reste donc coherente avec ce qui est sur le disque.
// Avec un recepteur valeur, seule la copie locale changerait.
func (cfg *Config) SetUser(nom string) error {
	cfg.CurrentUserName = nom
	return write(*cfg)
}

// getConfigFilePath rend le chemin absolu du fichier de configuration.
func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not find home directory: %w", err)
	}
	// filepath.Join plutot qu'une concatenation : il gere le separateur
	// de la plateforme et les barres obliques en double.
	return filepath.Join(home, configFileName), nil
}

// write serialise la configuration dans le fichier.
func write(cfg Config) error {
	chemin, err := getConfigFilePath()
	if err != nil {
		return err
	}

	// 0600 : lisible par le seul proprietaire. Le fichier contiendra
	// une chaine de connexion a la base, souvent avec un mot de passe.
	fichier, err := os.OpenFile(chemin, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("could not open %s for writing: %w", chemin, err)
	}
	defer fichier.Close()

	encodeur := json.NewEncoder(fichier)
	encodeur.SetIndent("", "  ")
	if err := encodeur.Encode(cfg); err != nil {
		return fmt.Errorf("could not encode config: %w", err)
	}

	return nil
}
