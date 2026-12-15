package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/najibyla/gator/internal/database"
)

// ErrArgsAgg signale un agg sans intervalle.
var ErrArgsAgg = errors.New("usage: agg <time_between_reqs>  (ex: 1m)")

// handlerAgg lance la collecte en boucle.
//
// L'intervalle est donne par l'utilisateur et n'a pas de valeur par
// defaut : c'est deliberé. Interroger des serveurs tiers trop souvent
// est une forme de deni de service, et le choix doit etre explicite.
func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return ErrArgsAgg
	}

	intervalle, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", cmd.args[0], err)
	}
	if intervalle <= 0 {
		return fmt.Errorf("duration must be positive, got %s", intervalle)
	}

	fmt.Printf("Collecting feeds every %s\n", intervalle)

	ticker := time.NewTicker(intervalle)
	defer ticker.Stop()

	// La forme "for ; ; <-ticker.C" execute le corps une premiere fois
	// AVANT d'attendre : on ne patiente pas un intervalle entier au
	// demarrage. L'attente a lieu entre deux tours, pas avant le
	// premier.
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

// scrapeFeeds recupere le flux le plus anciennement consulte.
//
// Elle ne rend pas d'erreur : la boucle ne doit pas s'arreter parce
// qu'un serveur distant est momentanement injoignable. Les problemes
// sont journalises et le tour suivant reprend.
func scrapeFeeds(s *state) {
	flux, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Println("no feeds to fetch")
			return
		}
		log.Printf("could not get next feed: %v", err)
		return
	}

	// Marquer AVANT de recuperer : si le flux est lent ou en panne, il
	// ne doit pas etre resservi immediatement au tour suivant et
	// bloquer les autres.
	if err := s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID:            flux.ID,
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
	}); err != nil {
		log.Printf("could not mark feed %q as fetched: %v", flux.Name, err)
		return
	}

	contenu, err := fetchFeed(context.Background(), flux.Url)
	if err != nil {
		log.Printf("could not fetch %q: %v", flux.Url, err)
		return
	}

	fmt.Printf("=== %s (%d posts) ===\n", contenu.Channel.Title, len(contenu.Channel.Item))

	for _, article := range contenu.Channel.Item {
		maintenant := time.Now()
		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   maintenant,
			UpdatedAt:   maintenant,
			Title:       article.Title,
			Url:         article.Link,
			Description: sql.NullString{String: article.Description, Valid: article.Description != ""},
			PublishedAt: parseDatePublication(article.PubDate),
			FeedID:      flux.ID,
		})
		if err != nil {
			// Un doublon est le cas NORMAL : on relit les memes flux en
			// boucle. La contrainte UNIQUE sur url fait le travail de
			// deduplication, et l'erreur est simplement ignoree.
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			log.Printf("could not save post %q: %v", article.Link, err)
		}
	}
}

// formatsDate liste les formes de date rencontrees dans les flux RSS.
//
// La norme prescrit RFC 1123Z, mais les implementations varient : il
// faut donc essayer plusieurs formats plutot que supposer.
var formatsDate = []string{
	time.RFC1123Z,
	time.RFC1123,
	time.RFC822Z,
	time.RFC822,
	time.RFC3339,
	"Mon, 02 Jan 2006 15:04:05 MST",
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02",
}

// parseDatePublication tente de lire une date de publication.
//
// En cas d'echec, elle rend un sql.NullTime INVALIDE plutot que de
// provoquer une erreur : une date illisible ne doit pas empecher
// l'enregistrement de l'article.
func parseDatePublication(brut string) sql.NullTime {
	brut = strings.TrimSpace(brut)
	if brut == "" {
		return sql.NullTime{}
	}

	for _, format := range formatsDate {
		if date, err := time.Parse(format, brut); err == nil {
			return sql.NullTime{Time: date, Valid: true}
		}
	}

	log.Printf("could not parse date %q, storing NULL", brut)
	return sql.NullTime{}
}
