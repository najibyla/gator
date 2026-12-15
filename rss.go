package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

// RSSFeed est la racine d'un document RSS 2.0.
//
// Les etiquettes xml jouent le meme role que les etiquettes json du
// paquet config : elles relient un nom d'element XML a un champ Go.
// Les elements absents du struct sont IGNORES, et les champs sans
// element correspondant gardent leur valeur zero — l'analyse ne
// echoue donc pas sur un flux legerement different.
type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

// RSSItem est un article du flux.
type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// fetchFeed recupere et analyse un flux RSS.
//
// Le context en premier parametre est la convention Go : il permet a
// l'appelant d'annuler la requete ou de lui imposer un delai, ce qui
// comptera quand l'agregateur interrogera des dizaines de flux.
func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	requete, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("could not build request for %s: %w", feedURL, err)
	}

	// S'identifier est une politesse elementaire : un serveur peut
	// bloquer ou limiter un client anonyme.
	requete.Header.Set("User-Agent", "gator")

	reponse, err := http.DefaultClient.Do(requete)
	if err != nil {
		return nil, fmt.Errorf("could not fetch %s: %w", feedURL, err)
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: unexpected status %s",
			feedURL, reponse.Status)
	}

	donnees, err := io.ReadAll(reponse.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read response from %s: %w", feedURL, err)
	}

	var flux RSSFeed
	if err := xml.Unmarshal(donnees, &flux); err != nil {
		return nil, fmt.Errorf("could not parse feed %s: %w", feedURL, err)
	}

	// Le XML encode les caracteres speciaux en entites (&ldquo;, &amp;).
	// Le decodeur XML ne defait que les entites XML de base ; celles de
	// HTML restent, d'ou ce second passage.
	flux.Channel.Title = html.UnescapeString(flux.Channel.Title)
	flux.Channel.Description = html.UnescapeString(flux.Channel.Description)
	for i := range flux.Channel.Item {
		flux.Channel.Item[i].Title = html.UnescapeString(flux.Channel.Item[i].Title)
		flux.Channel.Item[i].Description = html.UnescapeString(flux.Channel.Item[i].Description)
	}

	return &flux, nil
}
